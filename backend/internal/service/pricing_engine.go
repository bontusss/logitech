package service

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
	"time"
)

// Pricing engine settings and errors. The engine is pure: the same inputs
// always produce the same breakdown.
var (
	ErrRouteInactive        = errors.New("service: route is inactive")
	ErrDailyCapacityReached = errors.New("service: daily booking capacity reached")
	ErrServiceUnavailable   = errors.New("service: service level is not available")
	ErrInstantIntracityOnly = errors.New("service: instant is only available for same-city routes")
	ErrSizeTierInvalid      = errors.New("service: selected size tier is not configured on this route")
	ErrSizeTierOverflow     = errors.New("service: package is larger than the selected size tier")
	ErrAfterCutoff          = errors.New("service: booking is after the cutoff for this service level")
	ErrInvalidCalculation   = errors.New("service: invalid pricing input")
)

const (
	TierOverflowReject  = "reject"
	TierOverflowBump    = "bump"
	AfterCutoffReject   = "reject"
	AfterCutoffNextDay  = "next_day"
	DefaultRoundingStep = int64(1000) // ₦10
)

// PricingServiceOption is one faster speed offered on a route. FlatMinor is in
// minor currency units (kobo). Percent is a percentage of the subtotal.
type PricingServiceOption struct {
	Available     bool
	SurchargeType string // "flat" or "percent"
	FlatMinor     int64
	Percent       float64
}

// PricingVersion is one immutable price version for a route. Only versions
// with EffectiveDate on or before the booking date are candidates.
type PricingVersion struct {
	ID                       string
	EffectiveDate            time.Time
	BasePriceMinor           int64
	IncludedWeightKg         float64
	AdditionalWeightFeeMinor int64
	PickupFeeMinor           int64
	HubDropoffDiscountMinor  int64
	ServiceOptions           map[string]PricingServiceOption
	SizeTiers                []SizeTier
	VolumetricEnabled        bool
	CodFeeType               string
	CodFeeMinor              int64
	CodFeePercent            float64
	InsuranceRatePercent     float64
	FailedDeliveryFeeMinor   int64
}

// PricingRoute holds route-level rules and its price versions. Geo zone ids
// let PriceBooking pick the most specific matching route (neighbourhood before
// LGA).
type PricingRoute struct {
	ID                   string
	FromZoneID           string
	ToZoneID             string
	FromGeoZoneID        string
	ToGeoZoneID          string
	Active               bool
	MaxWeightKg          float64
	MaxBookingsPerDay    int
	BookingsToday        int
	RestrictedCategories []string
	SameCity             bool
	PickupAvailable      bool
	DropoffAvailable     bool
	StandardCutoff       string // HH:MM in the business timezone
	TierOverflow         string // "reject" (default) or "bump"
	AfterCutoffAction    string // "reject" (default) or "next_day"
	RoundingStepMinor    int64  // 0 means the default ₦10 step; 1 disables rounding
	Versions             []PricingVersion
}

// PricingBooking is the customer's package and selected options.
type PricingBooking struct {
	ActualWeightKg     float64
	LengthCM           float64
	WidthCM            float64
	HeightCM           float64
	SizeTier           string
	ServiceLevel       string // standard, same_day, instant
	HandoverMethod     string // rider_pickup or hub_dropoff
	CodEnabled         bool
	CodAmountMinor     int64
	InsuranceEnabled   bool
	DeclaredValueMinor int64
	Category           string
	BookingDate        time.Time
	BookingTime        string // optional HH:MM; defaults to BookingDate's clock
}

// PricingRequest contains the candidate routes and booking details.
type PricingRequest struct {
	Routes                     []PricingRoute
	RouteID                    string // optional explicit route id
	OriginZoneID               string
	DestinationZoneID          string
	OriginGeoZoneID            string
	DestinationGeoZoneID       string
	OriginParentGeoZoneID      string
	DestinationParentGeoZoneID string
	Booking                    PricingBooking
}

// PricingBreakdown is returned by PriceBooking and stored on the booking.
type PricingBreakdown struct {
	Base               int64    `json:"base"`
	WeightCharge       int64    `json:"weight_charge"`
	SizeCharge         int64    `json:"size_charge"`
	ServiceSurcharge   int64    `json:"service_surcharge"`
	HandoverAdjustment int64    `json:"handover_adjustment"`
	CodFee             int64    `json:"cod_fee"`
	InsuranceFee       int64    `json:"insurance_fee"`
	Rounding           int64    `json:"rounding"`
	Total              int64    `json:"total"`
	ChargeableWeight   float64  `json:"chargeable_weight"`
	PriceVersionUsed   string   `json:"price_version_used"`
	Warnings           []string `json:"warnings"`
	FailedDeliveryFee  int64    `json:"failed_delivery_fee"`
}

