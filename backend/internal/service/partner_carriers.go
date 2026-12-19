package service

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

// Partner carriers: partner types, explicit multi-leg route rules, custody and
// leg status vocabulary shared by the API layer and the provider dashboard.

const (
	PartnerTypeInterstateCarrier  = "interstate_carrier"
	PartnerTypeDestinationCourier = "destination_courier"
	PartnerTypeMotorPark          = "motor_park"
	PartnerTypeOwnFleet           = "own_fleet"

	OperatorSelf    = "self"
	OperatorPartner = "partner"

	TrackingReferenceOnly    = "reference_only"
	TrackingProviderReported = "provider_reported"

	LegStatusPending            = "pending"
	LegStatusAssigned           = "assigned"
	LegStatusPickedUp           = "picked_up"
	LegStatusInTransit          = "in_transit"
	LegStatusArrivedAtHub       = "arrived_at_hub"
	LegStatusOutForDelivery     = "out_for_delivery"
	LegStatusReadyForCollection = "ready_for_collection"
	LegStatusDelivered          = "delivered"
	LegStatusException          = "exception"
	LegStatusDeliveryFailed     = "delivery_failed"
	LegStatusReturned           = "returned"
	LegStatusCancelled          = "cancelled"

	TimelineSourceProvider = "provider"
	TimelineSourcePartner  = "partner"
	TimelineSourceSystem   = "system"
	TimelineSourceCustomer = "customer"

	FinalDeliveryDoorstep    = "doorstep"
	FinalDeliveryPickupPoint = "pickup_point"

	MarginWarningNegative = "negative_margin"
)

var (
	ErrPartnerTypeInvalid       = errors.New("service: partner type is invalid")
	ErrLegChainInvalid          = errors.New("service: route legs must form a connected chain between the route zones")
	ErrLegOperatorInvalid       = errors.New("service: leg operator is invalid")
	ErrLegTrackingModeInvalid   = errors.New("service: leg tracking mode is invalid")
	ErrLegPickupAddressRequired = errors.New("service: the final leg needs a pickup address when the provider operates it")
	ErrLegStatusInvalid         = errors.New("service: leg status is not allowed")
	ErrHandoverProofRequired    = errors.New("service: a handover needs a waybill number or a proof photo")
	ErrLegAlreadyStarted        = errors.New("service: the leg has already started")
	ErrLegNotLast               = errors.New("service: only the final leg can be collected or delivered")
)

// ValidPartnerType reports whether value is a supported partner type.
func ValidPartnerType(value string) bool {
	switch value {
	case PartnerTypeInterstateCarrier, PartnerTypeDestinationCourier, PartnerTypeMotorPark, PartnerTypeOwnFleet:
		return true
	default:
		return false
	}
}

// ValidTrackingMode reports whether value is a supported leg tracking mode.
func ValidTrackingMode(value string) bool {
	return value == TrackingReferenceOnly || value == TrackingProviderReported
}

// RouteLegCost is the money and time information of one leg. It is used for
// the route delivery window and the provider-only margin.
type RouteLegCost struct {
	OperatorType           string
	PartnerID              string
	FromGeoZoneID          string
	ToGeoZoneID            string
	AgreedCostMinor        int64
	EstimatedDurationHours float64
	HandoverBufferHours    float64
	TrackingMode           string
	PickupAddress          string
	PickupHours            string
}

// RouteWindowHours is the delivery window of a multi-leg route: every leg's
// duration plus its handover buffer. Partial hours round up to the next hour
// at the minute of use, so this keeps one decimal place.
func RouteWindowHours(legs []RouteLegCost) float64 {
	total := 0.0
	for _, leg := range legs {
		if leg.EstimatedDurationHours > 0 {
			total += leg.EstimatedDurationHours
		}
		if leg.HandoverBufferHours > 0 {
			total += leg.HandoverBufferHours
		}
	}
	return math.Round(total*100) / 100
}

