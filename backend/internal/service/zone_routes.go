package service

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"
)

// SizeTier is an optional package-size band. A tier matches when every max
// dimension it sets is at least the package dimension. Tiers are evaluated in
// the order the provider saved them (normally Small, Medium, Large).
type SizeTier struct {
	Label            string   `json:"label"`
	ExtraChargeMinor int64    `json:"extra_charge_minor"`
	MaxLengthCM      *float64 `json:"max_length_cm,omitempty"`
	MaxWidthCM       *float64 `json:"max_width_cm,omitempty"`
	MaxHeightCM      *float64 `json:"max_height_cm,omitempty"`
}

// ParseSizeTiers reads the jsonb size_tiers column into tier definitions.
func ParseSizeTiers(raw []byte) []SizeTier {
	if len(raw) == 0 {
		return nil
	}
	var tiers []SizeTier
	if err := json.Unmarshal(raw, &tiers); err != nil {
		return nil
	}
	return tiers
}

// ZoneRoutePricing is one directional provider rate between two service zones.
// The route price covers IncludedWeightKg; every additional kilogram is billed
// at AdditionalWeightFeeMinor. All optional fees default to zero.
type ZoneRoutePricing struct {
	BasePriceMinor           int64
	IncludedWeightKg         float64
	AdditionalWeightFeeMinor int64
	PickupFeeMinor           int64
	HubDropoffDiscountMinor  int64
	SizeTiers                []SizeTier
	VolumetricWeightEnabled  bool
	CodFeeType               string
	CodFeeMinor              int64
	CodFeePercent            float64
	InsuranceRatePercent     float64
	FailedDeliveryFeeMinor   int64
}

// ZoneRoutePriceResult is the server-calculated price for a parcel.
type ZoneRoutePriceResult struct {
	BasePriceMinor         int64        `json:"base_price_minor"`
	ChargeableWeightKg     float64      `json:"chargeable_weight_kg"`
	VolumetricWeightKg     float64      `json:"volumetric_weight_kg,omitempty"`
	IncludedWeightKg       float64      `json:"included_weight_kg"`
	AdditionalWeightKg     float64      `json:"additional_weight_kg"`
	SizeTierLabel          string       `json:"size_tier_label,omitempty"`
	SizeTierExtraMinor     int64        `json:"size_tier_extra_minor,omitempty"`
	ModeFeeMinor           int64        `json:"mode_fee_minor,omitempty"`
	CodFeeMinor            int64        `json:"cod_fee_minor,omitempty"`
	DiscountMinor          int64        `json:"discount_minor,omitempty"`
	AdditionalChargesMinor int64        `json:"additional_charges_minor"`
	TotalMinor             int64        `json:"total_minor"`
	Breakdown              []RateCharge `json:"breakdown"`
}

// CalculateZoneRoutePrice applies the included-weight allowance and per-kg fee
// without package dimensions or a service mode. Existing callers keep working.
func CalculateZoneRoutePrice(pricing ZoneRoutePricing, weightKg float64) (ZoneRoutePriceResult, error) {
	return CalculateZoneRoutePriceForPackage(pricing, MarketplacePackage{WeightKg: weightKg, Category: "other"}, "pickup", 0)
}