// PriceBooking calculates the final booking price. The order is fixed:
//  1. pick the most specific route and the latest price version whose
//     effective date is on or before the booking date;
//  2. chargeable weight: volumetric when enabled, then round up to 0.5 kg;
//  3. base price plus extra weight;
//  4. selected size tier charge (reject or bump on overflow);
//  5. same-day or instant surcharge on the subtotal from steps 3 and 4;
//  6. pickup fee or hub drop-off discount, floored at zero;
//  7. COD and insurance add-ons (never touched by the percent surcharge);
//  8. round the total to the configured step (default nearest ₦10).
//
// The failed delivery fee is returned separately and is never in Total.
func PriceBooking(req PricingRequest) (PricingBreakdown, error) {
	route, err := selectPricingRoute(req)
	if err != nil {
		return PricingBreakdown{}, err
	}
	if !route.Active {
		return PricingBreakdown{}, ErrRouteInactive
	}
	version, ok := selectPricingVersion(route.Versions, req.Booking.BookingDate)
	if !ok {
		return PricingBreakdown{}, ErrNoRateConfigured
	}
	if err := validateBookingAgainstRoute(route, req.Booking); err != nil {
		return PricingBreakdown{}, err
	}
	if err := validateVersion(version); err != nil {
		return PricingBreakdown{}, err
	}

	warnings := []string{}
	chargeableKg, err := chargeableWeightKg(version.VolumetricEnabled, req.Booking)
	if err != nil {
		return PricingBreakdown{}, err
	}
	if route.MaxWeightKg > 0 && (req.Booking.ActualWeightKg > route.MaxWeightKg || chargeableKg > route.MaxWeightKg) {
		return PricingBreakdown{}, ErrWeightExceeded
	}

	weightCharge := calculateWeightCharge(version, chargeableKg)
	sizeCharge, err := calculateSizeCharge(route, version, req.Booking, &warnings)
	if err != nil {
		return PricingBreakdown{}, err
	}

	subtotal := version.BasePriceMinor + weightCharge + sizeCharge
	serviceSurcharge, err := calculateServiceSurcharge(version, req.Booking.ServiceLevel, subtotal)
	if err != nil {
		return PricingBreakdown{}, err
	}
	if err := validateCutoff(route, req.Booking, &warnings); err != nil {
		return PricingBreakdown{}, err
	}

	handoverAdjustment, err := calculateHandoverAdjustment(route, version, req.Booking, subtotal+serviceSurcharge)
	if err != nil {
		return PricingBreakdown{}, err
	}
	afterHandover := subtotal + serviceSurcharge + handoverAdjustment
	if afterHandover < 0 {
		afterHandover = 0
	}

	codFee := int64(0)
	if req.Booking.CodEnabled {
		codFee = calculateCodFee(version, req.Booking.CodAmountMinor)
	}
	insuranceFee := int64(0)
	if req.Booking.InsuranceEnabled {
		insuranceFee = percentOf(req.Booking.DeclaredValueMinor, version.InsuranceRatePercent)
	}

	step := route.RoundingStepMinor
	if step <= 0 {
		step = DefaultRoundingStep
	}
	unrounded := afterHandover + codFee + insuranceFee
	total := roundToStep(unrounded, step)
	rounding := total - unrounded

	failedDelivery := version.FailedDeliveryFeeMinor
	if failedDelivery < 0 {
		failedDelivery = 0
	}

	return PricingBreakdown{
		Base:               version.BasePriceMinor,
		WeightCharge:       weightCharge,
		SizeCharge:         sizeCharge,
		ServiceSurcharge:   serviceSurcharge,
		HandoverAdjustment: handoverAdjustment,
		CodFee:             codFee,
		InsuranceFee:       insuranceFee,
		Rounding:           rounding,
		Total:              total,
		ChargeableWeight:   chargeableKg,
		PriceVersionUsed:   version.ID,
		Warnings:           warnings,
		FailedDeliveryFee:  failedDelivery,
	}, nil
}