// TotalLegCostMinor is what the provider pays all partners and own legs
// together. It never enters the customer price.
func TotalLegCostMinor(legs []RouteLegCost) int64 {
	var total int64
	for _, leg := range legs {
		if leg.AgreedCostMinor > 0 {
			total += leg.AgreedCostMinor
		}
	}
	return total
}

// SellOption is one customer-facing price on a route (base price or a service
// option). Margin is calculated per option.
type SellOption struct {
	Speed      string
	PriceMinor int64
}

// OptionMargin is the provider-only margin of one sell option.
type OptionMargin struct {
	Speed              string
	SellPriceMinor     int64
	TotalLegCostMinor  int64
	MarginMinor        int64
	Negative           bool
}

// CalculateRouteMargins returns one margin row per sell option and a warning
// list. A negative margin is a warning only: saving is never blocked.
func CalculateRouteMargins(options []SellOption, legs []RouteLegCost) ([]OptionMargin, []string) {
	cost := TotalLegCostMinor(legs)
	margins := make([]OptionMargin, 0, len(options))
	negative := false
	for _, option := range options {
		margin := option.PriceMinor - cost
		if margin < 0 {
			negative = true
		}
		margins = append(margins, OptionMargin{
			Speed:             option.Speed,
			SellPriceMinor:    option.PriceMinor,
			TotalLegCostMinor: cost,
			MarginMinor:       margin,
			Negative:          margin < 0,
		})
	}
	warnings := []string{}
	if negative {
		warnings = append(warnings, MarginWarningNegative)
	}
	return margins, warnings
}

// ValidateRouteLegChain checks the legs of an explicit multi-leg route:
// at least two legs, every leg has a valid operator and tracking mode,
// non-negative cost and time, the chain starts at the route origin, every leg
// ends where the next one starts, and the last leg ends at the route
// destination. A self-operated final leg must carry a manual pickup address
// because it has no partner handover address to fall back to.
func ValidateRouteLegChain(legs []RouteLegCost, originGeoZoneID, destinationGeoZoneID string) error {
	if len(legs) < 2 {
		return fmt.Errorf("%w: add at least two legs", ErrLegChainInvalid)
	}
	for i, leg := range legs {
		switch leg.OperatorType {
		case OperatorSelf:
			if strings.TrimSpace(leg.PartnerID) != "" {
				return fmt.Errorf("%w: leg %d is self-operated and cannot name a partner", ErrLegOperatorInvalid, i+1)
			}
		case OperatorPartner:
			if strings.TrimSpace(leg.PartnerID) == "" {
				return fmt.Errorf("%w: leg %d needs a partner", ErrLegOperatorInvalid, i+1)
			}
		default:
			return fmt.Errorf("%w: leg %d must be self or partner", ErrLegOperatorInvalid, i+1)
		}
		if leg.AgreedCostMinor < 0 {
			return fmt.Errorf("%w: leg %d cost cannot be negative", ErrLegChainInvalid, i+1)
		}
		if leg.EstimatedDurationHours < 0 || leg.HandoverBufferHours < 0 {
			return fmt.Errorf("%w: leg %d time cannot be negative", ErrLegChainInvalid, i+1)
		}
		mode := strings.TrimSpace(leg.TrackingMode)
		if mode != "" && !ValidTrackingMode(mode) {
			return fmt.Errorf("%w: leg %d", ErrLegTrackingModeInvalid, i+1)
		}
		if strings.TrimSpace(leg.FromGeoZoneID) == "" || strings.TrimSpace(leg.ToGeoZoneID) == "" {
			return fmt.Errorf("%w: leg %d needs a start and an end city", ErrLegChainInvalid, i+1)
		}
		if i == 0 && leg.FromGeoZoneID != originGeoZoneID {
			return fmt.Errorf("%w: the first leg must start at the route origin", ErrLegChainInvalid)
		}
		if i > 0 && leg.FromGeoZoneID != legs[i-1].ToGeoZoneID {
			return fmt.Errorf("%w: leg %d must start where leg %d ends", ErrLegChainInvalid, i+1, i)
		}
	}
	last := legs[len(legs)-1]
	if last.ToGeoZoneID != destinationGeoZoneID {
		return fmt.Errorf("%w: the last leg must end at the route destination", ErrLegChainInvalid)
	}
	if last.OperatorType == OperatorSelf && strings.TrimSpace(last.PickupAddress) == "" {
		return ErrLegPickupAddressRequired
	}
	return nil
}

