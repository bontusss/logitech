package service

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

func validChain() []RouteLegCost {
	return []RouteLegCost{
		{OperatorType: OperatorSelf, FromGeoZoneID: "aba", ToGeoZoneID: "aba", AgreedCostMinor: 100_000, EstimatedDurationHours: 2, HandoverBufferHours: 1},
		{OperatorType: OperatorPartner, PartnerID: "p1", FromGeoZoneID: "aba", ToGeoZoneID: "lagos", AgreedCostMinor: 500_000, EstimatedDurationHours: 10, HandoverBufferHours: 2, TrackingMode: TrackingReferenceOnly},
		{OperatorType: OperatorPartner, PartnerID: "p2", FromGeoZoneID: "lagos", ToGeoZoneID: "lagos", AgreedCostMinor: 200_000, EstimatedDurationHours: 4, HandoverBufferHours: 1},
	}
}

func TestRouteWindowHoursAndTotalCost(t *testing.T) {
	legs := validChain()
	if got := RouteWindowHours(legs); got != 20 {
		t.Fatalf("window = %v, want 20", got)
	}
	if got := TotalLegCostMinor(legs); got != 800_000 {
		t.Fatalf("cost = %d, want 800000", got)
	}
}

func TestCalculateRouteMarginsNegativeWarning(t *testing.T) {
	legs := []RouteLegCost{{AgreedCostMinor: 500_000}, {AgreedCostMinor: 300_000}}
	options := []SellOption{{Speed: "standard", PriceMinor: 1_000_000}, {Speed: "same_day", PriceMinor: 700_000}}
	margins, warnings := CalculateRouteMargins(options, legs)
	if len(margins) != 2 {
		t.Fatalf("margins = %d, want 2", len(margins))
	}
	if margins[0].MarginMinor != 200_000 || margins[0].Negative {
		t.Fatalf("standard margin = %+v", margins[0])
	}
	if margins[1].MarginMinor != -100_000 || !margins[1].Negative {
		t.Fatalf("same_day margin = %+v", margins[1])
	}
	if !reflect.DeepEqual(warnings, []string{MarginWarningNegative}) {
		t.Fatalf("warnings = %v", warnings)
	}

	healthy, noWarnings := CalculateRouteMargins([]SellOption{{Speed: "standard", PriceMinor: 900_000}}, legs)
	if len(noWarnings) != 0 || healthy[0].MarginMinor != 100_000 {
		t.Fatalf("positive margin warned: %+v %v", healthy, noWarnings)
	}
}

func TestValidateRouteLegChain(t *testing.T) {
	if err := ValidateRouteLegChain(validChain(), "aba", "lagos"); err != nil {
		t.Fatalf("valid chain rejected: %v", err)
	}

	// One leg is not a multi-leg route.
	if err := ValidateRouteLegChain(validChain()[:1], "aba", "aba"); !errors.Is(err, ErrLegChainInvalid) {
		t.Fatalf("single leg err = %v", err)
	}

	// A gap between legs is rejected.
	gap := validChain()
	gap[2].FromGeoZoneID = "abuja"
	if err := ValidateRouteLegChain(gap, "aba", "lagos"); !errors.Is(err, ErrLegChainInvalid) {
		t.Fatalf("gap err = %v", err)
	}

	// Wrong origin or destination is rejected.
	if err := ValidateRouteLegChain(validChain(), "ph", "lagos"); !errors.Is(err, ErrLegChainInvalid) {
		t.Fatalf("origin err = %v", err)
	}
	if err := ValidateRouteLegChain(validChain(), "aba", "kano"); !errors.Is(err, ErrLegChainInvalid) {
		t.Fatalf("destination err = %v", err)
	}

	// Partner leg without a partner, and self leg with a partner, are rejected.
	noPartner := validChain()
	noPartner[1].PartnerID = ""
	if err := ValidateRouteLegChain(noPartner, "aba", "lagos"); !errors.Is(err, ErrLegOperatorInvalid) {
		t.Fatalf("missing partner err = %v", err)
	}
	selfWithPartner := validChain()
	selfWithPartner[0].PartnerID = "p1"
	if err := ValidateRouteLegChain(selfWithPartner, "aba", "lagos"); !errors.Is(err, ErrLegOperatorInvalid) {
		t.Fatalf("self with partner err = %v", err)
	}

	// Unknown tracking mode is rejected.
	badMode := validChain()
	badMode[1].TrackingMode = "webhook"
	if err := ValidateRouteLegChain(badMode, "aba", "lagos"); !errors.Is(err, ErrLegTrackingModeInvalid) {
		t.Fatalf("mode err = %v", err)
	}

	// A self-operated final leg must carry a manual pickup address.
	selfFinal := validChain()
	selfFinal[2].OperatorType = OperatorSelf
	selfFinal[2].PartnerID = ""
	if err := ValidateRouteLegChain(selfFinal, "aba", "lagos"); !errors.Is(err, ErrLegPickupAddressRequired) {
		t.Fatalf("self final err = %v", err)
	}
	selfFinal[2].PickupAddress = "12 Market Road, Lagos"
	if err := ValidateRouteLegChain(selfFinal, "aba", "lagos"); err != nil {
		t.Fatalf("self final with address rejected: %v", err)
	}
}