func selectPricingRoute(req PricingRequest) (PricingRoute, error) {
	if len(req.Routes) == 0 {
		return PricingRoute{}, ErrNoRateConfigured
	}
	bestScore := -1
	var best PricingRoute
	found := false
	for _, route := range req.Routes {
		if req.RouteID != "" && route.ID != req.RouteID {
			continue
		}
		score := 0
		if req.RouteID != "" {
			score = 100
		} else {
			originScore := zoneMatchScore(route.FromZoneID, route.FromGeoZoneID, req.OriginZoneID, req.OriginGeoZoneID, req.OriginParentGeoZoneID)
			destScore := zoneMatchScore(route.ToZoneID, route.ToGeoZoneID, req.DestinationZoneID, req.DestinationGeoZoneID, req.DestinationParentGeoZoneID)
			if originScore == 0 || destScore == 0 {
				continue
			}
			score = originScore + destScore
		}
		if !found || score > bestScore || (score == bestScore && route.ID < best.ID) {
			best = route
			bestScore = score
			found = true
		}
	}
	if !found {
		return PricingRoute{}, ErrRouteUnavailable
	}
	return best, nil
}

func zoneMatchScore(zoneID, geoZoneID, wantZoneID, wantGeoZoneID, wantParentGeoZoneID string) int {
	switch {
	case wantZoneID != "" && zoneID != "" && zoneID == wantZoneID:
		return 3
	case wantGeoZoneID != "" && geoZoneID != "" && geoZoneID == wantGeoZoneID:
		return 2
	case wantParentGeoZoneID != "" && geoZoneID != "" && geoZoneID == wantParentGeoZoneID:
		return 1
	default:
		return 0
	}
}

func selectPricingVersion(versions []PricingVersion, bookingDate time.Time) (PricingVersion, bool) {
	var best PricingVersion
	found := false
	bookingDay := dateOnly(bookingDate)
	for _, version := range versions {
		effectiveDay := dateOnly(version.EffectiveDate)
		if effectiveDay.After(bookingDay) {
			continue
		}
		if !found {
			best, found = version, true
			continue
		}
		bestDay := dateOnly(best.EffectiveDate)
		if effectiveDay.After(bestDay) || (effectiveDay.Equal(bestDay) && version.ID > best.ID) {
			best = version
		}
	}
	return best, found
}

func dateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func validateVersion(version PricingVersion) error {
	if version.BasePriceMinor < 0 || version.AdditionalWeightFeeMinor < 0 ||
		version.IncludedWeightKg < 0 || version.PickupFeeMinor < 0 ||
		version.HubDropoffDiscountMinor < 0 || version.CodFeeMinor < 0 ||
		version.CodFeePercent < 0 || version.InsuranceRatePercent < 0 ||
		version.FailedDeliveryFeeMinor < 0 {
		return ErrInvalidCalculation
	}
	if math.IsNaN(version.IncludedWeightKg) || math.IsInf(version.IncludedWeightKg, 0) ||
		math.IsNaN(version.CodFeePercent) || math.IsInf(version.CodFeePercent, 0) ||
		math.IsNaN(version.InsuranceRatePercent) || math.IsInf(version.InsuranceRatePercent, 0) {
		return ErrInvalidCalculation
	}
	return nil
}

func validateBookingAgainstRoute(route PricingRoute, booking PricingBooking) error {
	if booking.ActualWeightKg <= 0 || math.IsNaN(booking.ActualWeightKg) || math.IsInf(booking.ActualWeightKg, 0) {
		return ErrInvalidWeight
	}
	if route.MaxWeightKg > 0 && booking.ActualWeightKg > route.MaxWeightKg {
		return ErrWeightExceeded
	}
	if route.MaxBookingsPerDay > 0 && route.BookingsToday >= route.MaxBookingsPerDay {
		return ErrDailyCapacityReached
	}
	category := strings.TrimSpace(booking.Category)
	if category != "" {
		for _, restricted := range route.RestrictedCategories {
			if strings.EqualFold(strings.TrimSpace(restricted), category) {
				return ErrCategoryNotAllowed
			}
		}
	}
	handover := normalizeHandover(booking.HandoverMethod)
	switch handover {
	case "rider_pickup":
		if !route.PickupAvailable {
			return ErrRouteUnavailable
		}
	case "hub_dropoff":
		if !route.DropoffAvailable {
			return ErrRouteUnavailable
		}
	default:
		return ErrRouteUnavailable
	}
	level := strings.ToLower(strings.TrimSpace(booking.ServiceLevel))
	if level == "" {
		level = "standard"
	}
	switch level {
	case "standard", "same_day":
	case "instant":
		if !route.SameCity {
			return ErrInstantIntracityOnly
		}
	default:
		return ErrServiceUnavailable
	}
	return nil
}

