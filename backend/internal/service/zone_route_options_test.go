package service

import (
	"testing"
	"time"
)

func optionTestProvider() ZoneRouteProvider {
	pickupHours := 2.0
	deliveryHours := 30.0
	return ZoneRouteProvider{
		CompanyID:              "company-1",
		CompanyName:            "Northline",
		CompanySlug:            "northline",
		RouteID:                "route-1",
		FromZoneName:           "Aba South",
		FromState:              "Abia",
		FromLGA:                "Aba South",
		ToZoneName:             "Umuahia North",
		ToState:                "Abia",
		ToLGA:                  "Umuahia North",
		Pricing:                ZoneRoutePricing{BasePriceMinor: 500_000, IncludedWeightKg: 5, AdditionalWeightFeeMinor: 10_000},
		PickupAvailable:        true,
		DropoffAvailable:       true,
		PickupEligible:         true,
		DropoffEligible:        true,
		EstimatedPickupHours:   &pickupHours,
		EstimatedDeliveryHours: &deliveryHours,
		ServiceOptions: []MarketplaceServiceOption{
			{ID: "standard", Speed: "standard", Label: "Standard", PriceMinor: 500_000, Available: true},
			{ID: "same-day", Speed: "same_day", Label: "Same-day", PriceMinor: 700_000, Available: true},
			{ID: "instant", Speed: "instant", Label: "Instant", PriceMinor: 900_000, Available: true},
		},
	}
}

func TestBuildZoneRouteOptionsReturnsBothHandoversAndServiceLevels(t *testing.T) {
	provider := optionTestProvider()
	now := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	expires := now.Add(15 * time.Minute)
	req := MarketplaceRouteRequest{
		Package: MarketplacePackage{WeightKg: 2, Category: "other"},
	}
	facilities := []DropoffFacility{
		{ID: "facility-1", Name: "Ariaria Hub", Address: "12 Market Road", Hours: "Mon–Sat 8am–6pm"},
	}

	options, err := BuildZoneRouteOptions(provider, req, facilities, "", "", now, expires)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(options) != 6 {
		t.Fatalf("expected 6 options (2 handovers x 3 service levels), got %d", len(options))
	}

	var pickupCount, dropoffCount int
	levels := map[string]int{}
	for _, option := range options {
		levels[option.ServiceLevel]++
		if !option.Available && option.OptionReference == "" {
			t.Fatalf("every option must have an option reference")
		}
		switch option.HandoverMethod {
		case "rider_pickup":
			pickupCount++
			if len(option.Facilities) != 0 {
				t.Fatalf("pickup option must not list drop-off facilities")
			}
		case "hub_dropoff":
			dropoffCount++
			if len(option.Facilities) != 1 || option.Facilities[0].ID != "facility-1" {
				t.Fatalf("drop-off option must list the provider facilities, got %#v", option.Facilities)
			}
			if option.DropoffBranchName != "Ariaria Hub" || option.DropoffBranchAddress != "12 Market Road" {
				t.Fatalf("drop-off option must use the facility name and address")
			}
		default:
			t.Fatalf("unexpected handover method %q", option.HandoverMethod)
		}
		if option.ServiceLevel == "instant" {
			if option.Available {
				t.Fatalf("instant must be unavailable outside a same-city lane")
			}
			if option.UnavailableReason != "Same-city only" {
				t.Fatalf("got instant unavailable reason %q", option.UnavailableReason)
			}
		}
	}
	if pickupCount != 3 || dropoffCount != 3 {
		t.Fatalf("expected 3 pickup and 3 drop-off options, got %d and %d", pickupCount, dropoffCount)
	}
	if levels["standard"] != 2 || levels["same_day"] != 2 || levels["instant"] != 2 {
		t.Fatalf("unexpected service level counts: %#v", levels)
	}

	// The legacy service_mode is a pre-filter only; it must not merge handovers.
	dropoffOnly, err := BuildZoneRouteOptions(provider, req, facilities, "", "dropoff", now, expires)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(dropoffOnly) != 3 {
		t.Fatalf("expected 3 drop-off options, got %d", len(dropoffOnly))
	}
	for _, option := range dropoffOnly {
		if option.HandoverMethod != "hub_dropoff" || option.ServiceMode != "dropoff" {
			t.Fatalf("service_mode filter returned a %s option", option.HandoverMethod)
		}
	}

	pickupOnly, err := BuildZoneRouteOptions(provider, req, facilities, "pickup", "", now, expires)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(pickupOnly) != 3 {
		t.Fatalf("expected 3 pickup options, got %d", len(pickupOnly))
	}
	for _, option := range pickupOnly {
		if option.HandoverMethod != "rider_pickup" {
			t.Fatalf("handover filter returned a %s option", option.HandoverMethod)
		}
	}
}