func TestValidateHandover(t *testing.T) {
	if err := ValidateHandover("", ""); !errors.Is(err, ErrHandoverProofRequired) {
		t.Fatalf("empty handover err = %v", err)
	}
	if err := ValidateHandover("GIG-123", ""); err != nil {
		t.Fatalf("waybill only rejected: %v", err)
	}
	if err := ValidateHandover("", "file-id"); err != nil {
		t.Fatalf("photo only rejected: %v", err)
	}
}

func TestProviderLegStatusAllowed(t *testing.T) {
	for _, status := range []string{LegStatusAssigned, LegStatusPickedUp, LegStatusInTransit, LegStatusArrivedAtHub,
		LegStatusOutForDelivery, LegStatusReadyForCollection, LegStatusException, LegStatusDeliveryFailed, LegStatusReturned} {
		if !ProviderLegStatusAllowed(status) {
			t.Fatalf("%s should be allowed", status)
		}
	}
	for _, status := range []string{LegStatusPending, LegStatusDelivered, LegStatusCancelled, "delivered", ""} {
		if ProviderLegStatusAllowed(status) {
			t.Fatalf("%s should not be allowed", status)
		}
	}
}

func TestExpectedByAndStale(t *testing.T) {
	start := time.Date(2026, 12, 19, 8, 0, 0, 0, time.UTC)
	expected := ComputeExpectedBy(start, 10, 2)
	if !expected.Equal(start.Add(12 * time.Hour)) {
		t.Fatalf("expected = %v", expected)
	}
	if LegIsStale(expected.Add(-time.Minute), &expected, nil) {
		t.Fatal("leg before expected time flagged stale")
	}
	if !LegIsStale(expected.Add(time.Minute), &expected, nil) {
		t.Fatal("leg past expected time not flagged stale")
	}
	completed := expected.Add(time.Minute)
	if LegIsStale(completed.Add(time.Hour), &expected, &completed) {
		t.Fatal("completed leg flagged stale")
	}
	if LegIsStale(expected.Add(time.Hour), nil, nil) {
		t.Fatal("leg without expected time flagged stale")
	}
}

func TestDeliveryStatusForLeg(t *testing.T) {
	cases := map[string]string{
		LegStatusAssigned:           "assigned",
		LegStatusPickedUp:           "picked_up",
		LegStatusInTransit:          "in_transit",
		LegStatusArrivedAtHub:       "in_transit",
		LegStatusOutForDelivery:     "out_for_delivery",
		LegStatusReadyForCollection: "ready_for_collection",
		LegStatusException:          "exception",
		LegStatusDeliveryFailed:     "delivery_failed",
		LegStatusReturned:           "returned",
		LegStatusDelivered:          "delivered",
	}
	for leg, want := range cases {
		got, ok := DeliveryStatusForLeg(leg)
		if !ok || got != want {
			t.Fatalf("DeliveryStatusForLeg(%s) = %q, %v; want %q", leg, got, ok, want)
		}
	}
	if _, ok := DeliveryStatusForLeg(LegStatusPending); ok {
		t.Fatal("pending should not change the delivery status")
	}
}

func TestResolveCollectionPoint(t *testing.T) {
	address, hours := ResolveCollectionPoint("", "", "5 GIG Way, Lagos", "Mon-Sat 8-6")
	if address != "5 GIG Way, Lagos" || hours != "Mon-Sat 8-6" {
		t.Fatalf("partner default = %q %q", address, hours)
	}
	address, hours = ResolveCollectionPoint(" 12 Market Rd, Ikeja ", "9-5", "5 GIG Way, Lagos", "Mon-Sat 8-6")
	if address != "12 Market Rd, Ikeja" || hours != "9-5" {
		t.Fatalf("manual override = %q %q", address, hours)
	}
	address, hours = ResolveCollectionPoint("", "7-3", "5 GIG Way, Lagos", "Mon-Sat 8-6")
	if address != "5 GIG Way, Lagos" || hours != "7-3" {
		t.Fatalf("address fallback with manual hours = %q %q", address, hours)
	}
}
