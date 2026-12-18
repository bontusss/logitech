package service

import (
	"errors"
	"math"
	"testing"
	"time"
)

func testDate(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 9, 0, 0, 0, time.UTC)
}

func basePricingRoute(version PricingVersion) PricingRoute {
	return PricingRoute{
		ID:               "route-1",
		Active:           true,
		PickupAvailable:  true,
		DropoffAvailable: true,
		SameCity:         true,
		Versions:         []PricingVersion{version},
	}
}

func basePricingVersion() PricingVersion {
	return PricingVersion{
		ID:                       "v1",
		EffectiveDate:            time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		BasePriceMinor:           500_000,
		IncludedWeightKg:         5,
		AdditionalWeightFeeMinor: 10_000,
	}
}

func basePricingRequest(route PricingRoute) PricingRequest {
	return PricingRequest{
		Routes:  []PricingRoute{route},
		RouteID: route.ID,
		Booking: PricingBooking{
			ActualWeightKg: 2,
			ServiceLevel:   "standard",
			HandoverMethod: "rider_pickup",
			Category:       "other",
			BookingDate:    testDate(2026, 2, 1),
		},
	}
}

func TestPriceBookingWithinIncludedWeightNoExtras(t *testing.T) {
	req := basePricingRequest(basePricingRoute(basePricingVersion()))
	get, err := PriceBooking(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if get.Total != 500_000 || get.Base != 500_000 || get.WeightCharge != 0 {
		t.Fatalf("expected base only 500000, got %+v", get)
	}
	if get.Rounding != 0 || get.ChargeableWeight != 2 || get.PriceVersionUsed != "v1" {
		t.Fatalf("unexpected breakdown details: %+v", get)
	}
	if get.Warnings == nil {
		t.Fatal("warnings must be an empty array, not nil")
	}
}

func TestPriceBookingWeightOverIncludedActualAndVolumetric(t *testing.T) {
	version := basePricingVersion()
	route := basePricingRoute(version)

	// Actual weight 6.2 kg rounds up to 6.5 kg, so 1.5 extra kg is charged.
	req := basePricingRequest(route)
	req.Booking.ActualWeightKg = 6.2
	actual, err := PriceBooking(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if actual.ChargeableWeight != 6.5 || actual.WeightCharge != 15_000 || actual.Total != 515_000 {
		t.Fatalf("unexpected actual-weight result: %+v", actual)
	}

	// Volumetric weight wins when it is larger than actual weight.
	volVersion := basePricingVersion()
	volVersion.VolumetricEnabled = true
	volRoute := basePricingRoute(volVersion)
	volReq := basePricingRequest(volRoute)
	volReq.Booking.ActualWeightKg = 2
	volReq.Booking.LengthCM, volReq.Booking.WidthCM, volReq.Booking.HeightCM = 40, 30, 25 // 6 kg
	vol, err := PriceBooking(volReq)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if vol.ChargeableWeight != 6 || vol.WeightCharge != 10_000 || vol.Total != 510_000 {
		t.Fatalf("unexpected volumetric result: %+v", vol)
	}
}

func TestPriceBookingSameDayFlatAndPercentSurcharge(t *testing.T) {
	flatVersion := basePricingVersion()
	flatVersion.ServiceOptions = map[string]PricingServiceOption{
		"same_day": {Available: true, SurchargeType: "flat", FlatMinor: 50_000},
	}
	flatReq := basePricingRequest(basePricingRoute(flatVersion))
	flatReq.Booking.ServiceLevel = "same_day"
	flatReq.Booking.ActualWeightKg = 8 // 3 extra kg = 30,000
	flat, err := PriceBooking(flatReq)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if flat.WeightCharge != 30_000 || flat.ServiceSurcharge != 50_000 || flat.Total != 580_000 {
		t.Fatalf("unexpected flat surcharge result: %+v", flat)
	}

	percentVersion := basePricingVersion()
	percentVersion.ServiceOptions = map[string]PricingServiceOption{
		"same_day": {Available: true, SurchargeType: "percent", Percent: 10},
	}
	percentReq := basePricingRequest(basePricingRoute(percentVersion))
	percentReq.Booking.ServiceLevel = "same_day"
	percentReq.Booking.ActualWeightKg = 8 // subtotal 530,000; 10% = 53,000
	percent, err := PriceBooking(percentReq)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if percent.ServiceSurcharge != 53_000 || percent.Total != 583_000 {
		t.Fatalf("unexpected percent surcharge result: %+v", percent)
	}
}

func TestPriceBookingHubDiscountFloorsAtZero(t *testing.T) {
	version := basePricingVersion()
	version.HubDropoffDiscountMinor = 800_000
	req := basePricingRequest(basePricingRoute(version))
	req.Booking.HandoverMethod = "hub_dropoff"
	get, err := PriceBooking(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if get.HandoverAdjustment != -500_000 || get.Total != 0 || get.Rounding != 0 {
		t.Fatalf("expected discount floored at subtotal, got %+v", get)
	}
}

func TestPriceBookingPicksMostSpecificNeighbourhoodRoute(t *testing.T) {
	lgaVersion := basePricingVersion()
	lgaVersion.ID = "lga-v1"
	lgaVersion.BasePriceMinor = 400_000
	lgaRoute := basePricingRoute(lgaVersion)
	lgaRoute.ID = "lga-route"
	lgaRoute.FromGeoZoneID = "lga"
	lgaRoute.ToGeoZoneID = "destination"

	neighbourhoodVersion := basePricingVersion()
	neighbourhoodVersion.ID = "neigh-v1"
	neighbourhoodVersion.BasePriceMinor = 600_000
	neighbourhoodRoute := basePricingRoute(neighbourhoodVersion)
	neighbourhoodRoute.ID = "neighbourhood-route"
	neighbourhoodRoute.FromGeoZoneID = "neighbourhood"
	neighbourhoodRoute.ToGeoZoneID = "destination"

	req := basePricingRequest(lgaRoute)
	req.RouteID = ""
	req.Routes = []PricingRoute{lgaRoute, neighbourhoodRoute}
	req.OriginGeoZoneID = "neighbourhood"
	req.OriginParentGeoZoneID = "lga"
	req.DestinationGeoZoneID = "destination"
	get, err := PriceBooking(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if get.Base != 600_000 || get.PriceVersionUsed != "neigh-v1" {
		t.Fatalf("expected neighbourhood route to win, got %+v", get)
	}
}

func TestPriceBookingFutureEffectiveDateKeepsOldPrice(t *testing.T) {
	oldVersion := basePricingVersion()
	oldVersion.ID = "old"
	oldVersion.EffectiveDate = time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	oldVersion.BasePriceMinor = 500_000

	newVersion := basePricingVersion()
	newVersion.ID = "new"
	newVersion.EffectiveDate = time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	newVersion.BasePriceMinor = 700_000

	route := basePricingRoute(oldVersion)
	route.Versions = []PricingVersion{oldVersion, newVersion}

	oldBooking := basePricingRequest(route)
	oldBooking.Booking.BookingDate = testDate(2026, 1, 15)
	oldResult, err := PriceBooking(oldBooking)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if oldResult.Total != 500_000 || oldResult.PriceVersionUsed != "old" {
		t.Fatalf("expected old version before effective date, got %+v", oldResult)
	}

	newBooking := basePricingRequest(route)
	newBooking.Booking.BookingDate = testDate(2026, 7, 1)
	newResult, err := PriceBooking(newBooking)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if newResult.Total != 700_000 || newResult.PriceVersionUsed != "new" {
		t.Fatalf("expected new version on/after effective date, got %+v", newResult)
	}
}

func TestPriceBookingCodAndInsuranceTogether(t *testing.T) {
	version := basePricingVersion()
	version.CodFeeType = "flat"
	version.CodFeeMinor = 20_000
	version.InsuranceRatePercent = 2.5
	version.ServiceOptions = map[string]PricingServiceOption{
		"same_day": {Available: true, SurchargeType: "percent", Percent: 10},
	}
	req := basePricingRequest(basePricingRoute(version))
	req.Booking.ServiceLevel = "same_day"
	req.Booking.CodEnabled = true
	req.Booking.CodAmountMinor = 1_000_000 // ₦10,000
	req.Booking.InsuranceEnabled = true
	req.Booking.DeclaredValueMinor = 2_000_000 // ₦20,000 at 2.5% = 50,000

	get, err := PriceBooking(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if get.ServiceSurcharge != 50_000 || get.CodFee != 20_000 || get.InsuranceFee != 50_000 {
		t.Fatalf("unexpected add-ons: %+v", get)
	}
	if get.Total != 620_000 {
		t.Fatalf("expected 620000 total, got %d", get.Total)
	}
	// Add-ons must never be part of the percent surcharge base.
	if get.ServiceSurcharge != 50_000 {
		t.Fatalf("percent surcharge incorrectly included fees: %d", get.ServiceSurcharge)
	}
}

func TestPriceBookingPercentCodUsesCodAmount(t *testing.T) {
	version := basePricingVersion()
	version.CodFeeType = "percent"
	version.CodFeePercent = 2
	req := basePricingRequest(basePricingRoute(version))
	req.Booking.CodEnabled = true
	req.Booking.CodAmountMinor = 1_250_000 // 2% = 25,000
	get, err := PriceBooking(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if get.CodFee != 25_000 || get.Total != 525_000 {
		t.Fatalf("unexpected percent COD result: %+v", get)
	}
}

func TestPriceBookingRoundingEdgeCases(t *testing.T) {
	cases := []struct {
		name         string
		base         int64
		step         int64
		wantTotal    int64
		wantRounding int64
	}{
		{name: "round down", base: 505_400, wantTotal: 505_000, wantRounding: -400},
		{name: "half rounds up", base: 505_500, wantTotal: 506_000, wantRounding: 500},
		{name: "already exact", base: 505_000, wantTotal: 505_000, wantRounding: 0},
		{name: "custom step", base: 505_400, step: 500, wantTotal: 505_500, wantRounding: 100},
		{name: "rounding disabled with step 1", base: 505_401, step: 1, wantTotal: 505_401, wantRounding: 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			version := basePricingVersion()
			version.BasePriceMinor = tc.base
			route := basePricingRoute(version)
			route.RoundingStepMinor = tc.step
			req := basePricingRequest(route)
			get, err := PriceBooking(req)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if get.Total != tc.wantTotal || get.Rounding != tc.wantRounding {
				t.Fatalf("got total %d rounding %d, want total %d rounding %d", get.Total, get.Rounding, tc.wantTotal, tc.wantRounding)
			}
		})
	}
}

func TestPriceBookingRejections(t *testing.T) {
	t.Run("overweight", func(t *testing.T) {
		route := basePricingRoute(basePricingVersion())
		route.MaxWeightKg = 10
		req := basePricingRequest(route)
		req.Booking.ActualWeightKg = 11
		if _, err := PriceBooking(req); !errors.Is(err, ErrWeightExceeded) {
			t.Fatalf("expected ErrWeightExceeded, got %v", err)
		}
	})
	t.Run("inactive route", func(t *testing.T) {
		route := basePricingRoute(basePricingVersion())
		route.Active = false
		req := basePricingRequest(route)
		if _, err := PriceBooking(req); !errors.Is(err, ErrRouteInactive) {
			t.Fatalf("expected ErrRouteInactive, got %v", err)
		}
	})
	t.Run("daily cap reached", func(t *testing.T) {
		route := basePricingRoute(basePricingVersion())
		route.MaxBookingsPerDay = 5
		route.BookingsToday = 5
		req := basePricingRequest(route)
		if _, err := PriceBooking(req); !errors.Is(err, ErrDailyCapacityReached) {
			t.Fatalf("expected ErrDailyCapacityReached, got %v", err)
		}
	})
	t.Run("restricted category", func(t *testing.T) {
		route := basePricingRoute(basePricingVersion())
		route.RestrictedCategories = []string{"jewelry"}
		req := basePricingRequest(route)
		req.Booking.Category = "jewelry"
		if _, err := PriceBooking(req); !errors.Is(err, ErrCategoryNotAllowed) {
			t.Fatalf("expected ErrCategoryNotAllowed, got %v", err)
		}
	})
	t.Run("service level not configured", func(t *testing.T) {
		route := basePricingRoute(basePricingVersion())
		req := basePricingRequest(route)
		req.Booking.ServiceLevel = "same_day"
		if _, err := PriceBooking(req); !errors.Is(err, ErrServiceUnavailable) {
			t.Fatalf("expected ErrServiceUnavailable, got %v", err)
		}
	})
	t.Run("instant not same city", func(t *testing.T) {
		version := basePricingVersion()
		version.ServiceOptions = map[string]PricingServiceOption{
			"instant": {Available: true, SurchargeType: "flat", FlatMinor: 100_000},
		}
		route := basePricingRoute(version)
		route.SameCity = false
		req := basePricingRequest(route)
		req.Booking.ServiceLevel = "instant"
		if _, err := PriceBooking(req); !errors.Is(err, ErrInstantIntracityOnly) {
			t.Fatalf("expected ErrInstantIntracityOnly, got %v", err)
		}
	})
	t.Run("after cutoff rejects", func(t *testing.T) {
		version := basePricingVersion()
		version.ServiceOptions = map[string]PricingServiceOption{
			"same_day": {Available: true, SurchargeType: "flat", FlatMinor: 0},
		}
		route := basePricingRoute(version)
		route.StandardCutoff = "10:00"
		req := basePricingRequest(route)
		req.Booking.ServiceLevel = "same_day"
		req.Booking.BookingTime = "10:01"
		if _, err := PriceBooking(req); !errors.Is(err, ErrAfterCutoff) {
			t.Fatalf("expected ErrAfterCutoff, got %v", err)
		}
	})
	t.Run("after cutoff moves to next day", func(t *testing.T) {
		version := basePricingVersion()
		version.ServiceOptions = map[string]PricingServiceOption{
			"same_day": {Available: true, SurchargeType: "flat", FlatMinor: 0},
		}
		route := basePricingRoute(version)
		route.StandardCutoff = "10:00"
		route.AfterCutoffAction = AfterCutoffNextDay
		req := basePricingRequest(route)
		req.Booking.ServiceLevel = "same_day"
		req.Booking.BookingTime = "10:01"
		get, err := PriceBooking(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(get.Warnings) == 0 {
			t.Fatal("expected a clear next-day warning")
		}
	})
}

func TestPriceBookingSizeTierOverflowRejectAndBump(t *testing.T) {
	limit := 30.0
	version := basePricingVersion()
	version.SizeTiers = []SizeTier{
		{Label: "small", ExtraChargeMinor: 0, MaxLengthCM: &limit},
		{Label: "large", ExtraChargeMinor: 40_000},
	}

	rejectRoute := basePricingRoute(version)
	rejectReq := basePricingRequest(rejectRoute)
	rejectReq.Booking.SizeTier = "small"
	rejectReq.Booking.LengthCM = 40
	if _, err := PriceBooking(rejectReq); !errors.Is(err, ErrSizeTierOverflow) {
		t.Fatalf("expected ErrSizeTierOverflow, got %v", err)
	}

	bumpRoute := basePricingRoute(version)
	bumpRoute.TierOverflow = TierOverflowBump
	bumpReq := basePricingRequest(bumpRoute)
	bumpReq.Booking.SizeTier = "small"
	bumpReq.Booking.LengthCM = 40
	get, err := PriceBooking(bumpReq)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if get.SizeCharge != 40_000 || get.Total != 540_000 || len(get.Warnings) == 0 {
		t.Fatalf("expected bump to large tier with warning, got %+v", get)
	}
}

func TestPriceBookingPercentDoesNotApplyToFeesOrDiscounts(t *testing.T) {
	version := basePricingVersion()
	version.PickupFeeMinor = 30_000
	version.InsuranceRatePercent = 5
	version.CodFeeType = "flat"
	version.CodFeeMinor = 15_000
	version.ServiceOptions = map[string]PricingServiceOption{
		"same_day": {Available: true, SurchargeType: "percent", Percent: 10},
	}
	req := basePricingRequest(basePricingRoute(version))
	req.Booking.ServiceLevel = "same_day"
	req.Booking.HandoverMethod = "rider_pickup"
	req.Booking.CodEnabled = true
	req.Booking.CodAmountMinor = 500_000
	req.Booking.InsuranceEnabled = true
	req.Booking.DeclaredValueMinor = 1_000_000 // 5% = 50,000
	get, err := PriceBooking(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Base 500,000; 10% surcharge is exactly 50,000 (not on pickup/COD/insurance).
	if get.ServiceSurcharge != 50_000 {
		t.Fatalf("surcharge applied to add-ons: %+v", get)
	}
	if get.HandoverAdjustment != 30_000 || get.CodFee != 15_000 || get.InsuranceFee != 50_000 {
		t.Fatalf("unexpected add-ons: %+v", get)
	}
	if get.Total != 645_000 {
		t.Fatalf("unexpected total: %d", get.Total)
	}
}

func TestPriceBookingFailedDeliveryFeeIsSeparateFromTotal(t *testing.T) {
	version := basePricingVersion()
	version.FailedDeliveryFeeMinor = 75_000
	get, err := PriceBooking(basePricingRequest(basePricingRoute(version)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if get.FailedDeliveryFee != 75_000 {
		t.Fatalf("expected failed delivery fee 75000, got %d", get.FailedDeliveryFee)
	}
	if get.Total != 500_000 {
		t.Fatalf("failed delivery fee leaked into total: %d", get.Total)
	}
}

func TestPriceBookingMissingOptionalFieldsNeverNaN(t *testing.T) {
	version := PricingVersion{
		ID:             "minimal",
		EffectiveDate:  time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		BasePriceMinor: 100_000,
	}
	route := PricingRoute{ID: "route", Active: true, PickupAvailable: true, Versions: []PricingVersion{version}}
	req := PricingRequest{
		Routes:  []PricingRoute{route},
		RouteID: "route",
		Booking: PricingBooking{
			ActualWeightKg: 1,
			HandoverMethod: "rider_pickup",
			BookingDate:    testDate(2026, 4, 1),
		},
	}
	get, err := PriceBooking(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.IsNaN(float64(get.Total)) || get.Total != 100_000 {
		t.Fatalf("unexpected minimal result: %+v", get)
	}
}