func chargeableWeightKg(volumetricEnabled bool, booking PricingBooking) (float64, error) {
	weight := booking.ActualWeightKg
	if math.IsNaN(weight) || math.IsInf(weight, 0) || weight <= 0 {
		return 0, ErrInvalidWeight
	}
	if booking.LengthCM < 0 || booking.WidthCM < 0 || booking.HeightCM < 0 ||
		math.IsNaN(booking.LengthCM) || math.IsNaN(booking.WidthCM) || math.IsNaN(booking.HeightCM) ||
		math.IsInf(booking.LengthCM, 0) || math.IsInf(booking.WidthCM, 0) || math.IsInf(booking.HeightCM, 0) {
		return 0, ErrInvalidCalculation
	}
	if volumetricEnabled && booking.LengthCM > 0 && booking.WidthCM > 0 && booking.HeightCM > 0 {
		volumetric := booking.LengthCM * booking.WidthCM * booking.HeightCM / 5000
		if volumetric > weight {
			weight = volumetric
		}
	}
	// Round up to the next 0.5 kg with a small tolerance for binary noise.
	halfUnits := math.Ceil(weight*2 - 1e-9)
	if halfUnits < 1 {
		halfUnits = 1
	}
	return halfUnits / 2, nil
}

func calculateWeightCharge(version PricingVersion, chargeableKg float64) int64 {
	chargeable := new(big.Rat).SetInt64(int64(math.Round(chargeableKg * 2)))
	chargeable.Quo(chargeable, big.NewRat(2, 1))
	included := ratFromFloat(version.IncludedWeightKg)
	additional := new(big.Rat).Sub(chargeable, included)
	if additional.Sign() <= 0 {
		return 0
	}
	additional.Mul(additional, new(big.Rat).SetInt64(version.AdditionalWeightFeeMinor))
	return roundRatToInt64(additional)
}

func calculateSizeCharge(route PricingRoute, version PricingVersion, booking PricingBooking, warnings *[]string) (int64, error) {
	selected := strings.TrimSpace(booking.SizeTier)
	if selected == "" {
		return 0, nil
	}
	index := -1
	for i, tier := range version.SizeTiers {
		if strings.EqualFold(strings.TrimSpace(tier.Label), selected) {
			index = i
			break
		}
	}
	if index < 0 {
		return 0, ErrSizeTierInvalid
	}
	tier := version.SizeTiers[index]
	if tierFits(tier, booking) {
		return nonNegativeCharge(tier.ExtraChargeMinor), nil
	}
	if normalizeTierOverflow(route.TierOverflow) == TierOverflowBump {
		for _, next := range version.SizeTiers[index+1:] {
			if tierFits(next, booking) {
				*warnings = append(*warnings, fmt.Sprintf("Size tier moved from %s to %s because the package is larger.", tier.Label, next.Label))
				return nonNegativeCharge(next.ExtraChargeMinor), nil
			}
		}
	}
	return 0, ErrSizeTierOverflow
}

func tierFits(tier SizeTier, booking PricingBooking) bool {
	if tier.MaxLengthCM != nil && booking.LengthCM > *tier.MaxLengthCM {
		return false
	}
	if tier.MaxWidthCM != nil && booking.WidthCM > *tier.MaxWidthCM {
		return false
	}
	if tier.MaxHeightCM != nil && booking.HeightCM > *tier.MaxHeightCM {
		return false
	}
	return true
}

func normalizeTierOverflow(value string) string {
	if strings.EqualFold(strings.TrimSpace(value), TierOverflowBump) {
		return TierOverflowBump
	}
	return TierOverflowReject
}

func normalizeAfterCutoff(value string) string {
	if strings.EqualFold(strings.TrimSpace(value), AfterCutoffNextDay) {
		return AfterCutoffNextDay
	}
	return AfterCutoffReject
}

func calculateServiceSurcharge(version PricingVersion, serviceLevel string, subtotal int64) (int64, error) {
	level := strings.ToLower(strings.TrimSpace(serviceLevel))
	if level == "" || level == "standard" {
		return 0, nil
	}
	if level != "same_day" && level != "instant" {
		return 0, ErrServiceUnavailable
	}
	option, ok := version.ServiceOptions[level]
	if !ok || !option.Available {
		return 0, ErrServiceUnavailable
	}
	switch strings.ToLower(strings.TrimSpace(option.SurchargeType)) {
	case "percent":
		return percentOf(subtotal, option.Percent), nil
	case "flat", "":
		if option.FlatMinor < 0 {
			return 0, nil
		}
		return option.FlatMinor, nil
	default:
		return 0, ErrInvalidCalculation
	}
}

