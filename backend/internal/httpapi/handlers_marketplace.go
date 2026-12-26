package httpapi

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/bol-platform/backend/internal/db/sqlc"
	"github.com/bol-platform/backend/internal/geocoder"
	"github.com/bol-platform/backend/internal/service"
)

const (
	marketplaceGuestCookie = "bol_marketplace_guest"
	marketplaceTimeout     = 4 * time.Second
)

type marketplaceSearchInput struct {
	ServiceMode              string   `json:"service_mode" binding:"omitempty,oneof=pickup dropoff"`
	OriginLocationToken      string   `json:"origin_location_token"`
	DestinationLocationToken string   `json:"destination_location_token"`
	RequestID                string   `json:"request_id"`
	OriginZoneID             string   `json:"origin_zone_id" binding:"omitempty,uuid"`
	DestinationZoneID        string   `json:"destination_zone_id" binding:"omitempty,uuid"`
	OriginArea               string   `json:"origin_area" binding:"omitempty,max=120"`
	DestinationArea          string   `json:"destination_area" binding:"omitempty,max=120"`
	OriginAddress            string   `json:"origin_address" binding:"omitempty,max=500"`
	DestinationAddress       string   `json:"destination_address" binding:"omitempty,max=500"`
	OriginLatitude           *float64 `json:"origin_latitude"`
	OriginLongitude          *float64 `json:"origin_longitude"`
	DestinationLatitude      *float64 `json:"destination_latitude"`
	DestinationLongitude     *float64 `json:"destination_longitude"`
	PickupAddress            string   `json:"pickup_address" binding:"omitempty,max=500"`
	DropoffAddress           string   `json:"dropoff_address" binding:"omitempty,max=500"`
	WeightKg                 float64  `json:"weight_kg" binding:"required,gt=0,lte=500"`
	LengthCM                 *float64 `json:"length_cm"`
	WidthCM                  *float64 `json:"width_cm"`
	HeightCM                 *float64 `json:"height_cm"`
	Category                 string   `json:"category" binding:"omitempty,max=50"`
	PickupRequired           bool     `json:"pickup_required"`
	DeliveryRequired         bool     `json:"delivery_required"`
	Sort                     string   `json:"sort" binding:"omitempty,oneof=cheapest fastest recommended rating pickup delivery"`
}

func (req marketplaceSearchInput) toRouteRequest() (service.MarketplaceRouteRequest, error) {
	length, width, height := 0.0, 0.0, 0.0
	provided := 0
	for _, value := range []*float64{req.LengthCM, req.WidthCM, req.HeightCM} {
		if value != nil {
			provided++
			if *value <= 0 || *value > 300 {
				return service.MarketplaceRouteRequest{}, errors.New("Package dimensions must be between 0 and 300 cm.")
			}
		}
	}
	if provided != 0 && provided != 3 {
		return service.MarketplaceRouteRequest{}, errors.New("Enter length, width and height together.")
	}
	if req.LengthCM != nil {
		length, width, height = *req.LengthCM, *req.WidthCM, *req.HeightCM
	}

	serviceMode := strings.TrimSpace(req.ServiceMode)
	if serviceMode == "" {
		serviceMode = "pickup"
	}
	// Zone routes are matched on zones, not coordinates, so an exact map pin is
	// optional here. Pins are only carried along as search metadata and can be
	// collected later during booking.
	if strings.TrimSpace(req.OriginZoneID) == "" {
		if serviceMode == "dropoff" {
			return service.MarketplaceRouteRequest{}, errors.New("Choose the zone where you will drop off the parcel.")
		}
		return service.MarketplaceRouteRequest{}, errors.New("Choose a pickup zone.")
	}

	category := strings.TrimSpace(req.Category)
	if category == "" {
		category = "other"
	}
	return service.MarketplaceRouteRequest{
		ServiceMode:          serviceMode,
		OriginZoneID:         strings.TrimSpace(req.OriginZoneID),
		DestinationZoneID:    strings.TrimSpace(req.DestinationZoneID),
		OriginArea:           strings.TrimSpace(req.OriginArea),
		DestinationArea:      strings.TrimSpace(req.DestinationArea),
		OriginAddress:        strings.TrimSpace(req.OriginAddress),
		DestinationAddress:   strings.TrimSpace(req.DestinationAddress),
		OriginLatitude:       req.OriginLatitude,
		OriginLongitude:      req.OriginLongitude,
		DestinationLatitude:  req.DestinationLatitude,
		DestinationLongitude: req.DestinationLongitude,
		PickupAddress:        strings.TrimSpace(req.PickupAddress),
		DropoffAddress:       strings.TrimSpace(req.DropoffAddress),
		PickupRequired:       req.PickupRequired,
		DeliveryRequired:     req.DeliveryRequired,
		Package: service.MarketplacePackage{
			WeightKg: req.WeightKg, LengthCM: length, WidthCM: width, HeightCM: height, Category: category,
		},
	}, nil
}

type marketplaceProviderFailure struct {
	Provider string `json:"provider"`
	Code     string `json:"code"`
}

type marketplaceSearchResult struct {
	providers  []service.MarketplaceProviderResult
	searchID   uuid.UUID
	considered int
	failures   []marketplaceProviderFailure
}

type marketplaceSearchOptions struct {
	RequestID            *uuid.UUID
	SearchPath           string
	OriginGeoZoneID      *uuid.UUID
	DestinationGeoZoneID *uuid.UUID
	LocationProvider     string
	FallbackUsed         bool
	LocationSnapshot     []byte
	SkipOptionStorage    bool
}

func (a *API) marketplaceLocations(c *gin.Context) {
	rows, err := a.svc.Q.ListMarketplaceLocations(c.Request.Context())
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	locations := make([]gin.H, 0, len(rows))
	for _, row := range rows {
		locations = append(locations, gin.H{"state": row.State, "city": row.City})
	}
	c.JSON(http.StatusOK, gin.H{"locations": locations})
}

func (a *API) marketplaceProviders(c *gin.Context) {
	state := strings.TrimSpace(c.Query("state"))
	city := strings.TrimSpace(c.Query("city"))
	params := db.ListMarketplaceProvidersParams{}
	if state != "" {
		params.State = &state
	}
	if city != "" {
		params.City = &city
	}
	rows, err := a.svc.Q.ListMarketplaceProviders(c.Request.Context(), params)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	providers := make([]gin.H, 0, len(rows))
	for _, row := range rows {
		providers = append(providers, gin.H{
			"id":               row.ID,
			"name":             row.Name,
			"slug":             row.Slug,
			"logo_url":         row.LogoUrl,
			"cover_image_url":  row.CoverImageUrl,
			"description":      row.PublicDescription,
			"route_count":      row.RouteCount,
			"from_price_minor": row.FromPriceMinor,
			"verified":         true,
		})
	}
	c.JSON(http.StatusOK, gin.H{"providers": providers})
}