// CalculateZoneRoutePriceForPackage adapts the legacy marketplace pricing
// input to PriceBooking so every price goes through the same ordered engine.
func CalculateZoneRoutePriceForPackage(pricing ZoneRoutePricing, pkg MarketplacePackage, mode string, declaredValueMinor int64) (ZoneRoutePriceResult, error) {
	if pricing.BasePriceMinor < 0 || pricing.AdditionalWeightFeeMinor < 0 || pricing.IncludedWeightKg < 0 ||
		pricing.PickupFeeMinor < 0 || pricing.HubDropoffDiscountMinor < 0 {
		return ZoneRoutePriceResult{}, ErrNoRateConfigured
	}
	if pkg.WeightKg <= 0 || math.IsNaN(pkg.WeightKg) || math.IsInf(pkg.WeightKg, 0) {
		return ZoneRoutePriceResult{}, ErrInvalidWeight
	}

	tierLabel := ""
	selectedTier := ""
	if tier, ok := matchSizeTier(pricing.SizeTiers, pkg); ok {
		tierLabel = tier.Label
		selectedTier = tier.Label
	}
	version := PricingVersion{
		ID:                       "current",
		EffectiveDate:            time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC),
		BasePriceMinor:           pricing.BasePriceMinor,
		IncludedWeightKg:         pricing.IncludedWeightKg,
		AdditionalWeightFeeMinor: pricing.AdditionalWeightFeeMinor,
		PickupFeeMinor:           pricing.PickupFeeMinor,
		HubDropoffDiscountMinor:  pricing.HubDropoffDiscountMinor,
		SizeTiers:                pricing.SizeTiers,
		VolumetricEnabled:        pricing.VolumetricWeightEnabled,
		CodFeeType:               pricing.CodFeeType,
		CodFeeMinor:              pricing.CodFeeMinor,
		CodFeePercent:            pricing.CodFeePercent,
	}
	codEnabled := pricing.CodFeeMinor > 0 || pricing.CodFeePercent > 0
	handover := "rider_pickup"
	if mode == "dropoff" {
		handover = "hub_dropoff"
	}
	route := PricingRoute{
		ID:               "route",
		Active:           true,
		PickupAvailable:  true,
		DropoffAvailable: true,
		SameCity:         true,
		Versions:         []PricingVersion{version},
	}
	booking := PricingBooking{
		ActualWeightKg:     pkg.WeightKg,
		LengthCM:           pkg.LengthCM,
		WidthCM:            pkg.WidthCM,
		HeightCM:           pkg.HeightCM,
		SizeTier:           selectedTier,
		ServiceLevel:       "standard",
		HandoverMethod:     handover,
		CodEnabled:         codEnabled,
		CodAmountMinor:     pricing.BasePriceMinor,
		InsuranceEnabled:   declaredValueMinor > 0 && pricing.InsuranceRatePercent > 0,
		DeclaredValueMinor: declaredValueMinor,
		Category:           pkg.Category,
		BookingDate:        time.Date(2000, 1, 1, 9, 0, 0, 0, time.UTC),
	}
	paid, err := PriceBooking(PricingRequest{Routes: []PricingRoute{route}, RouteID: route.ID, Booking: booking})
	if err != nil {
		return ZoneRoutePriceResult{}, err
	}

	volumetricKg := 0.0
	if pricing.VolumetricWeightEnabled && pkg.LengthCM > 0 && pkg.WidthCM > 0 && pkg.HeightCM > 0 {
		volumetricKg = pkg.LengthCM * pkg.WidthCM * pkg.HeightCM / 5000
	}
	additionalKg := math.Max(0, paid.ChargeableWeight-pricing.IncludedWeightKg)
	modeFee := maxInt64(0, paid.HandoverAdjustment)
	discount := maxInt64(0, -paid.HandoverAdjustment)
	breakdown := []RateCharge{{
		Name:        "Route price",
		Description: fmt.Sprintf("Covers up to %s kg", formatKg(pricing.IncludedWeightKg)),
		AmountMinor: paid.Base,
	}}
	if volumetricKg > pkg.WeightKg {
		breakdown[0].Description += fmt.Sprintf("; %s kg volumetric", formatKg(volumetricKg))
	}
	if paid.WeightCharge > 0 {
		breakdown = append(breakdown, RateCharge{Name: "Additional weight", Description: fmt.Sprintf("%s kg beyond the included allowance", formatKg(additionalKg)), AmountMinor: paid.WeightCharge})
	}
	if paid.SizeCharge > 0 {
		breakdown = append(breakdown, RateCharge{Name: "Size tier", Description: tierLabel, AmountMinor: paid.SizeCharge})
	}
	if paid.ServiceSurcharge > 0 {
		breakdown = append(breakdown, RateCharge{Name: "Service surcharge", Description: "Faster service option", AmountMinor: paid.ServiceSurcharge})
	}
	if modeFee > 0 {
		breakdown = append(breakdown, RateCharge{Name: "Pickup fee", Description: "Rider collection from the sender", AmountMinor: modeFee})
	}
	if discount > 0 {
		breakdown = append(breakdown, RateCharge{Name: "Hub drop-off discount", Description: "Discount for bringing the parcel to a hub", AmountMinor: -discount})
	}
	if paid.CodFee > 0 {
		breakdown = append(breakdown, RateCharge{Name: "Cash on delivery fee", Description: "Fee for collecting payment on delivery", AmountMinor: paid.CodFee})
	}
	if paid.InsuranceFee > 0 {
		breakdown = append(breakdown, RateCharge{Name: "Insurance", Description: "Declared value cover", AmountMinor: paid.InsuranceFee})
	}
	if paid.Rounding != 0 {
		breakdown = append(breakdown, RateCharge{Name: "Rounding", Description: "Rounded to the nearest price step", AmountMinor: paid.Rounding})
	}
	additionalCharges := paid.WeightCharge + paid.SizeCharge + paid.ServiceSurcharge + modeFee + paid.CodFee + paid.InsuranceFee + paid.Rounding

	return ZoneRoutePriceResult{
		BasePriceMinor:         paid.Base,
		ChargeableWeightKg:     paid.ChargeableWeight,
		VolumetricWeightKg:     volumetricKg,
		IncludedWeightKg:       pricing.IncludedWeightKg,
		AdditionalWeightKg:     additionalKg,
		SizeTierLabel:          tierLabel,
		SizeTierExtraMinor:     paid.SizeCharge,
		ModeFeeMinor:           modeFee,
		CodFeeMinor:            paid.CodFee,
		DiscountMinor:          discount,
		AdditionalChargesMinor: additionalCharges,
		TotalMinor:             paid.Total,
		Breakdown:              breakdown,
	}, nil
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