// ValidateHandover enforces the proof rule for a custody transfer: at least a
// waybill/reference number or a proof photo must be supplied.
func ValidateHandover(waybillReference, proofFileID string) error {
	if strings.TrimSpace(waybillReference) == "" && strings.TrimSpace(proofFileID) == "" {
		return ErrHandoverProofRequired
	}
	return nil
}

// Leg statuses the provider may set by hand. Delivered is completed only
// through the delivery verification flow, and cancelled is an order action.
func ProviderLegStatusAllowed(status string) bool {
	switch status {
	case LegStatusAssigned, LegStatusPickedUp, LegStatusInTransit, LegStatusArrivedAtHub,
		LegStatusOutForDelivery, LegStatusReadyForCollection, LegStatusException,
		LegStatusDeliveryFailed, LegStatusReturned:
		return true
	default:
		return false
	}
}

// startsLeg reports whether moving to status starts the leg clock.
func startsLeg(status string) bool {
	return status == LegStatusPickedUp || status == LegStatusInTransit || status == LegStatusArrivedAtHub ||
		status == LegStatusOutForDelivery || status == LegStatusReadyForCollection
}

// ComputeExpectedBy is the expected completion time of a leg once it starts:
// duration plus handover buffer.
func ComputeExpectedBy(startedAt time.Time, durationHours, bufferHours float64) time.Time {
	total := durationHours + bufferHours
	if total < 0 {
		total = 0
	}
	return startedAt.Add(time.Duration(total * float64(time.Hour)))
}

// LegIsStale reports whether a current, unfinished leg is past its expected
// time without a completed update. A nil expected time is never stale.
func LegIsStale(now time.Time, expectedBy, completedAt *time.Time) bool {
	if expectedBy == nil || completedAt != nil {
		return false
	}
	return now.After(*expectedBy)
}

// DeliveryStatusForLeg maps a fine leg status to the coarse delivery status
// old views understand. ok is false when the delivery row should stay as is.
func DeliveryStatusForLeg(legStatus string) (string, bool) {
	switch legStatus {
	case LegStatusAssigned:
		return "assigned", true
	case LegStatusPickedUp:
		return "picked_up", true
	case LegStatusInTransit, LegStatusArrivedAtHub:
		return "in_transit", true
	case LegStatusOutForDelivery:
		return "out_for_delivery", true
	case LegStatusReadyForCollection:
		return "ready_for_collection", true
	case LegStatusException:
		return "exception", true
	case LegStatusDeliveryFailed:
		return "delivery_failed", true
	case LegStatusReturned:
		return "returned", true
	case LegStatusDelivered:
		return "delivered", true
	default:
		return "", false
	}
}

// ResolveCollectionPoint returns the address and hours a customer collects
// from on the final leg: the provider's manual pickup address when set,
// otherwise the partner's handover address and hours.
func ResolveCollectionPoint(pickupAddress, pickupHours, partnerHandoverAddress, partnerHandoverHours string) (string, string) {
	address := strings.TrimSpace(pickupAddress)
	hours := strings.TrimSpace(pickupHours)
	if address == "" {
		address = strings.TrimSpace(partnerHandoverAddress)
		if hours == "" {
			hours = strings.TrimSpace(partnerHandoverHours)
		}
	}
	return address, hours
}