func TestBuildZoneRouteOptionsNeedsConfiguredHandoverAndFacility(t *testing.T) {
	provider := optionTestProvider()
	provider.PickupEligible = false
	provider.PickupAvailable = false
	now := time.Now()
	req := MarketplaceRouteRequest{Package: MarketplacePackage{WeightKg: 2, Category: "other"}}

	// No drop-off facility and no eligible pickup: no provider options.
	options, err := BuildZoneRouteOptions(provider, req, nil, "", "", now, now.Add(15*time.Minute))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(options) != 0 {
		t.Fatalf("expected no options without an eligible handover or facility, got %d", len(options))
	}

	// With a facility, only the drop-off handover appears.
	options, err = BuildZoneRouteOptions(provider, req, []DropoffFacility{{ID: "hub-1", Name: "Hub", Address: "Road"}}, "", "", now, now.Add(15*time.Minute))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(options) != 3 {
		t.Fatalf("expected 3 drop-off options, got %d", len(options))
	}
	for _, option := range options {
		if option.HandoverMethod != "hub_dropoff" {
			t.Fatalf("expected only drop-off options, got %s", option.HandoverMethod)
		}
	}
}

func TestBuildZoneRouteOptionsDailyCapAndCutoff(t *testing.T) {
	provider := optionTestProvider()
	provider.CapacityPerDay = 2
	provider.BookingsToday = 2
	provider.ServiceOptions[0].CutoffTime = "09:00"
	now := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)

	options, err := BuildZoneRouteOptions(
		provider,
		MarketplaceRouteRequest{Package: MarketplacePackage{WeightKg: 2, Category: "other"}},
		[]DropoffFacility{{ID: "hub-1", Name: "Hub", Address: "Road"}},
		"rider_pickup",
		"",
		now,
		now.Add(15*time.Minute),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, option := range options {
		if option.Available {
			t.Fatalf("option %s should be unavailable after cap and cutoff", option.ServiceLevel)
		}
		if option.UnavailableReason == "" {
			t.Fatalf("unavailable option %s must carry a reason", option.ServiceLevel)
		}
	}
}

func TestBuildZoneRouteOptionsMultiLegDeliveryTypes(t *testing.T) {
	provider := optionTestProvider()
	provider.IsMultiLeg = true
	provider.CollectionPoint = &DropoffFacility{ID: "collection-1", Name: "Pickup point", Address: "5 Station Road"}
	provider.ServiceOptions = provider.ServiceOptions[:1]
	now := time.Now()

	options, err := BuildZoneRouteOptions(
		provider,
		MarketplaceRouteRequest{Package: MarketplacePackage{WeightKg: 2, Category: "other"}},
		[]DropoffFacility{{ID: "hub-1", Name: "Hub", Address: "Road"}},
		"rider_pickup",
		"",
		now,
		now.Add(15*time.Minute),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(options) != 2 {
		t.Fatalf("expected doorstep and collection point options, got %d", len(options))
	}
	types := map[string]bool{}
	for _, option := range options {
		types[option.DeliveryType] = true
	}
	if !types["doorstep"] || !types["collection_point"] {
		t.Fatalf("expected both delivery types, got %#v", types)
	}
}