func matchSizeTier(tiers []SizeTier, pkg MarketplacePackage) (SizeTier, bool) {
	for _, tier := range tiers {
		if tier.Label == "" {
			continue
		}
		if tier.MaxLengthCM != nil || tier.MaxWidthCM != nil || tier.MaxHeightCM != nil {
			if pkg.LengthCM <= 0 || pkg.WidthCM <= 0 || pkg.HeightCM <= 0 {
				continue
			}
		}
		if tier.MaxLengthCM != nil && pkg.LengthCM > *tier.MaxLengthCM {
			continue
		}
		if tier.MaxWidthCM != nil && pkg.WidthCM > *tier.MaxWidthCM {
			continue
		}
		if tier.MaxHeightCM != nil && pkg.HeightCM > *tier.MaxHeightCM {
			continue
		}
		return tier, true
	}
	return SizeTier{}, false
}

func formatKg(value float64) string {
	if math.Abs(value-math.Round(value)) < 0.005 {
		return fmt.Sprintf("%.0f", value)
	}
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", value), "0"), ".")
}

// MarketplaceServiceOption is one speed a provider offers on a route. Price is
// the option base before the route's extra-weight fee is applied.
type MarketplaceServiceOption struct {
	ID                string   `json:"id"`
	Speed             string   `json:"speed"`
	Label             string   `json:"label"`
	PriceMinor        int64    `json:"price_minor"`
	TotalPriceMinor   int64    `json:"total_price_minor"`
	DeliveryHours     *float64 `json:"delivery_hours,omitempty"`
	CutoffTime        string   `json:"cutoff_time,omitempty"`
	Available         bool     `json:"available"`
	UnavailableReason string   `json:"unavailable_reason,omitempty"`
}

func serviceSpeedLabel(speed string) string {
	switch speed {
	case "instant":
		return "Instant"
	case "same_day":
		return "Same-day"
	default:
		return "Standard"
	}
}

