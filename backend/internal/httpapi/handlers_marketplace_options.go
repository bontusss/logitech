package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	db "github.com/bol-platform/backend/internal/db/sqlc"
	"github.com/bol-platform/backend/internal/service"
)

// facilityHoursSummary turns branch operating_hours JSON into one readable line.
func facilityHoursSummary(raw []byte) string {
	if len(raw) == 0 {
		return ""
	}
	var hours map[string]struct {
		Open   string `json:"open"`
		Close  string `json:"close"`
		Closed bool   `json:"closed"`
	}
	if json.Unmarshal(raw, &hours) != nil || len(hours) == 0 {
		return ""
	}
	order := []struct{ key, label string }{
		{"mon", "Mon"}, {"tue", "Tue"}, {"wed", "Wed"}, {"thu", "Thu"},
		{"fri", "Fri"}, {"sat", "Sat"}, {"sun", "Sun"},
	}
	parts := make([]string, 0, 7)
	for _, day := range order {
		entry, ok := hours[day.key]
		if !ok {
			continue
		}
		if entry.Closed {
			parts = append(parts, day.label+" closed")
			continue
		}
		parts = append(parts, day.label+" "+entry.Open+"-"+entry.Close)
	}
	return strings.Join(parts, ", ")
}

func (a *API) providerFacilities(ctx context.Context, companyID, originZoneID uuid.UUID, row db.ListMarketplaceZoneRoutesForLaneRow) ([]service.DropoffFacility, error) {
	rows, err := a.svc.Q.ListProviderFacilitiesForZone(ctx, db.ListProviderFacilitiesForZoneParams{
		CompanyID:    companyID,
		OriginZoneID: originZoneID,
	})
	if err != nil {
		return nil, err
	}
	facilities := make([]service.DropoffFacility, 0, len(rows))
	for _, item := range rows {
		facilities = append(facilities, service.DropoffFacility{
			ID:      item.ID.String(),
			Name:    item.Name,
			Address: item.Address,
			Hours:   facilityHoursSummary(item.OperatingHours),
		})
	}
	if len(facilities) == 0 && row.DropoffBranchID != nil && strings.TrimSpace(derefString(row.DropoffBranchName)) != "" {
		// Routes configured before branches had a zone keep their linked hub
		// as the provider's facility for this lane.
		facilities = append(facilities, service.DropoffFacility{
			ID:      row.DropoffBranchID.String(),
			Name:    derefString(row.DropoffBranchName),
			Address: derefString(row.DropoffBranchAddress),
		})
	}
	return facilities, nil
}

// optionAsQuote converts one search option into the quote snapshot that is
// written when the customer selects it.
func optionAsQuote(provider service.MarketplaceProviderResult, option service.MarketplaceOption, bookingSlug string, locationSnapshot []byte) service.MarketplaceQuote {
	var pickupAvailable, dropoffAvailable bool
	for _, item := range provider.Options {
		if item.HandoverMethod == "rider_pickup" {
			pickupAvailable = true
		}
		if item.HandoverMethod == "hub_dropoff" {
			dropoffAvailable = true
		}
	}
	deliveryMethod := "door-to-door"
	if option.HandoverMethod == "hub_dropoff" {
		deliveryMethod = "terminal-to-door"
	}
	quote := service.MarketplaceQuote{
		QuoteReference:          option.OptionReference,
		ProviderID:              provider.ProviderID,
		ProviderName:            provider.ProviderName,
		ProviderLogo:            provider.ProviderLogo,
		ProviderSlug:            provider.ProviderSlug,
		ProviderRating:          provider.ProviderRating,
		ProviderResponseMinutes: provider.ProviderResponseMinutes,
		BookingSlug:             bookingSlug,
		RouteID:                 option.RouteID,
		ServiceKey:              "zone_route",
		ServiceName:             "Zone route",
		OriginState:             option.OriginState,
		OriginCity:              option.OriginCity,
		OriginZoneName:          option.OriginZoneName,
		DestinationState:        option.DestinationState,
		DestinationCity:         option.DestinationCity,
		DestinationZoneName:     option.DestinationZoneName,
		DropoffBranchName:       option.DropoffBranchName,
		DropoffBranchAddress:    option.DropoffBranchAddress,
		BasePriceMinor:          option.BasePriceMinor,
		AdditionalChargesMinor:  option.AdditionalChargesMinor,
		DiscountMinor:           option.DiscountMinor,
		TotalPriceMinor:         option.TotalPriceMinor,
		Currency:                option.Currency,
		ServiceMode:             option.ServiceMode,
		EstimatedDelivery:       option.EstimatedDelivery,
		EstimatedDurationDays:   option.EstimatedDurationDays,
		EstimatedPickup:         option.EstimatedPickup,
		EstimatedPickupHours:    option.EstimatedPickupHours,
		EstimatedDeliveryHours:  option.EstimatedDeliveryHours,
		PickupAvailable:         pickupAvailable,
		DropoffAvailable:        dropoffAvailable,
		DeliveryAvailable:       true,
		DeliveryMethod:          deliveryMethod,
		PriceConfirmationType:   option.PriceConfirmationType,
		PriceConfirmationNote:   option.PriceConfirmationNote,
		Status:                  "active",
		ExpiresAt:               option.ExpiresAt,
		Conditions:              option.Conditions,
		Breakdown:               option.Breakdown,
		IsMultiLeg:              option.IsMultiLeg,
		Legs:                    option.Legs,
		ServiceOptions:          []service.MarketplaceServiceOption{},
	}
	_ = locationSnapshot
	return quote
}