func (a *API) marketplaceProvider(c *gin.Context) {
	slug := strings.TrimSpace(c.Param("slug"))
	provider, err := a.svc.Q.GetMarketplaceProviderBySlug(c.Request.Context(), slug)
	if err != nil {
		if err == pgx.ErrNoRows {
			fail(c, http.StatusNotFound, "provider_not_found", "That logistics provider was not found.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	routes, err := a.svc.Q.ListMarketplaceProviderRoutes(c.Request.Context(), provider.ID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}

	services, coverage, lanes := summarizeProviderRoutes(routes)
	reviewRows, reviewErr := a.svc.Q.ListCompanyReviews(c.Request.Context(), provider.ID)
	if reviewErr != nil && reviewErr != pgx.ErrNoRows {
		a.handleServiceError(c, reviewErr)
		return
	}
	summary, summaryErr := a.svc.Q.GetCompanyReviewSummary(c.Request.Context(), provider.ID)
	if summaryErr != nil {
		a.handleServiceError(c, summaryErr)
		return
	}
	reviews := make([]gin.H, 0, len(reviewRows))
	for _, row := range reviewRows {
		reviews = append(reviews, gin.H{
			"id":            row.ID,
			"reviewer_name": row.ReviewerName,
			"rating":        row.Rating,
			"comment":       row.Comment,
			"created_at":    row.CreatedAt,
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"provider": gin.H{
			"id":              provider.ID,
			"name":            provider.Name,
			"slug":            provider.Slug,
			"logo_url":        provider.LogoUrl,
			"cover_image_url": provider.CoverImageUrl,
			"primary_color":   provider.PrimaryColor,
			"secondary_color": provider.SecondaryColor,
			"description":     provider.PublicDescription,
			"state":           provider.State,
			"city":            provider.City,
			"country":         provider.Country,
			"email":           provider.BusinessEmail,
			"phone":           provider.Phone,
			"subdomain":       provider.Subdomain,
			"verified":        true,
			"verified_at":     provider.VerifiedAt,
			"published_at":    provider.PublishedAt,
			"currency":        provider.Currency,
		},
		"services": services,
		"coverage": coverage,
		"lanes":    lanes,
		"reviews":  reviews,
		"review_summary": gin.H{
			"review_count":   summary.ReviewCount,
			"average_rating": summary.AverageRating,
		},
	})
}

func (a *API) marketplaceProviderServices(c *gin.Context) {
	slug := strings.TrimSpace(c.Param("slug"))
	provider, err := a.svc.Q.GetMarketplaceProviderBySlug(c.Request.Context(), slug)
	if err != nil {
		if err == pgx.ErrNoRows {
			fail(c, http.StatusNotFound, "provider_not_found", "That logistics provider was not found.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	routes, err := a.svc.Q.ListMarketplaceProviderRoutes(c.Request.Context(), provider.ID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	services, coverage, lanes := summarizeProviderRoutes(routes)
	c.JSON(http.StatusOK, gin.H{"services": services, "coverage": coverage, "lanes": lanes})
}

func summarizeProviderRoutes(rows []db.ListMarketplaceProviderRoutesRow) (services []gin.H, coverage []gin.H, lanes []gin.H) {
	type summary struct {
		key       string
		name      string
		routes    int
		minCharge int64
		transit   string
		estimated bool
	}
	defs := []struct{ key, name string }{
		{"standard", "Standard"},
		{"express", "Express"},
		{"same_day", "Same-day"},
	}
	byKey := map[string]*summary{}
	for _, def := range defs {
		byKey[def.key] = &summary{key: def.key, name: def.name}
	}
	seenLocations := map[string]bool{}

	for _, row := range rows {
		speeds := []struct {
			key  string
			rate pgtype.Int8
		}{
			{"standard", row.StandardPricePerKmMinor},
			{"express", row.ExpressPricePerKmMinor},
			{"same_day", row.SameDayPricePerKmMinor},
		}
		available := make([]gin.H, 0, 3)
		for _, speed := range speeds {
			if !speed.rate.Valid || speed.rate.Int64 <= 0 {
				continue
			}
			item := byKey[speed.key]
			item.routes++
			if item.minCharge == 0 || row.MinimumChargeMinor < item.minCharge {
				item.minCharge = row.MinimumChargeMinor
			}
			if item.transit == "" && row.EstimatedTransitTime != nil {
				item.transit = strings.TrimSpace(*row.EstimatedTransitTime)
			}
			item.estimated = item.estimated || row.PriceIsEstimate
			available = append(available, gin.H{"key": speed.key, "price_per_km_minor": speed.rate.Int64})
		}
		if len(available) > 0 {
			lanes = append(lanes, gin.H{
				"id":                   row.ID,
				"origin_state":         row.OriginState,
				"origin_city":          row.OriginCity,
				"destination_state":    row.DestinationState,
				"destination_city":     row.DestinationCity,
				"distance_km":          numericToFloat64(row.DistanceKm),
				"minimum_charge_minor": row.MinimumChargeMinor,
				"transit":              row.EstimatedTransitTime,
				"departure_schedule":   row.DepartureSchedule,
				"pickup_available":     row.PickupAvailable,
				"delivery_available":   row.DeliveryAvailable,
				"price_is_estimate":    row.PriceIsEstimate,
				"speeds":               available,
			})
		}
		for _, loc := range [][2]string{{row.OriginState, row.OriginCity}, {row.DestinationState, row.DestinationCity}} {
			key := strings.ToLower(loc[0]) + "|" + strings.ToLower(loc[1])
			if !seenLocations[key] {
				seenLocations[key] = true
				coverage = append(coverage, gin.H{"state": loc[0], "city": loc[1]})
			}
		}
	}

	for _, def := range defs {
		item := byKey[def.key]
		if item.routes == 0 {
			continue
		}
		services = append(services, gin.H{
			"key":                       item.key,
			"name":                      item.name,
			"route_count":               item.routes,
			"from_minimum_charge_minor": item.minCharge,
			"estimated_delivery":        item.transit,
			"price_is_estimate":         item.estimated,
		})
	}
	return services, coverage, lanes
}

// marketplaceCoverage previews which providers and route options serve a lane.
// It deliberately returns no prices: prices depend on package details and are
// only quoted once the shipper has supplied them.
func (a *API) marketplaceCoverage(c *gin.Context) {
	weightKg, weightErr := strconv.ParseFloat(strings.TrimSpace(c.Query("weight_kg")), 64)
	if weightErr != nil || weightKg <= 0 || weightKg > 500 {
		weightKg = 1
	}
	originID, err := uuid.Parse(c.Query("origin_zone_id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_zone", "Choose a pickup or drop-off zone.")
		return
	}
	destinationID, err := uuid.Parse(c.Query("destination_zone_id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_zone", "Choose a destination zone.")
		return
	}
	origin, err := a.svc.Q.GetGeoZone(c.Request.Context(), originID)
	if err != nil {
		fail(c, http.StatusUnprocessableEntity, "invalid_zone", "That origin zone is not available.")
		return
	}
	destination, err := a.svc.Q.GetGeoZone(c.Request.Context(), destinationID)
	if err != nil {
		fail(c, http.StatusUnprocessableEntity, "invalid_zone", "That destination zone is not available.")
		return
	}
	serviceMode := strings.TrimSpace(c.Query("service_mode"))
	if serviceMode != "pickup" && serviceMode != "dropoff" {
		serviceMode = ""
	}
	req := service.MarketplaceRouteRequest{
		ServiceMode: serviceMode, OriginZoneID: originID.String(), DestinationZoneID: destinationID.String(),
		OriginState: origin.State, OriginCity: origin.Lga,
		DestinationState: destination.State, DestinationCity: destination.Lga,
		Package: service.MarketplacePackage{WeightKg: weightKg, Category: "other"},
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), marketplaceTimeout)
	defer cancel()
	result, searchErr := a.runMarketplaceSearch(ctx, req, nil, marketplaceSearchOptions{SearchPath: "manual", SkipOptionStorage: true}, serviceMode)
	if searchErr != nil {
		a.handleServiceError(c, searchErr)
		return
	}
	providers := make([]gin.H, 0, len(result.providers))
	for _, provider := range result.providers {
		pickup, dropoff := false, false
		seenBranch := map[string]bool{}
		branches := make([]string, 0)
		for _, option := range provider.Options {
			if option.HandoverMethod == "rider_pickup" {
				pickup = true
			}
			if option.HandoverMethod == "hub_dropoff" {
				dropoff = true
				for _, facility := range option.Facilities {
					if facility.Name != "" && !seenBranch[facility.Name] {
						seenBranch[facility.Name] = true
						branches = append(branches, facility.Name)
					}
				}
			}
		}
		slices.Sort(branches)
		providers = append(providers, gin.H{
			"id": provider.ProviderID, "name": provider.ProviderName, "slug": provider.ProviderSlug,
			"logo_url": provider.ProviderLogo, "booking_slug": provider.BookingSlug,
			"provider_rating": provider.ProviderRating, "route_count": len(provider.Options),
			"pickup_available": pickup, "dropoff_available": dropoff, "dropoff_branches": branches,
			"options": provider.Options,
		})
	}
	suggestions := []marketplaceZoneSuggestion{}
	if len(providers) == 0 {
		if serviceMode == "" {
			serviceMode = "pickup"
		}
		rows, suggestErr := a.svc.Q.ListMarketplaceZoneCoverageSuggestions(c.Request.Context(), db.ListMarketplaceZoneCoverageSuggestionsParams{
			ServiceMode: serviceMode, OriginZoneID: originID, DestinationZoneID: destinationID,
		})
		if suggestErr != nil {
			a.handleServiceError(c, suggestErr)
			return
		}
		suggestions = summarizeZoneSuggestions(rows, weightKg)
	}
	c.JSON(http.StatusOK, gin.H{
		"route": gin.H{
			"origin_state": origin.State, "origin_city": origin.Lga,
			"destination_state": destination.State, "destination_city": destination.Lga,
		},
		"providers": providers, "suggested_providers": suggestions,
		"meta": gin.H{"provider_count": len(providers), "route_count": len(result.providers), "suggestion_count": len(suggestions)},
	})
}

// marketplaceCoverageWithAddresses previews providers from two address tokens.
func (a *API) marketplaceCoverageWithAddresses(c *gin.Context) {
	var req struct {
		OriginLocationToken      string  `json:"origin_location_token"`
		DestinationLocationToken string  `json:"destination_location_token"`
		WeightKg                 float64 `json:"weight_kg"`
	}
	if err := decodeStrictJSON(c, &req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_input", "Send a pickup address and a delivery address.")
		return
	}
	if strings.TrimSpace(req.OriginLocationToken) == "" || strings.TrimSpace(req.DestinationLocationToken) == "" {
		a.failAddressSearch(c, geocoder.ErrLocationNotReady)
		return
	}
	if req.WeightKg <= 0 || req.WeightKg > 500 {
		req.WeightKg = 1
	}
	originLocation, err := a.addressSearch.ResolveSearchToken(c.Request.Context(), req.OriginLocationToken, "origin", "")
	if err != nil {
		a.failAddressSearch(c, err)
		return
	}
	destinationLocation, err := a.addressSearch.ResolveSearchToken(c.Request.Context(), req.DestinationLocationToken, "destination", "")
	if err != nil {
		a.failAddressSearch(c, err)
		return
	}
	unsupported := originLocation.Result.Status == "unsupported" || destinationLocation.Result.Status == "unsupported" ||
		!geocoder.SearchEligible(originLocation.Result) || !geocoder.SearchEligible(destinationLocation.Result)
	if unsupported {
		c.JSON(http.StatusOK, gin.H{
			"providers": []service.MarketplaceProviderResult{}, "meta": gin.H{"provider_count": 0},
		})
		return
	}
	originZone := originLocation.Result.PrimaryZoneID()
	destZone := destinationLocation.Result.PrimaryZoneID()
	if originZone == nil || destZone == nil {
		a.failAddressSearch(c, geocoder.ErrLocationNotReady)
		return
	}
	routeRequest := service.MarketplaceRouteRequest{
		OriginZoneID: originZone.String(), DestinationZoneID: destZone.String(),
		OriginState: originLocation.Labels.StateName, OriginCity: originLocation.Labels.LgaName,
		DestinationState: destinationLocation.Labels.StateName, DestinationCity: destinationLocation.Labels.LgaName,
		Package: service.MarketplacePackage{WeightKg: req.WeightKg, Category: "other"},
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), marketplaceTimeout)
	defer cancel()
	result, searchErr := a.runMarketplaceSearch(ctx, routeRequest, nil, marketplaceSearchOptions{
		SearchPath: "address", OriginGeoZoneID: originZone, DestinationGeoZoneID: destZone,
		LocationProvider: originLocation.Provider, SkipOptionStorage: true,
	}, "")
	if searchErr != nil {
		a.handleServiceError(c, searchErr)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"providers": result.providers,
		"meta":      gin.H{"provider_count": len(result.providers)},
	})
}

type marketplaceZoneSuggestion struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	Slug             string   `json:"slug"`
	LogoURL          string   `json:"logo_url"`
	BookingSlug      string   `json:"booking_slug"`
	ProviderRating   float64  `json:"provider_rating"`
	PickupAvailable  bool     `json:"pickup_available"`
	DropoffAvailable bool     `json:"dropoff_available"`
	OriginZones      []string `json:"origin_zones"`
	DestinationZones []string `json:"destination_zones"`
	// Indicative range from the provider's own route prices for the part of the
	// lane they cover. Not a quote: the missing leg is priced at booking.
	PriceMinMinor int64  `json:"price_min_minor"`
	PriceMaxMinor int64  `json:"price_max_minor"`
	PriceCurrency string `json:"price_currency"`
}

func zoneCoverageLabel(name, lga, state string) string {
	place := name
	if name != lga {
		place = name + ", " + lga
	}
	return place + ", " + state
}

func summarizeZoneSuggestions(rows []db.ListMarketplaceZoneCoverageSuggestionsRow, weightKg float64) []marketplaceZoneSuggestion {
	byCompany := make(map[string]*marketplaceZoneSuggestion)
	originZones := make(map[string]map[string]bool)
	destinationZones := make(map[string]map[string]bool)
	originMarketMin, destinationMarketMin := int64(0), int64(0)
	for _, row := range rows {
		price := suggestionRoutePrice(row, weightKg)
		if price > 0 {
			if row.Side == "destination" {
				destinationMarketMin = cheaperPrice(destinationMarketMin, price)
			} else {
				originMarketMin = cheaperPrice(originMarketMin, price)
			}
		}
		id := row.CompanyID.String()
		item, ok := byCompany[id]
		if !ok {
			item = &marketplaceZoneSuggestion{
				ID:               id,
				Name:             row.CompanyName,
				Slug:             row.CompanySlug,
				LogoURL:          row.LogoUrl,
				BookingSlug:      row.BookingSlug,
				ProviderRating:   row.ProviderRating,
				OriginZones:      []string{},
				DestinationZones: []string{},
				PriceCurrency:    "NGN",
			}
			byCompany[id] = item
			originZones[id] = make(map[string]bool)
			destinationZones[id] = make(map[string]bool)
		}
		item.PickupAvailable = item.PickupAvailable || row.PickupAvailable
		item.DropoffAvailable = item.DropoffAvailable || row.DropoffAvailable
		if price > 0 && (item.PriceMinMinor == 0 || price < item.PriceMinMinor) {
			item.PriceMinMinor = price
		}
		label := zoneCoverageLabel(row.ZoneName, row.ZoneLga, row.ZoneState)
		if row.Side == "destination" {
			destinationZones[id][label] = true
		} else {
			originZones[id][label] = true
		}
	}

	suggestions := make([]marketplaceZoneSuggestion, 0, len(byCompany))
	for id, item := range byCompany {
		for label := range originZones[id] {
			item.OriginZones = append(item.OriginZones, label)
		}
		for label := range destinationZones[id] {
			item.DestinationZones = append(item.DestinationZones, label)
		}
		slices.SortFunc(item.OriginZones, func(a, b string) int { return strings.Compare(a, b) })
		slices.SortFunc(item.DestinationZones, func(a, b string) int { return strings.Compare(a, b) })
		item.PriceMaxMinor = indicativeLaneCeiling(*item, originMarketMin, destinationMarketMin)
		suggestions = append(suggestions, *item)
	}
	slices.SortFunc(suggestions, func(a, b marketplaceZoneSuggestion) int {
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return suggestions
}

// indicativeLaneCeiling estimates the top of a suggestion's price range: the
// provider's own route price for the part of the lane they cover, plus an
// estimate for the leg they do not cover. That missing leg is priced with the
// cheapest listed route that reaches the uncovered end of the search, so the
// range reflects real marketplace prices. When nobody lists a route to that
// end, the missing leg is assumed to cost the same as the covered leg.
func indicativeLaneCeiling(item marketplaceZoneSuggestion, originMarketMin, destinationMarketMin int64) int64 {
	covered := item.PriceMinMinor
	if covered <= 0 {
		return 0
	}
	coversOrigin := len(item.OriginZones) > 0
	coversDestination := len(item.DestinationZones) > 0
	missing := int64(0)
	switch {
	case coversOrigin && !coversDestination:
		missing = destinationMarketMin
	case coversDestination && !coversOrigin:
		missing = originMarketMin
	}
	if missing <= 0 {
		missing = covered
	}
	// Round the ceiling up to a whole ₦500 so an estimate never looks exact.
	return roundUpTo(covered+missing, 50_000)
}

// suggestionRoutePrice applies the same weight rule as a real quote, so an
// indicative price for 20 kg is not the base price for 2 kg.
func suggestionRoutePrice(row db.ListMarketplaceZoneCoverageSuggestionsRow, weightKg float64) int64 {
	if weightKg <= 0 {
		return row.PriceMinor
	}
	price, err := service.CalculateZoneRoutePrice(service.ZoneRoutePricing{
		BasePriceMinor:           row.PriceMinor,
		IncludedWeightKg:         numericToFloat64(row.IncludedWeightKg),
		AdditionalWeightFeeMinor: row.AdditionalWeightFeeMinor,
	}, weightKg)
	if err != nil {
		return row.PriceMinor
	}
	return price.TotalMinor
}

func roundUpTo(value, step int64) int64 {
	if step <= 0 {
		return value
	}
	return ((value + step - 1) / step) * step
}

func cheaperPrice(current, candidate int64) int64 {
	if current == 0 || candidate < current {
		return candidate
	}
	return current
}

func packageFromSearchInput(input marketplaceSearchInput) (service.MarketplacePackage, error) {
	if input.WeightKg <= 0 || input.WeightKg > 500 {
		return service.MarketplacePackage{}, errors.New("Enter a package weight between 0.1 kg and 500 kg.")
	}
	length, width, height := 0.0, 0.0, 0.0
	provided := 0
	for _, value := range []*float64{input.LengthCM, input.WidthCM, input.HeightCM} {
		if value != nil {
			provided++
			if *value <= 0 || *value > 300 {
				return service.MarketplacePackage{}, errors.New("Package dimensions must be between 0 and 300 cm.")
			}
		}
	}
	if provided != 0 && provided != 3 {
		return service.MarketplacePackage{}, errors.New("Enter length, width and height together.")
	}
	if provided == 3 {
		length, width, height = *input.LengthCM, *input.WidthCM, *input.HeightCM
	}
	category := strings.TrimSpace(input.Category)
	if category == "" {
		category = "other"
	}
	return service.MarketplacePackage{WeightKg: input.WeightKg, LengthCM: length, WidthCM: width, HeightCM: height, Category: category}, nil
}

func (a *API) marketplaceSearch(c *gin.Context) {
	var input marketplaceSearchInput
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, http.StatusBadRequest, "invalid_search", "Add a pickup address, destination address and package weight to search.")
		return
	}
	a.handleMarketplaceSearch(c, input, false)
}

func (a *API) handleMarketplaceSearch(c *gin.Context, input marketplaceSearchInput, strict bool) {
	pkg, pkgErr := packageFromSearchInput(input)
	if pkgErr != nil {
		fail(c, http.StatusUnprocessableEntity, "invalid_search", pkgErr.Error())
		return
	}
	modeFilter := strings.ToLower(strings.TrimSpace(input.ServiceMode))
	if modeFilter != "" && modeFilter != "pickup" && modeFilter != "dropoff" {
		fail(c, http.StatusUnprocessableEntity, "invalid_search", "Choose pickup or drop-off.")
		return
	}
	order := strings.TrimSpace(input.Sort)
	if order == "" {
		order = "cheapest"
	}
	switch order {
	case "cheapest", "fastest", "recommended", "rating", "pickup", "delivery":
	default:
		fail(c, http.StatusBadRequest, "invalid_search", "Choose a valid sort order.")
		return
	}
	requestID := strings.TrimSpace(input.RequestID)
	if requestID == "" {
		requestID = uuid.NewString()
	}

	hasTokens := strings.TrimSpace(input.OriginLocationToken) != "" || strings.TrimSpace(input.DestinationLocationToken) != ""
	var (
		req          service.MarketplaceRouteRequest
		locationMeta gin.H
		searchPath   = "manual"
		originZone   *uuid.UUID
		destZone     *uuid.UUID
		providerName string
		snapshot     []byte
	)
	if hasTokens {
		if strings.TrimSpace(input.OriginLocationToken) == "" || strings.TrimSpace(input.DestinationLocationToken) == "" {
			a.failAddressSearch(c, geocoder.ErrLocationNotReady)
			return
		}
		originLocation, err := a.addressSearch.ResolveSearchToken(c.Request.Context(), input.OriginLocationToken, "origin", "")
		if err != nil {
			a.failAddressSearch(c, err)
			return
		}
		destinationLocation, err := a.addressSearch.ResolveSearchToken(c.Request.Context(), input.DestinationLocationToken, "destination", "")
		if err != nil {
			a.failAddressSearch(c, err)
			return
		}
		locationMeta = gin.H{
			"origin":      addressSearchLocationMeta(originLocation),
			"destination": addressSearchLocationMeta(destinationLocation),
		}
		searchPath = "address"
		originZone = originLocation.Result.PrimaryZoneID()
		destZone = destinationLocation.Result.PrimaryZoneID()
		providerName = originLocation.Provider
		if destinationLocation.Provider != providerName {
			providerName = "mixed"
		}
		unsupported := originLocation.Result.Status == "unsupported" || destinationLocation.Result.Status == "unsupported"
		if unsupported {
			a.logUnsupportedSearch(c, requestID, modeFilter, originLocation, destinationLocation, providerName)
			baseMeta := gin.H{
				"request_id": requestID, "search_path": "address", "location": locationMeta,
				"providers_considered": 0, "providers_quoted": 0, "result_count": 0,
				"failures": []marketplaceProviderFailure{}, "partial": false, "sort": order,
				"expires_at": time.Now().Add(service.MarketplaceQuoteExpiry), "unsupported": true,
			}
			c.JSON(http.StatusOK, gin.H{"search_id": "", "providers": []service.MarketplaceProviderResult{}, "quotes": []service.MarketplaceQuote{}, "meta": baseMeta})
			return
		}
		if !geocoder.SearchEligible(originLocation.Result) || !geocoder.SearchEligible(destinationLocation.Result) {
			a.failAddressSearch(c, geocoder.ErrLocationNotReady)
			return
		}
		if originZone == nil || destZone == nil {
			a.failAddressSearch(c, geocoder.ErrLocationNotReady)
			return
		}
		originLat, originLng := originLocation.Display.Latitude, originLocation.Display.Longitude
		dstLat, dstLng := destinationLocation.Display.Latitude, destinationLocation.Display.Longitude
		req = service.MarketplaceRouteRequest{
			ServiceMode:  modeFilter,
			OriginZoneID: originZone.String(), DestinationZoneID: destZone.String(),
			OriginArea: originLocation.Labels.NeighbourhoodName, DestinationArea: destinationLocation.Labels.NeighbourhoodName,
			OriginAddress: originLocation.Display.FormattedAddress, DestinationAddress: destinationLocation.Display.FormattedAddress,
			OriginLatitude: &originLat, OriginLongitude: &originLng,
			DestinationLatitude: &dstLat, DestinationLongitude: &dstLng,
			OriginCity: originLocation.Labels.LgaName, OriginState: originLocation.Labels.StateName,
			DestinationCity: destinationLocation.Labels.LgaName, DestinationState: destinationLocation.Labels.StateName,
			PickupRequired: input.PickupRequired, DeliveryRequired: input.DeliveryRequired,
			Package: pkg,
		}
		if req.OriginCity == "" {
			req.OriginCity = originLocation.Labels.NeighbourhoodName
		}
		if req.DestinationCity == "" {
			req.DestinationCity = destinationLocation.Labels.NeighbourhoodName
		}
		snapshot, _ = json.Marshal(map[string]any{
			"mode": "address", "origin": addressSearchSnapshot(originLocation),
			"destination": addressSearchSnapshot(destinationLocation), "captured_at": time.Now().UTC(),
		})
	} else {
		var err error
		req, err = input.toRouteRequest()
		if err != nil {
			fail(c, http.StatusUnprocessableEntity, "invalid_search", err.Error())
			return
		}
		req.ServiceMode = modeFilter
		req.Package = pkg
		originID, parseErr := uuid.Parse(req.OriginZoneID)
		if parseErr != nil {
			fail(c, http.StatusUnprocessableEntity, "invalid_search", "Choose a pickup zone.")
			return
		}
		origin, zoneErr := a.svc.Q.GetGeoZone(c.Request.Context(), originID)
		if zoneErr != nil {
			fail(c, http.StatusUnprocessableEntity, "invalid_search", "That pickup zone is not available.")
			return
		}
		req.OriginCity, req.OriginState = origin.Lga, origin.State
		destinationID, parseErr := uuid.Parse(req.DestinationZoneID)
		if parseErr != nil {
			fail(c, http.StatusUnprocessableEntity, "invalid_search", "Choose a destination zone.")
			return
		}
		destination, zoneErr := a.svc.Q.GetGeoZone(c.Request.Context(), destinationID)
		if zoneErr != nil {
			fail(c, http.StatusUnprocessableEntity, "invalid_search", "That destination zone is not available.")
			return
		}
		req.DestinationCity, req.DestinationState = destination.Lga, destination.State
		originZone, destZone = &originID, &destinationID
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), marketplaceTimeout)
	defer cancel()
	customerID := (*uuid.UUID)(nil)
	if user, ok := currentUser(c); ok {
		customerID = &user.ID
	}
	result, err := a.runMarketplaceSearch(ctx, req, customerID, marketplaceSearchOptions{
		RequestID: nullableRequestUUID(requestID), SearchPath: searchPath,
		OriginGeoZoneID: originZone, DestinationGeoZoneID: destZone,
		LocationProvider: providerName, FallbackUsed: false, LocationSnapshot: snapshot,
	}, modeFilter)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	providers, quotes := sortProviderResults(result.providers, order)
	partial := len(result.failures) > 0 && len(providers) > 0
	meta := gin.H{
		"request_id":           requestID,
		"search_path":          searchPath,
		"providers_considered": result.considered,
		"providers_quoted":     len(providers),
		"result_count":         len(providers),
		"failures":             result.failures,
		"partial":              partial,
		"sort":                 order,
		"expires_at":           time.Now().Add(service.MarketplaceQuoteExpiry),
		"unsupported":          false,
	}
	if locationMeta != nil {
		meta["location"] = locationMeta
	}
	if searchPath == "address" {
		eventProvider := providerName
		switch {
		case len(providers) > 0:
			a.addressSearch.LogEvent(ctx, geocoder.Event{RequestID: nullableStringPointer(requestID), Provider: eventProvider, Event: "search_completed", Status: "quoted", ResultCount: len(providers)})
		default:
			a.addressSearch.LogEvent(ctx, geocoder.Event{RequestID: nullableStringPointer(requestID), Provider: eventProvider, Event: "search_completed", Status: "no_direct_lane", FallbackStep: "no_direct_lane", ResultCount: 0})
		}
	}
	_ = strict
	c.JSON(http.StatusOK, gin.H{
		"search_id": result.searchID,
		"providers": providers,
		"quotes":    quotes,
		"meta":      meta,
	})
}

func (a *API) logUnsupportedSearch(c *gin.Context, requestID, mode string, origin, destination geocoder.SearchLocation, providerName string) {
	unsupportedID := uuid.Nil
	if user, ok := currentUser(c); ok {
		unsupportedID = user.ID
	}
	var unsupportedCustomer *uuid.UUID
	if unsupportedID != uuid.Nil {
		unsupportedCustomer = &unsupportedID
	}
	metadata, _ := json.Marshal(map[string]any{
		"service_mode":        mode,
		"origin_zone_id":      origin.Result.PrimaryZoneID(),
		"destination_zone_id": destination.Result.PrimaryZoneID(),
		"origin_lga":          origin.Labels.LgaName,
		"origin_state":        origin.Labels.StateName,
		"destination_lga":     destination.Labels.LgaName,
		"destination_state":   destination.Labels.StateName,
		"unsupported":         true,
	})
	demandLog, logErr := a.svc.Q.CreateMarketplaceSearchLog(c.Request.Context(), db.CreateMarketplaceSearchLogParams{
		CustomerID: unsupportedCustomer, OriginState: origin.Labels.StateName,
		OriginCity: origin.Labels.LgaName, DestinationState: destination.Labels.StateName,
		DestinationCity: destination.Labels.LgaName, SearchMetadata: metadata,
		ResultCount: 0, FailureCount: 0,
	})
	if logErr == nil {
		_, _ = a.svc.DB.Exec(c.Request.Context(), `
			UPDATE marketplace_search_logs
			SET request_id = $2, search_path = 'address', origin_geo_zone_id = $3,
			    destination_geo_zone_id = $4, location_provider = $5, fallback_used = true
			WHERE id = $1`,
			demandLog.ID, nullableRequestUUID(requestID),
			origin.Result.PrimaryZoneID(), destination.Result.PrimaryZoneID(), providerName)
	}
	a.addressSearch.LogEvent(c.Request.Context(), geocoder.Event{
		RequestID: nullableStringPointer(requestID), Provider: providerName,
		Event: "search_completed", Status: "unsupported", FallbackStep: "unsupported", ResultCount: 0,
	})
}

// chooseProviderOption picks the option used for display and sorting.
func chooseProviderOption(provider service.MarketplaceProviderResult, order string) (service.MarketplaceOption, bool) {
	available := make([]service.MarketplaceOption, 0, len(provider.Options))
	for _, option := range provider.Options {
		if option.Available {
			available = append(available, option)
		}
	}
	if len(available) == 0 {
		available = provider.Options
	}
	if len(available) == 0 {
		return service.MarketplaceOption{}, false
	}
	if order == "fastest" || order == "delivery" {
		best := available[0]
		for _, option := range available[1:] {
			if lessOptionalHours(option.EstimatedDeliveryHours, best.EstimatedDeliveryHours) ||
				(equalOptionalHours(option.EstimatedDeliveryHours, best.EstimatedDeliveryHours) && option.TotalPriceMinor < best.TotalPriceMinor) {
				best = option
			}
		}
		return best, true
	}
	if order == "pickup" {
		best := available[0]
		for _, option := range available[1:] {
			if lessOptionalHours(option.EstimatedPickupHours, best.EstimatedPickupHours) ||
				(equalOptionalHours(option.EstimatedPickupHours, best.EstimatedPickupHours) && lessOptionalHours(option.EstimatedDeliveryHours, best.EstimatedDeliveryHours)) {
				best = option
			}
		}
		return best, true
	}
	// Default: standard service with the cheapest handover.
	var standard []service.MarketplaceOption
	for _, option := range available {
		if option.ServiceLevel == "standard" {
			standard = append(standard, option)
		}
	}
	pool := standard
	if len(pool) == 0 {
		pool = available
	}
	best := pool[0]
	for _, option := range pool[1:] {
		if option.TotalPriceMinor < best.TotalPriceMinor {
			best = option
		}
	}
	return best, true
}

func lessOptionalHours(a, b *float64) bool {
	if a == nil && b == nil {
		return false
	}
	if a == nil {
		return false
	}
	if b == nil {
		return true
	}
	return *a < *b
}

func equalOptionalHours(a, b *float64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func sortProviderResults(providers []service.MarketplaceProviderResult, order string) ([]service.MarketplaceProviderResult, []service.MarketplaceQuote) {
	type item struct {
		provider service.MarketplaceProviderResult
		quote    service.MarketplaceQuote
	}
	items := make([]item, 0, len(providers))
	for _, provider := range providers {
		option, ok := chooseProviderOption(provider, order)
		if !ok {
			continue
		}
		quote := optionAsQuote(provider, option, provider.BookingSlug, nil)
		quote.QuoteReference = option.OptionReference
		items = append(items, item{provider: provider, quote: quote})
	}
	quotes := make([]service.MarketplaceQuote, len(items))
	for i := range items {
		quotes[i] = items[i].quote
	}
	service.SortMarketplaceQuotes(quotes, order)
	byProvider := make(map[string]item, len(items))
	for _, entry := range items {
		byProvider[entry.provider.ProviderID] = entry
	}
	sortedProviders := make([]service.MarketplaceProviderResult, 0, len(items))
	sortedQuotes := make([]service.MarketplaceQuote, 0, len(items))
	for _, quote := range quotes {
		entry, ok := byProvider[quote.ProviderID]
		if !ok {
			continue
		}
		sortedProviders = append(sortedProviders, entry.provider)
		sortedQuotes = append(sortedQuotes, quote)
	}
	return sortedProviders, sortedQuotes
}

func (a *API) runMarketplaceSearch(ctx context.Context, req service.MarketplaceRouteRequest, customerID *uuid.UUID, options marketplaceSearchOptions, modeFilter string) (marketplaceSearchResult, error) {
	destinationID, err := uuid.Parse(req.DestinationZoneID)
	if err != nil {
		return marketplaceSearchResult{}, err
	}
	originID, err := uuid.Parse(req.OriginZoneID)
	if err != nil {
		return marketplaceSearchResult{}, err
	}
	rows, queryErr := a.svc.Q.ListMarketplaceZoneRoutesForLane(ctx, db.ListMarketplaceZoneRoutesForLaneParams{
		OriginZoneID:      &originID,
		DestinationZoneID: &destinationID,
	})
	if queryErr != nil {
		return marketplaceSearchResult{}, queryErr
	}
	// Most specific route per provider wins (neighbourhood before LGA).
	bestRank := make(map[uuid.UUID]int32)
	for _, row := range rows {
		rank := row.OriginSpecificity + row.DestinationSpecificity
		if current, ok := bestRank[row.CompanyID]; !ok || rank > current {
			bestRank[row.CompanyID] = rank
		}
	}
	filtered := rows[:0]
	for _, row := range rows {
		if row.OriginSpecificity+row.DestinationSpecificity == bestRank[row.CompanyID] {
			filtered = append(filtered, row)
		}
	}
	rows = filtered
	routeIDs := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		routeIDs = append(routeIDs, row.RouteID)
	}
	optionsByRoute := make(map[uuid.UUID][]service.MarketplaceServiceOption)
	if len(routeIDs) > 0 {
		optionRows, optionErr := a.svc.Q.ListServiceOptionsByRouteIDs(ctx, routeIDs)
		if optionErr != nil {
			return marketplaceSearchResult{}, optionErr
		}
		for _, option := range optionRows {
			available := option.Status == "active"
			reason := ""
			if !available {
				reason = "Not offered"
			}
			optionsByRoute[option.RouteID] = append(optionsByRoute[option.RouteID], service.MarketplaceServiceOption{
				ID: option.ID.String(), Speed: option.Speed, PriceMinor: option.PriceMinor,
				DeliveryHours: numericPointer(option.DeliveryHours),
				CutoffTime:    derefString(option.CutoffTime),
				Available:     available, UnavailableReason: reason,
			})
		}
	}
	location, locErr := time.LoadLocation(a.cfg.BusinessTimezone)
	if locErr != nil {
		location = time.UTC
	}
	now := time.Now().In(location)
	expiresAt := time.Now().Add(service.MarketplaceQuoteExpiry)

	providers := make([]service.MarketplaceProviderResult, 0, len(rows))
	failures := make([]marketplaceProviderFailure, 0)
	failedProviders := make(map[string]bool)
	considered := make(map[string]bool, len(rows))

	for _, row := range rows {
		considered[row.CompanyID.String()] = true
		provider := zoneProviderFromRow(row)
		provider.PickupEligible = row.PickupEligible
		provider.DropoffEligible = row.DropoffEligible
		provider.CapacityPerDay = int(row.CapacityPerDay)
		provider.ServiceOptions = optionsByRoute[row.RouteID]
		if provider.CapacityPerDay > 0 {
			routeIDCopy := row.RouteID
			if booked, countErr := a.svc.Q.CountRouteBookingsToday(ctx, db.CountRouteBookingsTodayParams{
				CompanyID: row.CompanyID, RouteID: &routeIDCopy,
			}); countErr == nil {
				provider.BookingsToday = int(booked)
			}
		}
		facilities, facilityErr := a.providerFacilities(ctx, row.CompanyID, originID, row)
		if facilityErr != nil {
			a.log.Warn("could not load provider facilities", "company_id", row.CompanyID, "error", facilityErr)
		}
		if multi, legs, point, infoErr := a.routeMultiLegInfo(ctx, row.CompanyID, row.RouteID); infoErr == nil && multi {
			provider.IsMultiLeg = true
			provider.Legs = legs
			if point != nil {
				provider.CollectionPoint = &service.DropoffFacility{
					ID: "collection-point", Name: "Pickup point", Address: point.Address, Hours: point.Hours,
				}
			}
		}
		optionsList, buildErr := service.BuildZoneRouteOptions(provider, req, facilities, "", modeFilter, now, expiresAt)
		if buildErr != nil {
			a.log.Warn("zone route quote failed", "company_id", provider.CompanyID, "route_id", provider.RouteID, "error", buildErr)
			if !failedProviders[provider.CompanyID] {
				failedProviders[provider.CompanyID] = true
				failures = append(failures, marketplaceProviderFailure{Provider: provider.CompanyName, Code: optionFailureCode(buildErr)})
			}
			continue
		}
		if len(optionsList) == 0 {
			continue
		}
		providers = append(providers, service.MarketplaceProviderResult{
			ProviderID: provider.CompanyID, ProviderName: provider.CompanyName,
			ProviderLogo: provider.LogoURL, ProviderSlug: provider.CompanySlug,
			ProviderRating: provider.ProviderRating, ProviderResponseMinutes: provider.ProviderResponseMinutes,
			BookingSlug: provider.BookingSlug, IsMultiLeg: provider.IsMultiLeg, Legs: provider.Legs,
			Options: optionsList,
		})
	}

	metadata, _ := json.Marshal(map[string]any{
		"service_mode":          req.ServiceMode,
		"origin_zone_id":        req.OriginZoneID,
		"destination_zone_id":   req.DestinationZoneID,
		"origin_area":           req.OriginArea,
		"destination_area":      req.DestinationArea,
		"origin_address":        req.OriginAddress,
		"destination_address":   req.DestinationAddress,
		"origin_latitude":       req.OriginLatitude,
		"origin_longitude":      req.OriginLongitude,
		"destination_latitude":  req.DestinationLatitude,
		"destination_longitude": req.DestinationLongitude,
		"package":               req.Package,
		"pickup_required":       req.PickupRequired,
		"delivery_required":     req.DeliveryRequired,
	})
	logRow, err := a.svc.Q.CreateMarketplaceSearchLog(ctx, db.CreateMarketplaceSearchLogParams{
		CustomerID:       customerID,
		OriginState:      req.OriginState,
		OriginCity:       req.OriginCity,
		DestinationState: req.DestinationState,
		DestinationCity:  req.DestinationCity,
		SearchMetadata:   metadata,
		ResultCount:      int32(len(providers)),
		FailureCount:     int32(len(failures)),
	})
	if err != nil {
		return marketplaceSearchResult{}, err
	}
	if options.SearchPath != "" || options.RequestID != nil || options.OriginGeoZoneID != nil || options.DestinationGeoZoneID != nil || options.LocationProvider != "" {
		searchPath := options.SearchPath
		if searchPath == "" {
			searchPath = "manual"
		}
		if _, updateErr := a.svc.DB.Exec(ctx, `
			UPDATE marketplace_search_logs
			SET request_id = $2, search_path = $3, origin_geo_zone_id = $4,
			    destination_geo_zone_id = $5, location_provider = $6, fallback_used = $7
			WHERE id = $1`,
			logRow.ID, options.RequestID, searchPath, options.OriginGeoZoneID,
			options.DestinationGeoZoneID, options.LocationProvider, options.FallbackUsed); updateErr != nil {
			a.log.Warn("could not write address search log fields", "error", updateErr, "search_id", logRow.ID)
		}
	}
	if !options.SkipOptionStorage {
		if storeErr := a.storeSearchOptions(ctx, logRow.ID, providers, req, options.LocationSnapshot); storeErr != nil {
			a.log.Warn("could not store search options", "error", storeErr, "search_id", logRow.ID)
		}
	}
	return marketplaceSearchResult{
		providers:  providers,
		searchID:   logRow.ID,
		considered: len(considered),
		failures:   failures,
	}, nil
}

func zoneProviderFromRow(row db.ListMarketplaceZoneRoutesForLaneRow) service.ZoneRouteProvider {
	return zoneRouteProvider(
		row.CompanyID.String(), row.CompanyName, row.CompanySlug, row.BookingSlug, row.LogoUrl,
		row.PublicDescription, row.RouteID.String(),
		row.FromZoneID.String(), row.FromZoneName, row.FromState, row.FromLga,
		row.ToZoneID.String(), row.ToZoneName, row.ToState, row.ToLga,
		row.PriceMinor, row.IncludedWeightKg, row.AdditionalWeightFeeMinor,
		row.PickupAvailable, row.DropoffAvailable, row.EstimatedPickupHours, row.EstimatedDeliveryHours,
		row.AcceptedItemCategories, row.ProhibitedItemCategories, row.ProviderRating, row.ProviderResponseMinutes,
		derefString(row.DropoffBranchName), derefString(row.DropoffBranchAddress),
		service.ZoneRoutePricing{
			BasePriceMinor:           row.PriceMinor,
			IncludedWeightKg:         numericToFloat64(row.IncludedWeightKg),
			AdditionalWeightFeeMinor: row.AdditionalWeightFeeMinor,
			PickupFeeMinor:           row.PickupFeeMinor,
			HubDropoffDiscountMinor:  row.HubDropoffDiscountMinor,
			SizeTiers:                service.ParseSizeTiers(row.SizeTiers),
			VolumetricWeightEnabled:  row.VolumetricWeightEnabled,
			CodFeeType:               row.CodFeeType,
			CodFeeMinor:              row.CodFeeMinor,
			CodFeePercent:            numericToFloat64(row.CodFeePercent),
		},
	)
}

func zoneRouteProvider(
	companyID, companyName, companySlug, bookingSlug, logoURL string,
	publicDescription *string, routeID, fromZoneID, fromZoneName, fromState, fromLGA, toZoneID, toZoneName, toState, toLGA string,
	priceMinor int64, includedWeight pgtype.Numeric, additionalFeeMinor int64,
	pickupAvailable, dropoffAvailable bool, pickupHours, deliveryHours pgtype.Numeric,
	acceptedCategories, prohibitedCategories []string, providerRating, providerResponseMinutes float64,
	dropoffBranchName, dropoffBranchAddress string,
	pricing service.ZoneRoutePricing,
) service.ZoneRouteProvider {
	description := ""
	if publicDescription != nil {
		description = strings.TrimSpace(*publicDescription)
	}
	return service.ZoneRouteProvider{
		CompanyID:               companyID,
		CompanyName:             companyName,
		CompanySlug:             companySlug,
		BookingSlug:             bookingSlug,
		LogoURL:                 logoURL,
		PublicDescription:       description,
		RouteID:                 routeID,
		FromZoneID:              fromZoneID,
		FromZoneName:            fromZoneName,
		FromState:               fromState,
		FromLGA:                 fromLGA,
		ToZoneID:                toZoneID,
		ToZoneName:              toZoneName,
		ToState:                 toState,
		ToLGA:                   toLGA,
		DropoffBranchName:       dropoffBranchName,
		DropoffBranchAddress:    dropoffBranchAddress,
		Pricing:                 pricing,
		PickupAvailable:         pickupAvailable,
		DropoffAvailable:        dropoffAvailable,
		EstimatedPickupHours:    numericPointer(pickupHours),
		EstimatedDeliveryHours:  numericPointer(deliveryHours),
		AcceptedCategories:      acceptedCategories,
		ProhibitedCategories:    prohibitedCategories,
		ProviderRating:          providerRating,
		ProviderResponseMinutes: providerResponseMinutes,
	}
}

func quoteFailureCode(err error) string {
	switch {
	case errors.Is(err, service.ErrWeightExceeded), errors.Is(err, service.ErrParcelTooLarge):
		return "parcel_restriction"
	case errors.Is(err, service.ErrCategoryNotAllowed):
		return "category_not_allowed"
	case errors.Is(err, service.ErrRouteUnavailable):
		return "route_unavailable"
	case errors.Is(err, service.ErrNoRateConfigured):
		return "no_matching_rate"
	default:
		return "quote_failed"
	}
}

func numericPointer(v pgtype.Numeric) *float64 {
	if !v.Valid {
		return nil
	}
	value := numericToFloat64(v)
	if value <= 0 {
		return nil
	}
	return &value
}

func (a *API) persistMarketplaceQuote(ctx context.Context, searchID uuid.UUID, quote service.MarketplaceQuote, req service.MarketplaceRouteRequest, locationSnapshot []byte) (service.MarketplaceQuote, error) {
	serviceMode := quote.ServiceMode
	if serviceMode == "" {
		serviceMode = req.ServiceMode
	}
	if serviceMode == "" {
		serviceMode = "pickup"
	}
	packageSnapshot, err := json.Marshal(map[string]any{
		"package":               req.Package,
		"service_mode":          req.ServiceMode,
		"origin_area":           req.OriginArea,
		"destination_area":      req.DestinationArea,
		"origin_address":        req.OriginAddress,
		"destination_address":   req.DestinationAddress,
		"origin_latitude":       req.OriginLatitude,
		"origin_longitude":      req.OriginLongitude,
		"destination_latitude":  req.DestinationLatitude,
		"destination_longitude": req.DestinationLongitude,
		"pickup_required":       req.PickupRequired,
		"delivery_required":     req.DeliveryRequired,
	})
	if err != nil {
		return service.MarketplaceQuote{}, err
	}
	breakdown, err := json.Marshal(quote.Breakdown)
	if err != nil {
		return service.MarketplaceQuote{}, err
	}
	routeID, _ := uuid.Parse(quote.RouteID)
	rateSnapshot, err := json.Marshal(map[string]any{
		"route_id":                 quote.RouteID,
		"service_mode":             quote.ServiceMode,
		"distance_km":              quote.DistanceKm,
		"estimated_pickup_hours":   quote.EstimatedPickupHours,
		"estimated_delivery_hours": quote.EstimatedDeliveryHours,
		"price_is_estimate":        quote.PriceConfirmationType == "estimated",
		"is_multi_leg":             quote.IsMultiLeg,
		"legs":                     quote.Legs,
		"captured_at":              time.Now().UTC(),
	})
	if err != nil {
		return service.MarketplaceQuote{}, err
	}

	row, err := a.svc.Q.InsertMarketplaceQuote(ctx, db.InsertMarketplaceQuoteParams{
		QuoteReference:         quote.QuoteReference,
		SearchID:               &searchID,
		CompanyID:              mustUUID(quote.ProviderID),
		ProviderName:           quote.ProviderName,
		ProviderLogo:           quote.ProviderLogo,
		ProviderSlug:           quote.ProviderSlug,
		RouteID:                nullableUUID(routeID),
		OriginState:            quote.OriginState,
		OriginCity:             quote.OriginCity,
		DestinationState:       quote.DestinationState,
		DestinationCity:        quote.DestinationCity,
		ServiceKey:             quote.ServiceKey,
		ServiceName:            quote.ServiceName,
		DistanceKm:             float64ToNumeric(quote.DistanceKm),
		PackageSnapshot:        packageSnapshot,
		ChargeableWeightKg:     float64ToNumeric(quote.ChargeableWeightKg),
		BasePriceMinor:         quote.BasePriceMinor,
		AdditionalChargesMinor: quote.AdditionalChargesMinor,
		DiscountMinor:          quote.DiscountMinor,
		TotalPriceMinor:        quote.TotalPriceMinor,
		Currency:               quote.Currency,
		PriceConfirmationType:  quote.PriceConfirmationType,
		PriceBreakdown:         breakdown,
		RateSnapshot:           rateSnapshot,
		EstimatedDelivery:      optionalNonEmpty(quote.EstimatedDelivery),
		EstimatedDurationDays:  pgtype.Int4{Int32: int32(quote.EstimatedDurationDays), Valid: true},
		PickupAvailable:        quote.PickupAvailable,
		DeliveryAvailable:      quote.DeliveryAvailable,
		DeliveryMethod:         quote.DeliveryMethod,
		Conditions:             optionalNonEmpty(quote.Conditions),
		ExpiresAt:              quote.ExpiresAt,
		ServiceMode:            serviceMode,
		EstimatedPickup:        optionalNonEmpty(quote.EstimatedPickup),
		EstimatedPickupHours:   optionalNumeric(quote.EstimatedPickupHours),
		EstimatedDeliveryHours: optionalNumeric(quote.EstimatedDeliveryHours),
		OriginZoneName:         optionalNonEmpty(quote.OriginZoneName),
		DestinationZoneName:    optionalNonEmpty(quote.DestinationZoneName),
		DropoffBranchName:      optionalNonEmpty(quote.DropoffBranchName),
		DropoffBranchAddress:   optionalNonEmpty(quote.DropoffBranchAddress),
	})
	if err != nil {
		return service.MarketplaceQuote{}, err
	}
	if len(locationSnapshot) > 0 {
		if _, updateErr := a.svc.DB.Exec(ctx, `UPDATE marketplace_quotes SET location_snapshot = $2::jsonb WHERE id = $1`, row.ID, string(locationSnapshot)); updateErr != nil {
			a.log.Warn("could not store quote location snapshot", "error", updateErr, "quote_id", row.ID)
		}
	}
	saved := quoteFromDB(row)
	saved.BookingSlug = quote.BookingSlug
	return saved, nil
}

func optionalNonEmpty(value string) *string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func derefString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

// serviceOptionAvailability hides options that no longer make sense today.
// A passed cutoff greys the option out and the reason is shown to the shipper.
func serviceOptionAvailability(option db.RouteServiceOption, now time.Time) (bool, string) {
	if option.Status != "active" {
		return false, "Not offered"
	}
	cutoff := derefString(option.CutoffTime)
	if cutoff == "" {
		return true, ""
	}
	cutoffTime, err := time.Parse("15:04", cutoff)
	if err != nil {
		return true, ""
	}
	cutoffMinutes := cutoffTime.Hour()*60 + cutoffTime.Minute()
	nowMinutes := now.Hour()*60 + now.Minute()
	if nowMinutes > cutoffMinutes {
		return false, "Cutoff passed at " + cutoff
	}
	return true, ""
}

func mustUUID(value string) uuid.UUID {
	id, _ := uuid.Parse(value)
	return id
}

func nullableUUID(id uuid.UUID) *uuid.UUID {
	if id == uuid.Nil {
		return nil
	}
	return &id
}

func quoteFromDB(row db.MarketplaceQuote) service.MarketplaceQuote {
	quote := service.MarketplaceQuote{
		QuoteReference:         row.QuoteReference,
		ProviderID:             row.CompanyID.String(),
		ProviderName:           row.ProviderName,
		ProviderLogo:           row.ProviderLogo,
		ProviderSlug:           row.ProviderSlug,
		ServiceKey:             row.ServiceKey,
		ServiceName:            row.ServiceName,
		OriginState:            row.OriginState,
		OriginCity:             row.OriginCity,
		DestinationState:       row.DestinationState,
		DestinationCity:        row.DestinationCity,
		BasePriceMinor:         row.BasePriceMinor,
		ChargeableWeightKg:     numericToFloat64(row.ChargeableWeightKg),
		AdditionalChargesMinor: row.AdditionalChargesMinor,
		DiscountMinor:          row.DiscountMinor,
		TotalPriceMinor:        row.TotalPriceMinor,
		Currency:               row.Currency,
		EstimatedDurationDays:  int(row.EstimatedDurationDays.Int32),
		PickupAvailable:        row.PickupAvailable,
		DeliveryAvailable:      row.DeliveryAvailable,
		DeliveryMethod:         row.DeliveryMethod,
		PriceConfirmationType:  row.PriceConfirmationType,
		Status:                 row.Status,
		ExpiresAt:              row.ExpiresAt,
		DistanceKm:             numericToFloat64(row.DistanceKm),
		ServiceMode:            row.ServiceMode,
		DropoffAvailable:       row.ServiceMode == "dropoff",
		EstimatedPickupHours:   numericPointer(row.EstimatedPickupHours),
		EstimatedDeliveryHours: numericPointer(row.EstimatedDeliveryHours),
		OriginZoneName:         derefString(row.OriginZoneName),
		DestinationZoneName:    derefString(row.DestinationZoneName),
		DropoffBranchName:      derefString(row.DropoffBranchName),
		DropoffBranchAddress:   derefString(row.DropoffBranchAddress),
	}
	if row.EstimatedPickup != nil {
		quote.EstimatedPickup = *row.EstimatedPickup
	}
	if row.EstimatedDelivery != nil {
		quote.EstimatedDelivery = *row.EstimatedDelivery
	}
	if row.Conditions != nil {
		quote.Conditions = *row.Conditions
	}
	_ = json.Unmarshal(row.PriceBreakdown, &quote.Breakdown)
	var rateSnapshot struct {
		IsMultiLeg bool                         `json:"is_multi_leg"`
		Legs       []service.CustomerLegSummary `json:"legs"`
	}
	if json.Unmarshal(row.RateSnapshot, &rateSnapshot) == nil {
		quote.IsMultiLeg = rateSnapshot.IsMultiLeg
		quote.Legs = rateSnapshot.Legs
	}
	if quote.PriceConfirmationType == "estimated" {
		quote.PriceConfirmationNote = "Estimated price. Final price will be confirmed by the logistics provider after package inspection."
	}
	if time.Now().After(row.ExpiresAt) && quote.Status == "active" {
		quote.Status = "expired"
	}
	return quote
}

func (a *API) marketplaceQuote(c *gin.Context) {
	reference := strings.TrimSpace(c.Param("reference"))
	row, err := a.svc.Q.GetMarketplaceQuoteByReference(c.Request.Context(), reference)
	if err != nil {
		if err == pgx.ErrNoRows {
			if stored, storedErr := a.storedOption(c.Request.Context(), reference); storedErr == nil {
				c.JSON(http.StatusOK, gin.H{"quote": stored, "can_select": stored.Status == "active"})
				return
			}
			fail(c, http.StatusNotFound, "quote_not_found", "That quote was not found. Run the search again.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	quote := quoteFromDB(row)
	c.JSON(http.StatusOK, gin.H{"quote": quote, "can_select": quote.Status == "active"})
}

func (a *API) selectMarketplaceQuote(c *gin.Context) {
	var req struct {
		QuoteReference string `json:"quote_reference" binding:"required,min=8,max=60"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_selection", "Choose a valid quote.")
		return
	}
	reference := strings.TrimSpace(req.QuoteReference)
	row, err := a.svc.Q.GetMarketplaceQuoteByReference(c.Request.Context(), reference)
	if err != nil {
		if err == pgx.ErrNoRows {
			row, err = a.materializeSelectedOption(c.Request.Context(), reference)
		}
		if err != nil {
			if err == pgx.ErrNoRows {
				fail(c, http.StatusNotFound, "quote_not_found", "That quote was not found. Run the search again.")
				return
			}
			a.handleServiceError(c, err)
			return
		}
	}
	if time.Now().After(row.ExpiresAt) || row.Status == "expired" {
		fail(c, http.StatusGone, "quote_expired", "This quote has expired. Search again for the current price.")
		return
	}

	user, signedIn := currentUser(c)
	var customerID *uuid.UUID
	var guestHash *string
	if signedIn {
		customerID = &user.ID
	} else {
		token, err := a.marketplaceGuestToken(c)
		if err != nil {
			a.handleServiceError(c, err)
			return
		}
		hash := sha256.Sum256([]byte(token))
		encoded := hex.EncodeToString(hash[:])
		guestHash = &encoded
	}

	_, err = a.svc.Q.InsertSavedQuote(c.Request.Context(), db.InsertSavedQuoteParams{
		CustomerID:     customerID,
		GuestTokenHash: guestHash,
		QuoteID:        row.ID,
	})
	if err != nil && err != pgx.ErrNoRows {
		a.handleServiceError(c, err)
		return
	}
	_ = a.svc.Q.MarkMarketplaceQuoteSelected(c.Request.Context(), row.ID)

	quote := quoteFromDB(row)
	quote.Status = "selected"
	c.JSON(http.StatusOK, gin.H{"quote": quote, "saved": true})
}

func (a *API) marketplaceGuestToken(c *gin.Context) (string, error) {
	if existing, err := c.Cookie(marketplaceGuestCookie); err == nil && len(existing) >= 32 {
		return existing, nil
	}
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	token := hex.EncodeToString(buf)
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     marketplaceGuestCookie,
		Value:    token,
		Path:     "/",
		MaxAge:   int((24 * time.Hour).Seconds()),
		HttpOnly: true,
		Secure:   a.cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
	return token, nil
}

func (a *API) listCustomerQuotes(c *gin.Context) {
	user, _ := currentUser(c)
	_ = a.svc.Q.ExpireMarketplaceQuotes(c.Request.Context())
	rows, err := a.svc.Q.ListCustomerSavedQuotes(c.Request.Context(), &user.ID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	quotes := make([]gin.H, 0, len(rows))
	for _, row := range rows {
		quote := quoteFromDB(db.MarketplaceQuote{
			ID: row.ID, QuoteReference: row.QuoteReference, SearchID: row.SearchID,
			CompanyID: row.CompanyID, ProviderName: row.ProviderName, ProviderLogo: row.ProviderLogo,
			ProviderSlug: row.ProviderSlug, RouteID: row.RouteID, OriginState: row.OriginState,
			OriginCity: row.OriginCity, DestinationState: row.DestinationState, DestinationCity: row.DestinationCity,
			ServiceKey: row.ServiceKey, ServiceName: row.ServiceName, DistanceKm: row.DistanceKm,
			PackageSnapshot: row.PackageSnapshot, ChargeableWeightKg: row.ChargeableWeightKg,
			BasePriceMinor: row.BasePriceMinor, AdditionalChargesMinor: row.AdditionalChargesMinor,
			DiscountMinor: row.DiscountMinor, TotalPriceMinor: row.TotalPriceMinor, Currency: row.Currency,
			PriceConfirmationType: row.PriceConfirmationType, PriceBreakdown: row.PriceBreakdown,
			RateSnapshot: row.RateSnapshot, EstimatedDelivery: row.EstimatedDelivery,
			EstimatedDurationDays: row.EstimatedDurationDays, PickupAvailable: row.PickupAvailable,
			DeliveryAvailable: row.DeliveryAvailable, DeliveryMethod: row.DeliveryMethod,
			Conditions: row.Conditions, Status: row.Status, ExpiresAt: row.ExpiresAt, CreatedAt: row.CreatedAt,
		})
		quotes = append(quotes, gin.H{
			"saved_quote_id":   row.SavedQuoteID,
			"selection_status": row.SelectionStatus,
			"selected_at":      row.SelectedAt,
			"quote":            quote,
			"expired":          quote.Status == "expired",
		})
	}
	c.JSON(http.StatusOK, gin.H{"quotes": quotes})
}

func (a *API) getCustomerQuote(c *gin.Context) {
	user, _ := currentUser(c)
	row, err := a.svc.Q.GetCustomerSavedQuoteByReference(c.Request.Context(), db.GetCustomerSavedQuoteByReferenceParams{
		CustomerID:     &user.ID,
		QuoteReference: strings.TrimSpace(c.Param("reference")),
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			fail(c, http.StatusNotFound, "quote_not_found", "That saved quote was not found.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	quote := quoteFromDB(db.MarketplaceQuote{
		ID: row.ID, QuoteReference: row.QuoteReference, SearchID: row.SearchID,
		CompanyID: row.CompanyID, ProviderName: row.ProviderName, ProviderLogo: row.ProviderLogo,
		ProviderSlug: row.ProviderSlug, RouteID: row.RouteID, OriginState: row.OriginState,
		OriginCity: row.OriginCity, DestinationState: row.DestinationState, DestinationCity: row.DestinationCity,
		ServiceKey: row.ServiceKey, ServiceName: row.ServiceName, DistanceKm: row.DistanceKm,
		PackageSnapshot: row.PackageSnapshot, ChargeableWeightKg: row.ChargeableWeightKg,
		BasePriceMinor: row.BasePriceMinor, AdditionalChargesMinor: row.AdditionalChargesMinor,
		DiscountMinor: row.DiscountMinor, TotalPriceMinor: row.TotalPriceMinor, Currency: row.Currency,
		PriceConfirmationType: row.PriceConfirmationType, PriceBreakdown: row.PriceBreakdown,
		RateSnapshot: row.RateSnapshot, EstimatedDelivery: row.EstimatedDelivery,
		EstimatedDurationDays: row.EstimatedDurationDays, PickupAvailable: row.PickupAvailable,
		DeliveryAvailable: row.DeliveryAvailable, DeliveryMethod: row.DeliveryMethod,
		Conditions: row.Conditions, Status: row.Status, ExpiresAt: row.ExpiresAt, CreatedAt: row.CreatedAt,
	})
	c.JSON(http.StatusOK, gin.H{
		"saved_quote_id":   row.SavedQuoteID,
		"selection_status": row.SelectionStatus,
		"selected_at":      row.SelectedAt,
		"quote":            quote,
	})
}

func (a *API) selectCustomerQuote(c *gin.Context) {
	user, _ := currentUser(c)
	row, err := a.svc.Q.GetCustomerSavedQuoteByReference(c.Request.Context(), db.GetCustomerSavedQuoteByReferenceParams{
		CustomerID:     &user.ID,
		QuoteReference: strings.TrimSpace(c.Param("reference")),
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			fail(c, http.StatusNotFound, "quote_not_found", "That saved quote was not found.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	if time.Now().After(row.ExpiresAt) || row.Status == "expired" {
		fail(c, http.StatusGone, "quote_expired", "This quote has expired. Search again for the current price.")
		return
	}
	_ = a.svc.Q.MarkMarketplaceQuoteSelected(c.Request.Context(), row.ID)
	c.JSON(http.StatusOK, gin.H{"selected": true, "quote_reference": row.QuoteReference})
}

// ---- Provider listing settings ----

type marketplaceSettingsDTO struct {
	IsListed          bool       `json:"is_listed"`
	VisibilityStatus  string     `json:"visibility_status"`
	PublicDescription string     `json:"public_description"`
	PublishedAt       *time.Time `json:"published_at"`
}

func (a *API) getCompanyMarketplaceSettings(c *gin.Context) {
	tenant, _ := currentTenant(c)
	row, err := a.svc.Q.GetMarketplaceSettings(c.Request.Context(), tenant.CompanyID)
	if err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusOK, gin.H{"marketplace": marketplaceSettingsDTO{VisibilityStatus: "draft"}})
			return
		}
		a.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"marketplace": marketplaceSettingsDTO{
		IsListed:          row.IsListed,
		VisibilityStatus:  row.VisibilityStatus,
		PublicDescription: valueOrString(row.PublicDescription),
		PublishedAt:       row.PublishedAt,
	}})
}

func (a *API) updateCompanyMarketplaceSettings(c *gin.Context) {
	tenant, _ := currentTenant(c)
	company, err := a.svc.Q.GetCompanyByID(c.Request.Context(), tenant.CompanyID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	var req struct {
		IsListed          bool   `json:"is_listed"`
		PublicDescription string `json:"public_description" binding:"max=600"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_marketplace_settings", "Check the marketplace description.")
		return
	}
	description := strings.TrimSpace(req.PublicDescription)
	if req.IsListed {
		if company.Status != "verified" {
			fail(c, http.StatusForbidden, "provider_not_verified", "Your company must be verified before it can be listed.")
			return
		}
		// Listing is route-driven: a provider with no active zone route cannot
		// appear in any marketplace search, so it cannot be published.
		routes, routeErr := a.svc.Q.ListCompanyZoneRoutes(c.Request.Context(), tenant.CompanyID)
		if routeErr != nil {
			a.handleServiceError(c, routeErr)
			return
		}
		activeRoutes := 0
		for _, route := range routes {
			if route.Status == "active" {
				activeRoutes++
			}
		}
		if activeRoutes == 0 {
			fail(c, http.StatusUnprocessableEntity, "zones_routes_required", "Add at least one service zone and active route before listing in the marketplace.")
			return
		}
	}
	status := "paused"
	if req.IsListed {
		status = "listed"
	}
	var publishedAt *time.Time
	if req.IsListed {
		now := time.Now()
		publishedAt = &now
	}
	row, err := a.svc.Q.UpsertMarketplaceSettings(c.Request.Context(), db.UpsertMarketplaceSettingsParams{
		CompanyID:         tenant.CompanyID,
		IsListed:          req.IsListed,
		VisibilityStatus:  status,
		PublicDescription: optionalNonEmpty(description),
		PublishedAt:       publishedAt,
	})
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"marketplace": marketplaceSettingsDTO{
		IsListed:          row.IsListed,
		VisibilityStatus:  row.VisibilityStatus,
		PublicDescription: valueOrString(row.PublicDescription),
		PublishedAt:       row.PublishedAt,
	}})
}

func valueOrString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