func validateCutoff(route PricingRoute, booking PricingBooking, warnings *[]string) error {
	level := strings.ToLower(strings.TrimSpace(booking.ServiceLevel))
	if level != "same_day" {
		return nil
	}
	cutoff := strings.TrimSpace(route.StandardCutoff)
	if cutoff == "" {
		return nil
	}
	bookingTime := strings.TrimSpace(booking.BookingTime)
	if bookingTime == "" {
		bookingTime = booking.BookingDate.Format("15:04")
	}
	cutoffMinutes, okCutoff := parseClockMinutes(cutoff)
	bookingMinutes, okBooking := parseClockMinutes(bookingTime)
	if !okCutoff || !okBooking {
		return nil
	}
	if bookingMinutes <= cutoffMinutes {
		return nil
	}
	if normalizeAfterCutoff(route.AfterCutoffAction) == AfterCutoffNextDay {
		*warnings = append(*warnings, "Same-day is not available after the standard cutoff. The booking moves to the next day.")
		return nil
	}
	return ErrAfterCutoff
}

func parseClockMinutes(value string) (int, bool) {
	parts := strings.Split(strings.TrimSpace(value), ":")
	if len(parts) < 2 {
		return 0, false
	}
	hour, errHour := strconv.Atoi(parts[0])
	minute, errMinute := strconv.Atoi(parts[1])
	if errHour != nil || errMinute != nil || hour < 0 || hour > 23 || minute < 0 || minute > 59 {
		return 0, false
	}
	return hour*60 + minute, true
}

func calculateHandoverAdjustment(route PricingRoute, version PricingVersion, booking PricingBooking, beforeHandover int64) (int64, error) {
	switch normalizeHandover(booking.HandoverMethod) {
	case "rider_pickup":
		if !route.PickupAvailable {
			return 0, ErrRouteUnavailable
		}
		if version.PickupFeeMinor < 0 {
			return 0, nil
		}
		return version.PickupFeeMinor, nil
	case "hub_dropoff":
		if !route.DropoffAvailable {
			return 0, ErrRouteUnavailable
		}
		discount := version.HubDropoffDiscountMinor
		if discount < 0 {
			discount = 0
		}
		if discount > beforeHandover {
			discount = beforeHandover
		}
		if discount < 0 {
			discount = 0
		}
		return -discount, nil
	default:
		return 0, ErrRouteUnavailable
	}
}

func normalizeHandover(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "pickup", "rider_pickup":
		return "rider_pickup"
	case "dropoff", "hub_dropoff":
		return "hub_dropoff"
	default:
		return ""
	}
}

func calculateCodFee(version PricingVersion, codAmountMinor int64) int64 {
	if codAmountMinor < 0 {
		codAmountMinor = 0
	}
	if strings.EqualFold(strings.TrimSpace(version.CodFeeType), "percent") {
		return percentOf(codAmountMinor, version.CodFeePercent)
	}
	if version.CodFeeMinor < 0 {
		return 0
	}
	return version.CodFeeMinor
}

func nonNegativeCharge(value int64) int64 {
	if value < 0 {
		return 0
	}
	return value
}

func percentOf(amountMinor int64, percent float64) int64 {
	if amountMinor <= 0 || percent <= 0 || math.IsNaN(percent) || math.IsInf(percent, 0) {
		return 0
	}
	value := ratFromFloat(percent)
	value.Mul(value, new(big.Rat).SetInt64(amountMinor))
	value.Quo(value, big.NewRat(100, 1))
	return roundRatToInt64(value)
}

func ratFromFloat(value float64) *big.Rat {
	if value == 0 || math.IsNaN(value) || math.IsInf(value, 0) {
		return new(big.Rat)
	}
	text := strconv.FormatFloat(value, 'f', -1, 64)
	rat, ok := new(big.Rat).SetString(text)
	if !ok {
		return new(big.Rat)
	}
	return rat
}

// roundRatToInt64 rounds a non-negative rational to the nearest integer,
// with a half rounded up.
func roundRatToInt64(value *big.Rat) int64 {
	if value == nil || value.Sign() <= 0 {
		return 0
	}
	numerator := new(big.Int).Set(value.Num())
	denominator := new(big.Int).Set(value.Denom())
	quotient, remainder := new(big.Int).QuoRem(numerator, denominator, new(big.Int))
	twiceRemainder := new(big.Int).Lsh(remainder, 1)
	if twiceRemainder.Cmp(denominator) >= 0 {
		quotient.Add(quotient, big.NewInt(1))
	}
	if !quotient.IsInt64() {
		return math.MaxInt64
	}
	return quotient.Int64()
}

func roundToStep(value, step int64) int64 {
	if step <= 1 {
		return value
	}
	if value <= 0 {
		return 0
	}
	return ((value + step/2) / step) * step
}