// ZoneRouteProvider is one active directional provider route matched for a
// marketplace lane.
type ZoneRouteProvider struct {
	CompanyID              string
	CompanyName            string
	CompanySlug            string
	BookingSlug            string
	LogoURL                string
	PublicDescription      string
	RouteID                string
	FromZoneID             string
	FromZoneName           string
	FromState              string
	FromLGA                string
	ToZoneID               string
	ToZoneName             string
	ToState                string
	ToLGA                  string
	DropoffBranchName      string
	DropoffBranchAddress   string
	Pricing                ZoneRoutePricing
	PickupAvailable        bool
	DropoffAvailable       bool
	EstimatedPickupHours   *float64
	EstimatedDeliveryHours *float64
	AcceptedCategories     []string
	ProhibitedCategories   []string
	ProviderRating         float64
	ServiceOptions         []MarketplaceServiceOption
	// ProviderResponseMinutes is the average time this provider takes to
	// answer a quote request. Zero means there is no history yet.
	ProviderResponseMinutes float64
}

// BuildZoneRouteQuote converts a matched directional route into a marketplace
// quote. It never falls back to a reverse route, a provider's home address, or
// a service mode the route does not offer.
func BuildZoneRouteQuote(provider ZoneRouteProvider, req MarketplaceRouteRequest, expiresAt time.Time) (MarketplaceQuote, error) {
	mode := req.ServiceMode
	if mode == "" {
		mode = "pickup"
	}
	switch mode {
	case "pickup":
		if !provider.PickupAvailable {
			return MarketplaceQuote{}, ErrRouteUnavailable
		}
	case "dropoff":
		if !provider.DropoffAvailable {
			return MarketplaceQuote{}, ErrRouteUnavailable
		}
	default:
		return MarketplaceQuote{}, ErrRouteUnavailable
	}
	if !ItemCategoryAllowed(req.Package.Category, provider.AcceptedCategories, provider.ProhibitedCategories) {
		return MarketplaceQuote{}, ErrCategoryNotAllowed
	}
	price, err := CalculateZoneRoutePriceForPackage(provider.Pricing, req.Package, mode, 0)
	if err != nil {
		return MarketplaceQuote{}, err
	}

	// Price every speed the provider attached to this route, then pick one as
	// the default: standard when it is available, otherwise the cheapest
	// available option. The chips let the shipper choose another speed.
	options := make([]MarketplaceServiceOption, 0, len(provider.ServiceOptions))
	for _, option := range provider.ServiceOptions {
		optionPricing := provider.Pricing
		optionPricing.BasePriceMinor = option.PriceMinor
		optionTotal, calcErr := CalculateZoneRoutePriceForPackage(optionPricing, req.Package, mode, 0)
		if calcErr != nil {
			continue
		}
		option.Label = serviceSpeedLabel(option.Speed)
		option.TotalPriceMinor = optionTotal.TotalMinor
		options = append(options, option)
	}
	if len(options) == 0 {
		options = append(options, MarketplaceServiceOption{
			Speed: "standard", Label: serviceSpeedLabel("standard"),
			PriceMinor: provider.Pricing.BasePriceMinor, TotalPriceMinor: price.TotalMinor,
			DeliveryHours: provider.EstimatedDeliveryHours, Available: true,
		})
	}
	var chosen *MarketplaceServiceOption
	for i := range options {
		if options[i].Speed == "standard" && options[i].Available {
			chosen = &options[i]
			break
		}
	}
	if chosen == nil {
		for i := range options {
			if options[i].Available && (chosen == nil || options[i].TotalPriceMinor < chosen.TotalPriceMinor) {
				chosen = &options[i]
			}
		}
	}
	if chosen == nil {
		chosen = &options[0]
	}
	chosenPricing := provider.Pricing
	chosenPricing.BasePriceMinor = chosen.PriceMinor
	price, err = CalculateZoneRoutePriceForPackage(chosenPricing, req.Package, mode, 0)
	if err != nil {
		return MarketplaceQuote{}, err
	}

	deliveryMethod := "door-to-door"
	if mode == "dropoff" {
		deliveryMethod = "terminal-to-door"
	}

	hoursForQuote := provider.EstimatedDeliveryHours
	if chosen.DeliveryHours != nil {
		hoursForQuote = chosen.DeliveryHours
	}
	estimatedDelivery := "3–5 days"
	estimatedDurationDays := 4
	if hoursForQuote != nil && *hoursForQuote > 0 {
		hours := *hoursForQuote
		estimatedDelivery = "Delivery in " + formatLegDuration(hours)
		estimatedDurationDays = int(math.Ceil(hours / 24))
	}
	estimatedPickup := ""
	var pickupHours *float64
	if provider.EstimatedPickupHours != nil && *provider.EstimatedPickupHours > 0 {
		hours := *provider.EstimatedPickupHours
		pickupHours = &hours
		estimatedPickup = "Pickup within " + formatLegDuration(hours)
	}
	var deliveryHours *float64
	if hoursForQuote != nil && *hoursForQuote > 0 {
		hours := *hoursForQuote
		deliveryHours = &hours
	}

	return MarketplaceQuote{
		QuoteReference:          NewMarketplaceQuoteReference(),
		ProviderID:              provider.CompanyID,
		ProviderName:            provider.CompanyName,
		ProviderLogo:            provider.LogoURL,
		ProviderSlug:            provider.CompanySlug,
		ProviderRating:          provider.ProviderRating,
		BookingSlug:             provider.BookingSlug,
		ServiceMode:             mode,
		ServiceKey:              "zone_route",
		ServiceName:             "Zone route",
		OriginState:             provider.FromState,
		OriginCity:              provider.FromLGA,
		OriginZoneName:          provider.FromZoneName,
		DestinationState:        provider.ToState,
		DestinationCity:         provider.ToLGA,
		DestinationZoneName:     provider.ToZoneName,
		DropoffBranchName:       provider.DropoffBranchName,
		DropoffBranchAddress:    provider.DropoffBranchAddress,
		BasePriceMinor:          price.BasePriceMinor,
		ChargeableWeightKg:      price.ChargeableWeightKg,
		AdditionalChargesMinor:  price.AdditionalChargesMinor,
		DiscountMinor:           price.DiscountMinor,
		TotalPriceMinor:         price.TotalMinor,
		Currency:                "NGN",
		EstimatedDelivery:       estimatedDelivery,
		EstimatedDurationDays:   estimatedDurationDays,
		EstimatedPickup:         estimatedPickup,
		EstimatedPickupHours:    pickupHours,
		EstimatedDeliveryHours:  deliveryHours,
		PickupAvailable:         provider.PickupAvailable,
		DropoffAvailable:        provider.DropoffAvailable,
		DeliveryAvailable:       true,
		DeliveryMethod:          deliveryMethod,
		PriceConfirmationType:   "confirmed",
		ServiceOptions:          options,
		ProviderResponseMinutes: provider.ProviderResponseMinutes,
		Status:                  "active",
		ExpiresAt:               expiresAt,
		Breakdown:               price.Breakdown,
		DistanceKm:              0,
		Conditions:              strings.TrimSpace(provider.PublicDescription),
	}, nil
}

// formatLegDuration renders a configured hourly window for display.
func formatLegDuration(hours float64) string {
	switch {
	case hours <= 0:
		return ""
	case hours < 1:
		return "under 1h"
	case hours < 24:
		rounded := math.Round(hours)
		if rounded < 1 {
			rounded = 1
		}
		return fmt.Sprintf("%.0fh", rounded)
	default:
		days := math.Ceil(hours/24 - 1e-9)
		if days <= 1 {
			return "1 day"
		}
		return fmt.Sprintf("%.0f days", days)
	}
}