func (a *API) storeSearchOptions(ctx context.Context, searchID uuid.UUID, providers []service.MarketplaceProviderResult, req service.MarketplaceRouteRequest, locationSnapshot []byte) error {
	packageSnapshot, err := json.Marshal(map[string]any{
		"package":               req.Package,
		"origin_area":           req.OriginArea,
		"destination_area":      req.DestinationArea,
		"origin_address":        req.OriginAddress,
		"destination_address":   req.DestinationAddress,
		"origin_latitude":       req.OriginLatitude,
		"origin_longitude":      req.OriginLongitude,
		"destination_latitude":  req.DestinationLatitude,
		"destination_longitude": req.DestinationLongitude,
		"origin_state":          req.OriginState,
		"origin_city":           req.OriginCity,
		"destination_state":     req.DestinationState,
		"destination_city":      req.DestinationCity,
		"origin_zone_id":        req.OriginZoneID,
		"destination_zone_id":   req.DestinationZoneID,
	})
	if err != nil {
		return err
	}
	if len(locationSnapshot) == 0 {
		locationSnapshot = []byte(`{"mode":"manual","legacy":true}`)
	}
	for _, provider := range providers {
		for _, option := range provider.Options {
			quote := optionAsQuote(provider, option, provider.BookingSlug, locationSnapshot)
			quoteJSON, marshalErr := json.Marshal(quote)
			if marshalErr != nil {
				return marshalErr
			}
			routeID, _ := uuid.Parse(option.RouteID)
			facilityID, _ := uuid.Parse(optionFirstFacilityID(option))
			_, execErr := a.svc.DB.Exec(ctx, `
				INSERT INTO marketplace_search_options
					(option_reference, search_id, company_id, route_id, handover_method,
					 service_level, facility_id, total_price_minor, quote_snapshot,
					 package_snapshot, location_snapshot, expires_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
				option.OptionReference, searchID, mustUUID(provider.ProviderID),
				nullableUUID(routeID), option.HandoverMethod, option.ServiceLevel,
				nullableUUID(facilityID), option.TotalPriceMinor, quoteJSON,
				packageSnapshot, locationSnapshot, option.ExpiresAt)
			if execErr != nil {
				return execErr
			}
		}
	}
	return nil
}

func optionFirstFacilityID(option service.MarketplaceOption) string {
	if option.HandoverMethod != "hub_dropoff" {
		return ""
	}
	if len(option.Facilities) > 0 {
		return option.Facilities[0].ID
	}
	return ""
}

// storedOption returns the saved option snapshot for a quote reference.
func (a *API) storedOption(ctx context.Context, reference string) (service.MarketplaceQuote, error) {
	var quoteJSON []byte
	var expiresAt time.Time
	err := a.svc.DB.QueryRow(ctx, `
		SELECT quote_snapshot, expires_at FROM marketplace_search_options
		WHERE option_reference = $1`, reference).Scan(&quoteJSON, &expiresAt)
	if err != nil {
		return service.MarketplaceQuote{}, err
	}
	var quote service.MarketplaceQuote
	if err := json.Unmarshal(quoteJSON, &quote); err != nil {
		return service.MarketplaceQuote{}, err
	}
	quote.QuoteReference = reference
	quote.ExpiresAt = expiresAt
	if time.Now().After(expiresAt) {
		quote.Status = "expired"
	}
	return quote, nil
}

// materializeSelectedOption writes the full quote row when the customer
// selects an option from the temporary search options store.
func (a *API) materializeSelectedOption(ctx context.Context, reference string) (db.MarketplaceQuote, error) {
	var quoteJSON, packageJSON, locationJSON []byte
	var searchID uuid.UUID
	var expiresAt time.Time
	err := a.svc.DB.QueryRow(ctx, `
		SELECT quote_snapshot, package_snapshot, location_snapshot, search_id, expires_at
		FROM marketplace_search_options WHERE option_reference = $1`, reference).
		Scan(&quoteJSON, &packageJSON, &locationJSON, &searchID, &expiresAt)
	if err != nil {
		return db.MarketplaceQuote{}, err
	}
	if time.Now().After(expiresAt) {
		return db.MarketplaceQuote{}, pgx.ErrNoRows
	}
	var quote service.MarketplaceQuote
	if err := json.Unmarshal(quoteJSON, &quote); err != nil {
		return db.MarketplaceQuote{}, err
	}
	var packageSnapshot struct {
		Package              service.MarketplacePackage `json:"package"`
		OriginArea           string                     `json:"origin_area"`
		DestinationArea      string                     `json:"destination_area"`
		OriginAddress        string                     `json:"origin_address"`
		DestinationAddress   string                     `json:"destination_address"`
		OriginLatitude       *float64                   `json:"origin_latitude"`
		OriginLongitude      *float64                   `json:"origin_longitude"`
		DestinationLatitude  *float64                   `json:"destination_latitude"`
		DestinationLongitude *float64                   `json:"destination_longitude"`
		OriginState          string                     `json:"origin_state"`
		OriginCity           string                     `json:"origin_city"`
		DestinationState     string                     `json:"destination_state"`
		DestinationCity      string                     `json:"destination_city"`
		OriginZoneID         string                     `json:"origin_zone_id"`
		DestinationZoneID    string                     `json:"destination_zone_id"`
	}
	if err := json.Unmarshal(packageJSON, &packageSnapshot); err != nil {
		return db.MarketplaceQuote{}, err
	}
	req := service.MarketplaceRouteRequest{
		ServiceMode:          quote.ServiceMode,
		OriginZoneID:         packageSnapshot.OriginZoneID,
		DestinationZoneID:    packageSnapshot.DestinationZoneID,
		OriginState:          packageSnapshot.OriginState,
		OriginCity:           packageSnapshot.OriginCity,
		OriginArea:           packageSnapshot.OriginArea,
		DestinationState:     packageSnapshot.DestinationState,
		DestinationCity:      packageSnapshot.DestinationCity,
		DestinationArea:      packageSnapshot.DestinationArea,
		OriginAddress:        packageSnapshot.OriginAddress,
		DestinationAddress:   packageSnapshot.DestinationAddress,
		OriginLatitude:       packageSnapshot.OriginLatitude,
		OriginLongitude:      packageSnapshot.OriginLongitude,
		DestinationLatitude:  packageSnapshot.DestinationLatitude,
		DestinationLongitude: packageSnapshot.DestinationLongitude,
		Package:              packageSnapshot.Package,
	}
	quote.QuoteReference = reference
	saved, persistErr := a.persistMarketplaceQuote(ctx, searchID, quote, req, locationJSON)
	if persistErr != nil {
		return db.MarketplaceQuote{}, persistErr
	}
	row, err := a.svc.Q.GetMarketplaceQuoteByReference(ctx, saved.QuoteReference)
	if err != nil {
		return db.MarketplaceQuote{}, err
	}
	_, _ = a.svc.DB.Exec(ctx, `DELETE FROM marketplace_search_options WHERE option_reference = $1`, reference)
	return row, nil
}

func optionFailureCode(err error) string {
	if errors.Is(err, service.ErrRouteUnavailable) {
		return "route_unavailable"
	}
	return quoteFailureCode(err)
}
