package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/bol-platform/backend/internal/auth"
	"github.com/bol-platform/backend/internal/config"
	db "github.com/bol-platform/backend/internal/db/sqlc"
	"github.com/bol-platform/backend/internal/files"
	"github.com/bol-platform/backend/internal/service"
	"github.com/bol-platform/backend/internal/storage"
)

var bookingPageSlugPattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,38}[a-z0-9])?$`)
var bookingPageSlugInvalidChars = regexp.MustCompile(`[^a-z0-9-]+`)
var bookingPageSlugRepeatedHyphens = regexp.MustCompile(`-+`)

func (a *API) publicConfig(c *gin.Context) {
	// Browser map configuration. Keeping the provider id in the response lets
	// the frontend swap tile/geocoding providers without changing this route.
	uploads := gin.H{"enabled": false}
	if a.svc != nil && a.svc.Files != nil && a.svc.Files.Enabled() {
		// Package photos are uploaded straight to R2 with a presigned PUT.
		uploads = gin.H{
			"enabled":   true,
			"max_bytes": 10 << 20,
			"accepted":  []string{"image/png", "image/jpeg", "image/webp"},
			"store":     "r2",
		}
	}
	mapKey := a.cfg.GeoapifyMapAPIKey
	if mapKey == "" {
		// Keep the current map behaviour working until the browser key is
		// split in the deployment. Search calls use the server key only.
		mapKey = a.cfg.GeoapifyAPIKey
	}
	activeProvider := a.cfg.AddressSearchProvider
	if activeProvider == "" {
		activeProvider = "geoapify"
	}
	c.JSON(http.StatusOK, gin.H{
		"map": gin.H{
			"provider": a.cfg.MapProvider,
			"api_key":  mapKey,
			"style":    a.cfg.GeoapifyMapStyle,
		},
		"address_search": gin.H{
			"provider":      activeProvider,
			"attribution":   "Powered by Geoapify · Data © OpenStreetMap contributors",
			"address_input": addressInputMode(a.cfg),
		},

		"uploads": uploads,
		"turnstile": gin.H{
			"enabled": a.authTurnstileEnabled(c.Request.Context()),
		},
		"booking": gin.H{
			"customer_account_required": a.customerBookingAccountRequired(c.Request.Context()),
		},
	})
}

// customerBookingAccountRequired reports whether visitors must sign in before a
// booking is created. It defaults to true when the settings row is missing.
// addressInputMode returns "manual" when the emergency kill switch is on.
// The manual picker then becomes the primary input until the switch is cleared.
func addressInputMode(cfg *config.Config) string {
	if cfg != nil && cfg.MarketplaceAddressInputDisabled {
		return "manual"
	}
	return "address"
}

func (a *API) customerBookingAccountRequired(ctx context.Context) bool {
	if a.svc == nil || a.svc.DB == nil {
		return true
	}
	var required bool
	err := a.svc.DB.QueryRow(ctx, `SELECT customer_booking_account_required FROM platform_settings WHERE id = true`).Scan(&required)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			a.log.Warn("could not load the booking account setting", "error", err)
		}
		return true
	}
	return required
}

func validateBookingPageSlug(value string) (string, string) {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" {
		return "", "Choose the name for your booking page."
	}
	if !bookingPageSlugPattern.MatchString(value) {
		return "", "Use 1–40 lowercase letters, numbers or hyphens, without a leading or trailing hyphen."
	}
	if strings.Contains(value, "--") {
		return "", "Consecutive hyphens are not allowed."
	}
	return value, ""
}

func trimmedPtr(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

type bookingPageDTO struct {
	Slug        string  `json:"slug"`
	Headline    *string `json:"headline"`
	Description *string `json:"description"`
	IsPublished bool    `json:"is_published"`
}

func toBookingPageDTO(page db.BookingPage) bookingPageDTO {
	return bookingPageDTO{
		Slug:        page.Slug,
		Headline:    page.Headline,
		Description: page.Description,
		IsPublished: page.IsPublished,
	}
}

func defaultBookingPageSlug(company db.Company) string {
	name := strings.Fields(company.Name)
	candidates := []string{company.Slug}
	if len(name) > 0 {
		candidates = append([]string{name[0]}, candidates...)
	}

	for _, candidate := range candidates {
		candidate = strings.ToLower(candidate)
		candidate = bookingPageSlugInvalidChars.ReplaceAllString(candidate, "-")
		candidate = strings.Trim(candidate, "-")
		candidate = bookingPageSlugRepeatedHyphens.ReplaceAllString(candidate, "-")
		if len(candidate) > 40 {
			candidate = strings.TrimRight(candidate[:40], "-")
		}
		if slug, reason := validateBookingPageSlug(candidate); reason == "" {
			return slug
		}
	}
	return "company"
}

func (a *API) getBookingPage(c *gin.Context) {
	tenant, _ := currentTenant(c)
	page, err := a.svc.Q.GetBookingPageByCompany(c.Request.Context(), tenant.CompanyID)
	if err != nil {
		if err == pgx.ErrNoRows {
			company, companyErr := a.svc.Q.GetCompanyByID(c.Request.Context(), tenant.CompanyID)
			if companyErr != nil {
				a.handleServiceError(c, companyErr)
				return
			}
			if company.Status != "verified" {
				c.JSON(http.StatusOK, gin.H{"booking_page": nil})
				return
			}

			baseSlug := defaultBookingPageSlug(company)
			slug := baseSlug
			available := false
			for suffix := 2; suffix <= 1000; suffix++ {
				taken, existsErr := a.svc.Q.BookingPageSlugExists(c.Request.Context(), slug)
				if existsErr != nil {
					a.handleServiceError(c, existsErr)
					return
				}
				if !taken {
					available = true
					break
				}
				number := strconv.Itoa(suffix)
				prefix := baseSlug[:min(len(baseSlug), 40-len(number)-1)]
				slug = strings.TrimRight(prefix, "-") + "-" + number
			}
			if !available {
				fail(c, http.StatusConflict, "booking_page_slug_taken", "Could not choose an available default booking page name.")
				return
			}

			page, err = a.svc.Q.UpsertBookingPage(c.Request.Context(), db.UpsertBookingPageParams{
				CompanyID:   tenant.CompanyID,
				Slug:        slug,
				Headline:    "",
				Description: "",
				IsPublished: true,
			})
			if err != nil {
				if isUniqueViolation(err) {
					fail(c, http.StatusConflict, "booking_page_slug_taken", "The default booking page name was claimed by another company. Please refresh to try again.")
					return
				}
				a.handleServiceError(c, err)
				return
			}
			c.JSON(http.StatusOK, gin.H{"booking_page": toBookingPageDTO(page)})
			return
		}
		a.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"booking_page": toBookingPageDTO(page)})
}

func (a *API) checkBookingPageSlug(c *gin.Context) {
	tenant, _ := currentTenant(c)
	slug, reason := validateBookingPageSlug(c.Query("slug"))
	if reason != "" {
		c.JSON(http.StatusOK, gin.H{"slug": slug, "available": false, "reason": reason})
		return
	}

	taken, err := a.svc.Q.BookingPageSlugExists(c.Request.Context(), slug)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	if taken {
		current, currentErr := a.svc.Q.GetBookingPageByCompany(c.Request.Context(), tenant.CompanyID)
		if currentErr == nil && current.Slug == slug {
			c.JSON(http.StatusOK, gin.H{"slug": slug, "available": true})
			return
		}
		c.JSON(http.StatusOK, gin.H{"slug": slug, "available": false, "reason": "That booking page name is already taken."})
		return
	}

	c.JSON(http.StatusOK, gin.H{"slug": slug, "available": true})
}

func (a *API) upsertBookingPage(c *gin.Context) {
	tenant, _ := currentTenant(c)

	company, err := a.svc.Q.GetCompanyByID(c.Request.Context(), tenant.CompanyID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	if company.Status != "verified" {
		fail(c, http.StatusForbidden, "provider_not_approved", "Your booking page becomes available once your company is approved.")
		return
	}

	var req struct {
		Slug        string  `json:"slug" binding:"required,max=40"`
		Headline    *string `json:"headline" binding:"omitempty,max=120"`
		Description *string `json:"description" binding:"omitempty,max=600"`
		IsPublished *bool   `json:"is_published"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_input", "Check the booking page details you entered.")
		return
	}

	slug, reason := validateBookingPageSlug(req.Slug)
	if reason != "" {
		fail(c, http.StatusUnprocessableEntity, "invalid_slug", reason)
		return
	}

	taken, err := a.svc.Q.BookingPageSlugExists(c.Request.Context(), slug)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	if taken {
		current, currentErr := a.svc.Q.GetBookingPageByCompany(c.Request.Context(), tenant.CompanyID)
		if currentErr != nil || current.Slug != slug {
			fail(c, http.StatusConflict, "slug_taken", "That booking page name is already taken.")
			return
		}
	}

	published := true
	current, currentErr := a.svc.Q.GetBookingPageByCompany(c.Request.Context(), tenant.CompanyID)
	if currentErr == nil {
		published = current.IsPublished
	}
	if req.IsPublished != nil {
		published = *req.IsPublished
	}

	page, err := a.svc.Q.UpsertBookingPage(c.Request.Context(), db.UpsertBookingPageParams{
		CompanyID:   tenant.CompanyID,
		Slug:        slug,
		Headline:    valueOr(trimmedPtr(req.Headline), ""),
		Description: valueOr(trimmedPtr(req.Description), ""),
		IsPublished: published,
	})
	if err != nil {
		if isUniqueViolation(err) {
			fail(c, http.StatusConflict, "slug_taken", "That booking page name is already taken.")
			return
		}
		a.handleServiceError(c, err)
		return
	}

	a.svc.Audit(c.Request.Context(), service.AuditEntry{
		ActorID:    actorID(c),
		CompanyID:  &tenant.CompanyID,
		Action:     "company.booking_page_updated",
		EntityType: "booking_page",
		EntityID:   &page.ID,
		Metadata:   map[string]any{"slug": page.Slug, "is_published": page.IsPublished},
		IP:         c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
	})
	c.JSON(http.StatusOK, gin.H{"booking_page": toBookingPageDTO(page)})
}

func (a *API) publicBookingPage(c *gin.Context) {
	slug, reason := validateBookingPageSlug(c.Param("slug"))
	if reason != "" {
		fail(c, http.StatusNotFound, "booking_page_not_found", "That booking page was not found.")
		return
	}

	row, err := a.svc.Q.GetPublicBookingPage(c.Request.Context(), slug)
	if err != nil {
		if err == pgx.ErrNoRows {
			fail(c, http.StatusNotFound, "booking_page_not_found", "That booking page was not found.")
			return
		}
		a.handleServiceError(c, err)
		return
	}

	var operatingHours any
	if len(row.OperatingHours) > 0 {
		_ = json.Unmarshal(row.OperatingHours, &operatingHours)
	}
	if operatingHours == nil {
		operatingHours = gin.H{}
	}

	branches, err := a.svc.Q.ListPublicCompanyBranches(c.Request.Context(), row.CompanyID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	branchItems := make([]publicBranchDTO, 0, len(branches))
	for _, branch := range branches {
		branchItems = append(branchItems, publicBranchFromRow(branch))
	}

	reviews, err := a.svc.Q.ListCompanyReviews(c.Request.Context(), row.CompanyID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	reviewItems := make([]publicReviewDTO, 0, len(reviews))
	for _, review := range reviews {
		reviewItems = append(reviewItems, publicReviewFromRow(review))
	}
	summary, err := a.svc.Q.GetCompanyReviewSummary(c.Request.Context(), row.CompanyID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}

	branding := a.brandingForPublicPage(c.Request.Context(), row.CompanyID,
		row.LogoUrl, nil, row.CoverImageUrl, row.PrimaryColor, row.SecondaryColor)

	c.JSON(http.StatusOK, gin.H{
		"booking_page": gin.H{
			"slug":        row.Slug,
			"headline":    row.Headline,
			"description": row.Description,
		},
		"company": gin.H{
			"id":               row.CompanyID,
			"name":             row.Name,
			"slug":             row.CompanySlug,
			"public_name":      row.PublicName,
			"business_email":   row.BusinessEmail,
			"phone":            row.Phone,
			"city":             row.City,
			"state":            row.State,
			"country":          row.Country,
			"currency":         row.Currency,
			"operating_hours":  operatingHours,
			"description":      row.Description_2,
			"website_url":      row.WebsiteUrl,
			"instagram_url":    row.InstagramUrl,
			"facebook_url":     row.FacebookUrl,
			"twitter_url":      row.TwitterUrl,
			"linkedin_url":     row.LinkedinUrl,
			"year_established": optionalInt32(row.YearEstablished),
			"photo_urls":       nonNilStrings(row.PhotoUrls),
			"verified_at":      row.VerifiedAt,
			"status":           row.CompanyStatus,
			"founding_partner": row.FoundingPartner,
		},
		"branding": gin.H{
			"logo_url":        branding.LogoURL,
			"primary_color":   branding.PrimaryColor,
			"secondary_color": branding.SecondaryColor,
			"cover_image_url": branding.CoverImageURL,
		},
		"item_categories": gin.H{
			"accepted":   nonNilStrings(row.AcceptedItemCategories),
			"prohibited": nonNilStrings(row.ProhibitedItemCategories),
		},
		"subdomain": row.Subdomain,
		"branches":  branchItems,
		"reviews":   reviewItems,
		"review_summary": gin.H{
			"review_count":   summary.ReviewCount,
			"average_rating": summary.AverageRating,
		},
	})
}

func (a *API) publicBookingZoneRoutes(c *gin.Context) {
	slug, reason := validateBookingPageSlug(c.Param("slug"))
	if reason != "" {
		fail(c, http.StatusNotFound, "booking_page_not_found", "That booking page was not found.")
		return
	}
	page, err := a.svc.Q.GetPublicBookingPage(c.Request.Context(), slug)
	if err != nil {
		if err == pgx.ErrNoRows {
			fail(c, http.StatusNotFound, "booking_page_not_found", "That booking page was not found.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	if page.CompanyStatus != "verified" {
		fail(c, http.StatusConflict, "provider_not_taking_bookings", "This provider is not currently taking bookings.")
		return
	}
	routes, err := a.svc.Q.ListPublicBookingZoneRoutes(c.Request.Context(), page.CompanyID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	options, err := a.svc.Q.ListCompanyRouteServiceOptions(c.Request.Context(), page.CompanyID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	byRoute := make(map[uuid.UUID][]gin.H)
	for _, option := range options {
		byRoute[option.RouteID] = append(byRoute[option.RouteID], gin.H{
			"id": option.ID, "speed": option.Speed, "price_minor": option.PriceMinor,
			"delivery_hours": numericPointer(option.DeliveryHours), "cutoff_time": option.CutoffTime,
			"status": option.Status,
		})
	}
	partnerCarriersEnabled, _ := a.svc.Q.PartnerCarriersEnabledForCompany(c.Request.Context(), page.CompanyID)
	items := make([]gin.H, 0, len(routes))
	for _, route := range routes {
		item := gin.H{
			"id": route.ID, "price_minor": route.PriceMinor, "service_options": byRoute[route.ID],
			"included_weight_kg":          numericToFloat64(route.IncludedWeightKg),
			"additional_weight_fee_minor": route.AdditionalWeightFeeMinor,
			"pickup_available":            route.PickupAvailable,
			"dropoff_available":           route.DropoffAvailable,
			"estimated_pickup_hours":      numericPointer(route.EstimatedPickupHours),
			"estimated_delivery_hours":    numericPointer(route.EstimatedDeliveryHours),
			"from_zone":                   gin.H{"id": route.FromZoneID, "geo_zone_id": route.FromGeoZoneID, "name": route.FromZoneName, "state": route.FromState, "lga": route.FromLga},
			"to_zone":                     gin.H{"id": route.ToZoneID, "geo_zone_id": route.ToGeoZoneID, "name": route.ToZoneName, "state": route.ToState, "lga": route.ToLga},
			"dropoff_branch_id":           route.DropoffBranchID,
			"dropoff_branch_name":         route.DropoffBranchName,
			"dropoff_branch_address":      route.DropoffBranchAddress,
		}
		if partnerCarriersEnabled {
			if multi, legs, point, infoErr := a.routeMultiLegInfo(c.Request.Context(), page.CompanyID, route.ID); infoErr == nil && multi {
				item["is_multi_leg"] = true
				item["legs"] = legs
				item["doorstep_available"] = true
				if point != nil {
					// Hide the carrier name before booking. The customer sees
					// only the provider and the collection address.
					item["collection_point"] = gin.H{
						"name": "Pickup point", "address": point.Address, "hours": point.Hours,
					}
				} else {
					item["collection_point"] = nil
				}
			}
		}
		items = append(items, item)
	}
	c.JSON(http.StatusOK, gin.H{"routes": items})
}

func (a *API) createPublicBooking(c *gin.Context) {
	slug, reason := validateBookingPageSlug(c.Param("slug"))
	if reason != "" {
		fail(c, http.StatusNotFound, "booking_page_not_found", "That booking page was not found.")
		return
	}
	page, err := a.svc.Q.GetPublicBookingPage(c.Request.Context(), slug)
	if err != nil {
		if err == pgx.ErrNoRows {
			fail(c, http.StatusNotFound, "booking_page_not_found", "That booking page was not found.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	if page.CompanyStatus != "verified" {
		fail(c, http.StatusConflict, "provider_not_taking_bookings", "This provider is not currently taking bookings.")
		return
	}
	var req struct {
		SenderName             string   `json:"sender_name" binding:"required,min=2,max=120"`
		SenderPhone            string   `json:"sender_phone" binding:"required,min=7,max=30"`
		ReceiverName           string   `json:"receiver_name" binding:"required,min=2,max=120"`
		ReceiverPhone          string   `json:"receiver_phone" binding:"required,min=7,max=30"`
		PickupAddress          string   `json:"pickup_address" binding:"omitempty,max=500"`
		DropoffAddress         string   `json:"dropoff_address" binding:"omitempty,max=500"`
		PackageCategory        string   `json:"package_category" binding:"required,oneof=cloth electronics document food jewelry other"`
		DeclaredValueMinor     int64    `json:"declared_value_minor" binding:"required,min=0"`
		WeightKg               float64  `json:"weight_kg" binding:"required,gt=0,lte=500"`
		LengthCM               *float64 `json:"length_cm" binding:"omitempty,gt=0,lte=300"`
		WidthCM                *float64 `json:"width_cm" binding:"omitempty,gt=0,lte=300"`
		HeightCM               *float64 `json:"height_cm" binding:"omitempty,gt=0,lte=300"`
		AdditionalInstructions string   `json:"additional_instructions" binding:"max=1000"`
		PackagePhotoURL        string   `json:"package_photo_url" binding:"omitempty,max=1000"`
		PackagePhotoFileID     string   `json:"package_photo_file_id" binding:"omitempty,uuid"`
		PickupLatitude         *float64 `json:"pickup_latitude"`
		PickupLongitude        *float64 `json:"pickup_longitude"`
		DropoffLatitude        *float64 `json:"dropoff_latitude"`
		DropoffLongitude       *float64 `json:"dropoff_longitude"`
		SelectedRouteID        *string  `json:"selected_route_id"`
		SelectedZoneRouteID    *string  `json:"selected_zone_route_id"`
		OriginZoneID           string   `json:"origin_zone_id"`
		DestinationZoneID      string   `json:"destination_zone_id"`
		OriginGeoZoneID        string   `json:"origin_geo_zone_id" binding:"omitempty,uuid"`
		DestinationGeoZoneID   string   `json:"destination_geo_zone_id" binding:"omitempty,uuid"`
		DeliverySpeed          string   `json:"delivery_speed" binding:"omitempty,oneof=instant standard express same_day"`
		ServiceMode            string   `json:"service_mode" binding:"omitempty,oneof=pickup dropoff"`
		HandoverMethod         string   `json:"handover_method" binding:"omitempty,oneof=rider_pickup hub_dropoff"`
		ServiceLevel           string   `json:"service_level" binding:"omitempty,oneof=standard same_day instant"`
		FacilityID             string   `json:"facility_id" binding:"omitempty,uuid"`
		QuoteReference         string   `json:"quote_reference" binding:"omitempty,max=80"`
		FinalDeliveryMode      string   `json:"final_delivery_mode" binding:"omitempty,oneof=doorstep pickup_point"`
		SizeTier               string   `json:"size_tier" binding:"omitempty,max=40"`
		CodEnabled             bool     `json:"cod_enabled"`
		CodAmountMinor         int64    `json:"cod_amount_minor" binding:"omitempty,min=0"`
		InsuranceEnabled       bool     `json:"insurance_enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_booking", "Check the package, route and contact details.")
		return
	}
	// This endpoint already requires a signed-in customer, so a Turnstile
	// challenge adds friction without protecting an anonymous action.
	if req.DeclaredValueMinor > 10_000_000_000_00 {
		fail(c, http.StatusBadRequest, "invalid_item_value", "The item value is too large.")
		return
	}
	if !service.ItemCategoryAllowed(req.PackageCategory, page.AcceptedItemCategories, page.ProhibitedItemCategories) {
		fail(c, http.StatusUnprocessableEntity, "item_category_not_allowed", "This provider does not accept that item category. Choose another category.")
		return
	}

	var routeID *uuid.UUID
	// Multi-leg routes snapshot their legs onto the new booking.
	var selectedZoneRouteID *uuid.UUID
	// The geo zone ids are kept so the provider can save this exact lane as a
	// confirmed-price route after quoting it.
	originGeoZoneID := optionalUUID(req.OriginGeoZoneID)
	destinationGeoZoneID := optionalUUID(req.DestinationGeoZoneID)
	deliverySpeed := strings.TrimSpace(req.DeliverySpeed)
	if deliverySpeed == "" {
		deliverySpeed = "standard"
	}
	deliveryPriceMinor := int64(0)
	distanceKM := float64(0)
	priceIsEstimate := true
	serviceMode := strings.TrimSpace(req.ServiceMode)
	if method := strings.TrimSpace(req.HandoverMethod); method != "" {
		if method == "hub_dropoff" {
			serviceMode = "dropoff"
		} else {
			serviceMode = "pickup"
		}
	}
	if level := strings.TrimSpace(req.ServiceLevel); level != "" {
		deliverySpeed = level
	}
	if serviceMode == "" {
		serviceMode = "pickup"
	}
	var (
		serviceOptionID      *uuid.UUID
		serviceSpeed         string
		serviceDeliveryHours *float64
		serviceCutoff        string
		pickupInstructions   string
		dropoffBranchID      *uuid.UUID
		dropoffBranchAddress string
	)
	var priceBreakdown service.PricingBreakdown
	priceBreakdownJSON := []byte("{}")
	var priceVersionUsed string
	failedDeliveryFeeMinor := int64(0)
	if req.SelectedZoneRouteID != nil && strings.TrimSpace(*req.SelectedZoneRouteID) != "" {
		parsedID, parseErr := uuid.Parse(strings.TrimSpace(*req.SelectedZoneRouteID))
		if parseErr != nil {
			fail(c, http.StatusBadRequest, "invalid_route", "Choose a zone route offered by this provider.")
			return
		}
		selectedZoneRouteID = &parsedID
		selectedRoute, routeErr := a.svc.Q.GetPublicBookingZoneRoute(c.Request.Context(), db.GetPublicBookingZoneRouteParams{
			CompanyID: page.CompanyID,
			ID:        parsedID,
		})
		if routeErr != nil {
			if routeErr == pgx.ErrNoRows {
				fail(c, http.StatusBadRequest, "invalid_route", "That zone route is no longer available.")
				return
			}
			a.handleServiceError(c, routeErr)
			return
		}
		if originID, originErr := uuid.Parse(strings.TrimSpace(req.OriginZoneID)); originErr == nil && selectedRoute.FromZoneID != originID {
			fail(c, http.StatusBadRequest, "invalid_route", "The pickup zone does not match that route.")
			return
		}
		if destinationID, destinationErr := uuid.Parse(strings.TrimSpace(req.DestinationZoneID)); destinationErr == nil && selectedRoute.ToZoneID != destinationID {
			fail(c, http.StatusBadRequest, "invalid_route", "The destination zone does not match that route.")
			return
		}
		if selectedRoute.MaxWeightKg.Valid && req.WeightKg > numericToFloat64(selectedRoute.MaxWeightKg) {
			fail(c, http.StatusUnprocessableEntity, "parcel_too_large", "This package is heavier than the route allows.")
			return
		}
		for _, restricted := range selectedRoute.RestrictedItems {
			if strings.EqualFold(strings.TrimSpace(restricted), strings.TrimSpace(req.PackageCategory)) {
				fail(c, http.StatusUnprocessableEntity, "item_restricted", "This route does not accept that item type.")
				return
			}
		}
		if selectedRoute.CapacityPerDay > 0 {
			booked, countErr := a.svc.Q.CountRouteBookingsToday(c.Request.Context(), db.CountRouteBookingsTodayParams{
				CompanyID: page.CompanyID, RouteID: &parsedID,
			})
			if countErr == nil && booked >= int64(selectedRoute.CapacityPerDay) {
				fail(c, http.StatusConflict, "daily_capacity_full", "This route has reached its capacity for today. Try again tomorrow.")
				return
			}
		}
		option, optionErr := a.svc.Q.GetRouteServiceOptionBySpeed(c.Request.Context(), db.GetRouteServiceOptionBySpeedParams{
			RouteID: parsedID, Speed: deliverySpeed,
		})
		switch {
		case optionErr == nil:
			location, locErr := time.LoadLocation(a.cfg.BusinessTimezone)
			if locErr != nil {
				location = time.UTC
			}
			available, reason := serviceOptionAvailability(option, time.Now().In(location))
			if !available {
				fail(c, http.StatusUnprocessableEntity, "service_option_unavailable", "That speed is not available now: "+reason+".")
				return
			}
			if option.Speed == "instant" && !strings.EqualFold(selectedRoute.FromLga, selectedRoute.ToLga) {
				fail(c, http.StatusUnprocessableEntity, "instant_intracity_only", "Instant is only available when pickup and destination are in the same city.")
				return
			}
			serviceOptionID = &option.ID
			serviceSpeed = option.Speed
			serviceDeliveryHours = numericPointer(option.DeliveryHours)
			serviceCutoff = derefString(option.CutoffTime)
		case optionErr == pgx.ErrNoRows:
			if deliverySpeed != "standard" {
				fail(c, http.StatusUnprocessableEntity, "service_option_unavailable", "This route does not offer that speed.")
				return
			}
			serviceSpeed = "standard"
		default:
			a.handleServiceError(c, optionErr)
			return
		}
		serviceOptions := map[string]service.PricingServiceOption{}
		if optionErr == nil {
			surcharge := service.PricingServiceOption{
				Available:     true,
				SurchargeType: option.SurchargeType,
			}
			value := numericToFloat64(option.SurchargeValue)
			if strings.EqualFold(option.SurchargeType, "percent") {
				surcharge.Percent = value
			} else {
				surcharge.FlatMinor = int64(value * 100)
				if surcharge.FlatMinor == 0 && option.PriceMinor > selectedRoute.PriceMinor {
					surcharge.FlatMinor = option.PriceMinor - selectedRoute.PriceMinor
				}
			}
			serviceOptions[option.Speed] = surcharge
		}
		standardCutoff := ""
		if deliverySpeed != "standard" {
			if standardOption, standardErr := a.svc.Q.GetRouteServiceOptionBySpeed(c.Request.Context(), db.GetRouteServiceOptionBySpeedParams{
				RouteID: parsedID, Speed: "standard",
			}); standardErr == nil {
				standardCutoff = derefString(standardOption.CutoffTime)
			}
		}
		location, locErr := time.LoadLocation(a.cfg.BusinessTimezone)
		if locErr != nil {
			location = time.UTC
		}
		now := time.Now().In(location)
		effectiveDate := time.Time{}
		versionID := selectedRoute.ID.String()
		if selectedRoute.EffectiveFrom != nil && !selectedRoute.EffectiveFrom.After(now) {
			effectiveDate = *selectedRoute.EffectiveFrom
			versionID += "@" + effectiveDate.Format("2006-01-02")
		}
		failedFee := selectedRoute.FailedDeliveryFeeMinor
		if failedFee == 0 {
			failedFee = selectedRoute.ReturnFeeMinor
		}
		version := service.PricingVersion{
			ID:                       versionID,
			EffectiveDate:            effectiveDate,
			BasePriceMinor:           selectedRoute.PriceMinor,
			IncludedWeightKg:         numericToFloat64(selectedRoute.IncludedWeightKg),
			AdditionalWeightFeeMinor: selectedRoute.AdditionalWeightFeeMinor,
			PickupFeeMinor:           selectedRoute.PickupFeeMinor,
			HubDropoffDiscountMinor:  selectedRoute.HubDropoffDiscountMinor,
			ServiceOptions:           serviceOptions,
			SizeTiers:                service.ParseSizeTiers(selectedRoute.SizeTiers),
			VolumetricEnabled:        selectedRoute.VolumetricWeightEnabled,
			CodFeeType:               selectedRoute.CodFeeType,
			CodFeeMinor:              selectedRoute.CodFeeMinor,
			CodFeePercent:            numericToFloat64(selectedRoute.CodFeePercent),
			InsuranceRatePercent:     numericToFloat64(selectedRoute.InsuranceRatePercent),
			FailedDeliveryFeeMinor:   failedFee,
		}
		maxWeightKg := float64(0)
		if selectedRoute.MaxWeightKg.Valid {
			maxWeightKg = numericToFloat64(selectedRoute.MaxWeightKg)
		}
		fromGeoZoneID, toGeoZoneID := "", ""
		if selectedRoute.FromGeoZoneID != nil {
			fromGeoZoneID = selectedRoute.FromGeoZoneID.String()
		}
		if selectedRoute.ToGeoZoneID != nil {
			toGeoZoneID = selectedRoute.ToGeoZoneID.String()
		}
		handoverMethod := "rider_pickup"
		if serviceMode == "dropoff" {
			handoverMethod = "hub_dropoff"
		}
		bookingDimensions := func(value *float64) float64 {
			if value == nil {
				return 0
			}
			return *value
		}
		price, priceErr := service.PriceBooking(service.PricingRequest{
			RouteID: selectedRoute.ID.String(),
			Routes: []service.PricingRoute{{
				ID:                   selectedRoute.ID.String(),
				FromZoneID:           selectedRoute.FromZoneID.String(),
				ToZoneID:             selectedRoute.ToZoneID.String(),
				FromGeoZoneID:        fromGeoZoneID,
				ToGeoZoneID:          toGeoZoneID,
				Active:               true,
				MaxWeightKg:          maxWeightKg,
				RestrictedCategories: selectedRoute.RestrictedItems,
				SameCity:             strings.EqualFold(selectedRoute.FromLga, selectedRoute.ToLga),
				PickupAvailable:      selectedRoute.PickupAvailable,
				DropoffAvailable:     selectedRoute.DropoffAvailable,
				StandardCutoff:       standardCutoff,
				TierOverflow:         selectedRoute.SizeTierOverflow,
				AfterCutoffAction:    selectedRoute.AfterCutoffAction,
				RoundingStepMinor:    selectedRoute.PriceRoundingMinor,
				Versions:             []service.PricingVersion{version},
			}},
			Booking: service.PricingBooking{
				ActualWeightKg:     req.WeightKg,
				LengthCM:           bookingDimensions(req.LengthCM),
				WidthCM:            bookingDimensions(req.WidthCM),
				HeightCM:           bookingDimensions(req.HeightCM),
				SizeTier:           req.SizeTier,
				ServiceLevel:       deliverySpeed,
				HandoverMethod:     handoverMethod,
				CodEnabled:         req.CodEnabled,
				CodAmountMinor:     req.CodAmountMinor,
				InsuranceEnabled:   req.InsuranceEnabled,
				DeclaredValueMinor: req.DeclaredValueMinor,
				Category:           req.PackageCategory,
				BookingDate:        now,
				BookingTime:        now.Format("15:04"),
			},
		})
		if priceErr != nil {
			switch {
			case errors.Is(priceErr, service.ErrWeightExceeded):
				fail(c, http.StatusUnprocessableEntity, "parcel_too_large", "This package is heavier than the route allows.")
			case errors.Is(priceErr, service.ErrCategoryNotAllowed):
				fail(c, http.StatusUnprocessableEntity, "item_restricted", "This route does not accept that item type.")
			case errors.Is(priceErr, service.ErrDailyCapacityReached):
				fail(c, http.StatusConflict, "daily_capacity_full", "This route has reached its capacity for today. Try again tomorrow.")
			case errors.Is(priceErr, service.ErrInstantIntracityOnly):
				fail(c, http.StatusUnprocessableEntity, "instant_intracity_only", "Instant is only available when pickup and destination are in the same city.")
			case errors.Is(priceErr, service.ErrAfterCutoff):
				fail(c, http.StatusUnprocessableEntity, "same_day_cutoff", "Same-day booking is closed after the standard cutoff. Choose standard or book for tomorrow.")
			case errors.Is(priceErr, service.ErrServiceUnavailable):
				fail(c, http.StatusUnprocessableEntity, "service_option_unavailable", "This route does not offer that speed.")
			default:
				fail(c, http.StatusUnprocessableEntity, "missing_rate", "This zone route has no usable price.")
			}
			return
		}
		priceBreakdown = price
		priceVersionUsed = price.PriceVersionUsed
		failedDeliveryFeeMinor = price.FailedDeliveryFee
		if encoded, encodeErr := json.Marshal(price); encodeErr == nil {
			priceBreakdownJSON = encoded
		}
		deliveryPriceMinor = price.Total
		priceIsEstimate = false
		originGeoZoneID = selectedRoute.FromGeoZoneID
		destinationGeoZoneID = selectedRoute.ToGeoZoneID
		if serviceMode == "dropoff" {
			pickupInstructions = "Drop the package at the provider's terminal."
			dropoffBranchID = selectedRoute.DropoffBranchID
			if selectedRoute.DropoffBranchName != nil {
				pickupInstructions = "Drop off at " + *selectedRoute.DropoffBranchName
				if selectedRoute.DropoffBranchAddress != nil && *selectedRoute.DropoffBranchAddress != "" {
					pickupInstructions += ", " + *selectedRoute.DropoffBranchAddress
					dropoffBranchAddress = *selectedRoute.DropoffBranchAddress
				}
			}
			if facilityRaw := strings.TrimSpace(req.FacilityID); facilityRaw != "" {
				facilityID, parseErr := uuid.Parse(facilityRaw)
				if parseErr != nil {
					fail(c, http.StatusUnprocessableEntity, "invalid_facility", "Choose a drop-off facility offered by this provider.")
					return
				}
				facility, facilityErr := a.svc.Q.GetBranch(c.Request.Context(), db.GetBranchParams{
					ID: facilityID, CompanyID: page.CompanyID,
				})
				if facilityErr != nil || facility.Status != "active" {
					fail(c, http.StatusUnprocessableEntity, "invalid_facility", "That drop-off facility does not belong to this provider.")
					return
				}
				validFacility := selectedRoute.DropoffBranchID != nil && *selectedRoute.DropoffBranchID == facility.ID
				if !validFacility && selectedRoute.FromGeoZoneID != nil {
					var inside bool
					checkErr := a.svc.DB.QueryRow(c.Request.Context(), `
						WITH RECURSIVE origin_ancestors AS (
							SELECT id FROM geo_zones WHERE id = $1
							UNION ALL
							SELECT g.parent_id FROM geo_zones g
							JOIN origin_ancestors a ON g.id = a.id WHERE g.parent_id IS NOT NULL
						)
						SELECT EXISTS (
							SELECT 1 FROM origin_ancestors WHERE id = $2
						)`, *selectedRoute.FromGeoZoneID, facility.GeoZoneID).Scan(&inside)
					validFacility = checkErr == nil && inside
				}
				if !validFacility {
					fail(c, http.StatusUnprocessableEntity, "invalid_facility", "That drop-off facility is not in your pickup area for this provider.")
					return
				}
				dropoffBranchID = &facility.ID
				dropoffBranchAddress = facility.Address
				pickupInstructions = "Drop off at " + facility.Name + ", " + facility.Address
			}
		} else {
			pickupInstructions = "The provider picks the package up from the sender."
		}
		if strings.TrimSpace(req.PickupAddress) == "" {
			req.PickupAddress = selectedRoute.FromZoneName + ", " + selectedRoute.FromLga + ", " + selectedRoute.FromState
		}
		if strings.TrimSpace(req.DropoffAddress) == "" {
			req.DropoffAddress = selectedRoute.ToZoneName + ", " + selectedRoute.ToLga + ", " + selectedRoute.ToState
		}
	} else if req.SelectedRouteID != nil && strings.TrimSpace(*req.SelectedRouteID) != "" {
		parsedID, parseErr := uuid.Parse(strings.TrimSpace(*req.SelectedRouteID))
		if parseErr != nil {
			fail(c, http.StatusBadRequest, "invalid_route", "Choose a route offered by this provider.")
			return
		}
		selectedRoute, routeErr := a.svc.Q.GetPublicBookingRoute(c.Request.Context(), db.GetPublicBookingRouteParams{
			CompanyID: page.CompanyID,
			ID:        parsedID,
		})
		if routeErr != nil {
			if routeErr == pgx.ErrNoRows {
				fail(c, http.StatusBadRequest, "invalid_route", "That route is no longer available.")
				return
			}
			a.handleServiceError(c, routeErr)
			return
		}
		routeID = &parsedID
		req.PickupAddress = selectedRoute.OriginCity + ", " + selectedRoute.OriginState
		req.DropoffAddress = selectedRoute.DestinationCity + ", " + selectedRoute.DestinationState
		req.PickupLatitude, req.PickupLongitude = nil, nil
		req.DropoffLatitude, req.DropoffLongitude = nil, nil
		distanceKM = numericToFloat64(selectedRoute.DistanceKm)
		var pricePerKm pgtype.Int8
		switch deliverySpeed {
		case "standard":
			pricePerKm = selectedRoute.StandardPricePerKmMinor
		case "express":
			pricePerKm = selectedRoute.ExpressPricePerKmMinor
		case "same_day":
			pricePerKm = selectedRoute.SameDayPricePerKmMinor
		}
		if !pricePerKm.Valid {
			fail(c, http.StatusBadRequest, "service_unavailable", "That delivery speed is not offered on this route.")
			return
		}
		rate, rateErr := service.CalculateIntercityRate(service.IntercityRateInput{
			DistanceKm:         distanceKM,
			PerKmMinor:         pricePerKm.Int64,
			MinimumChargeMinor: selectedRoute.MinimumChargeMinor,
		})
		if rateErr != nil {
			fail(c, http.StatusUnprocessableEntity, "missing_rate", "This route has no usable price. Choose another route.")
			return
		}
		deliveryPriceMinor = rate.TotalMinor
		priceIsEstimate = selectedRoute.PriceIsEstimate
	} else if !validCoordinatePair(req.PickupLatitude, req.PickupLongitude) ||
		!validCoordinatePair(req.DropoffLatitude, req.DropoffLongitude) {
		fail(c, http.StatusBadRequest, "locations_not_verified", "Choose pickup and drop-off locations from the map suggestions.")
		return
	}

	if strings.TrimSpace(req.PickupAddress) == "" || strings.TrimSpace(req.DropoffAddress) == "" {
		fail(c, http.StatusBadRequest, "invalid_address", "Choose pickup and drop-off addresses.")
		return
	}

	// Multi-leg routes let the customer choose doorstep delivery or collection
	// at the final leg's pickup point. Single-leg routes keep the old flow.
	finalDeliveryMode := ""
	var pickupPointSnapshotJSON []byte
	if selectedZoneRouteID != nil {
		multi, _, point, infoErr := a.routeMultiLegInfo(c.Request.Context(), page.CompanyID, *selectedZoneRouteID)
		if infoErr != nil {
			a.handleServiceError(c, infoErr)
			return
		}
		if multi {
			mode := strings.TrimSpace(req.FinalDeliveryMode)
			if mode == "" {
				mode = "doorstep"
			}
			if mode == "pickup_point" {
				if point == nil {
					fail(c, http.StatusUnprocessableEntity, "collection_point_unavailable", "This route has no collection point. Choose doorstep delivery.")
					return
				}
				raw, _ := json.Marshal(point)
				pickupPointSnapshotJSON = raw
				req.DropoffAddress = point.Address
				req.DropoffLatitude, req.DropoffLongitude = nil, nil
			}
			finalDeliveryMode = mode
		}
	}
	if strings.TrimSpace(req.FinalDeliveryMode) == "pickup_point" && finalDeliveryMode != "pickup_point" {
		fail(c, http.StatusUnprocessableEntity, "collection_point_unavailable", "Collection is only available on routes with a pickup point.")
		return
	}

	photoURL := strings.TrimSpace(req.PackagePhotoURL)
	if req.PackagePhotoFileID != "" {
		fileID, parseErr := uuid.Parse(req.PackagePhotoFileID)
		if parseErr != nil || a.svc.Files == nil {
			fail(c, http.StatusBadRequest, "invalid_package_photo", "Upload the package photo using the booking page photo picker.")
			return
		}
		file, fileErr := a.svc.Files.Get(c.Request.Context(), fileID)
		if fileErr != nil || file.CompanyID == nil || *file.CompanyID != page.CompanyID ||
			file.Kind != storage.KindPackagePhoto || file.Status != files.StatusUploaded {
			fail(c, http.StatusBadRequest, "invalid_package_photo", "Upload the package photo using the booking page photo picker.")
			return
		}
		photoURL = file.PublicURL
	} else if photoURL != "" && (a.svc.Files == nil || !a.svc.Files.AcceptsUploadURL(photoURL)) {
		fail(c, http.StatusBadRequest, "invalid_package_photo", "Upload the package photo using the booking page photo picker.")
		return
	}

	trackingCode, _, err := auth.GenerateOpaqueToken()
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	trackingCode = "TRK-" + strings.ToUpper(trackingCode[:12])

	// A signed-in customer account owns the booking immediately. When the
	// platform does not require an account, a guest can still book and keep the
	// public tracking link.
	customer, signedIn := currentUser(c)
	var customerID *uuid.UUID
	if signedIn {
		customerID = &customer.ID
	} else if a.customerBookingAccountRequired(c.Request.Context()) {
		fail(c, http.StatusUnauthorized, "sign_in_required", "Create an account or sign in to complete this booking.")
		return
	}

	delivery, err := a.svc.Q.CreatePublicBookingDelivery(c.Request.Context(), db.CreatePublicBookingDeliveryParams{
		CompanyID:              page.CompanyID,
		SenderName:             strings.TrimSpace(req.SenderName),
		SenderPhone:            strings.TrimSpace(req.SenderPhone),
		ReceiverName:           strings.TrimSpace(req.ReceiverName),
		ReceiverPhone:          strings.TrimSpace(req.ReceiverPhone),
		PickupAddress:          strings.TrimSpace(req.PickupAddress),
		DropoffAddress:         strings.TrimSpace(req.DropoffAddress),
		ItemDescription:        req.PackageCategory,
		DeclaredValueMinor:     req.DeclaredValueMinor,
		DeliveryPriceMinor:     deliveryPriceMinor,
		PackageCategory:        req.PackageCategory,
		WeightKg:               float64ToNumeric(req.WeightKg),
		AdditionalInstructions: strings.TrimSpace(req.AdditionalInstructions),
		PackagePhotoUrl:        photoURL,
		PickupLatitude:         optionalNumeric(req.PickupLatitude),
		PickupLongitude:        optionalNumeric(req.PickupLongitude),
		DropoffLatitude:        optionalNumeric(req.DropoffLatitude),
		DropoffLongitude:       optionalNumeric(req.DropoffLongitude),
		SelectedRouteID:        routeID,
		PriceIsEstimate:        priceIsEstimate,
		DeliverySpeed:          deliverySpeed,
		DistanceKm:             float64ToNumeric(distanceKM),
		CustomerID:             customerID,
		TrackingCode:           &trackingCode,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			fail(c, http.StatusBadRequest, "invalid_route", "That route is no longer available.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	// Every booking, whether the price is confirmed or estimated, waits for
	// the provider to accept before the customer can pay.
	requestStatus := "pending"
	responseSeconds := int(a.cfg.ProviderResponseTTL.Seconds())
	paymentSeconds := 0
	_, err = a.svc.DB.Exec(c.Request.Context(), `
		UPDATE deliveries
		SET original_price_minor = $2,
		    provider_amount_minor = $2,
		    request_status = $3,
		    price_is_estimate = $4,
		    provider_response_deadline = CASE WHEN $5::int > 0 THEN now() + ($5::int || ' seconds')::interval ELSE NULL END,
		    payment_deadline = CASE WHEN $6::int > 0 THEN now() + ($6::int || ' seconds')::interval ELSE NULL END,
		    payment_status = 'unpaid',
		    origin_geo_zone_id = $7,
		    destination_geo_zone_id = $8,
		    price_breakdown = $9::jsonb,
		    price_version_used = $10,
		    failed_delivery_fee_minor = $11,
		    updated_at = now()
		WHERE id = $1`, delivery.ID, delivery.DeliveryPriceMinor, requestStatus, delivery.PriceIsEstimate,
		responseSeconds, paymentSeconds, originGeoZoneID, destinationGeoZoneID,
		string(priceBreakdownJSON), priceVersionUsed, failedDeliveryFeeMinor)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	if _, err := a.svc.DB.Exec(c.Request.Context(), `
		UPDATE deliveries
		SET service_option_id = $2,
		    service_speed = NULLIF($3, ''),
		    service_delivery_hours = $4,
		    service_cutoff_time = NULLIF($5, ''),
		    service_mode = $6,
		    pickup_instructions = NULLIF($7, ''),
		    dropoff_branch_id = $8,
		    dropoff_branch_address = NULLIF($9, ''),
		    updated_at = now()
		WHERE id = $1`, delivery.ID, serviceOptionID, serviceSpeed, serviceDeliveryHours,
		serviceCutoff, serviceMode, pickupInstructions, dropoffBranchID, dropoffBranchAddress); err != nil {
		a.handleServiceError(c, err)
		return
	}
	// Freeze the route legs (or one self leg for a normal route) on the
	// booking. Later route or partner edits never change this shipment.
	if snapErr := pgx.BeginFunc(c.Request.Context(), a.svc.DB, func(tx pgx.Tx) error {
		return a.snapshotDeliveryLegs(c.Request.Context(), tx, page.CompanyID, delivery.ID, selectedZoneRouteID, page.PublicName, delivery.Status, finalDeliveryMode, pickupPointSnapshotJSON)
	}); snapErr != nil {
		a.log.Warn("could not snapshot delivery legs", "error", snapErr, "delivery_id", delivery.ID)
	}
	a.svc.Audit(c.Request.Context(), service.AuditEntry{
		CompanyID:  &page.CompanyID,
		Action:     "company.booking_requested",
		EntityType: "delivery",
		EntityID:   &delivery.ID,
		Metadata:   map[string]any{"source": "booking_page"},
		IP:         c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
	})
	if signedIn {
		a.notifyBookingCreated(c.Request.Context(), customer.ID, customer.Email, stringValue(customer.Phone), customer.FullName, page.PublicName, delivery, page.Currency)
	}
	a.notifyProviderBookingRequest(c.Request.Context(), page.BusinessEmail, page.PublicName, delivery, page.Currency)
	booking := gin.H{
		"reference":              delivery.ID,
		"status":                 delivery.Status,
		"request_status":         requestStatus,
		"payment_deadline":       deliveryPaymentDeadline(requestStatus, paymentSeconds),
		"delivery_price_minor":   delivery.DeliveryPriceMinor,
		"price_is_estimate":      delivery.PriceIsEstimate,
		"customer_linked":        delivery.CustomerID != nil,
		"delivery_speed":         deliverySpeed,
		"service_speed":          serviceSpeed,
		"service_delivery_hours": serviceDeliveryHours,
		"service_mode":           serviceMode,
		"pickup_instructions":    pickupInstructions,
		"dropoff_branch_address": dropoffBranchAddress,
	}
	if finalDeliveryMode != "" {
		booking["is_multi_leg"] = true
		booking["final_delivery_mode"] = finalDeliveryMode
	}
	if len(pickupPointSnapshotJSON) > 0 {
		var point any
		if json.Unmarshal(pickupPointSnapshotJSON, &point) == nil {
			booking["pickup_point"] = point
		}
	}
	if priceBreakdown.Total > 0 || priceVersionUsed != "" {
		booking["price_breakdown"] = priceBreakdown
		booking["failed_delivery_fee"] = failedDeliveryFeeMinor
	}
	if delivery.TrackingCode != nil {
		booking["tracking_code"] = *delivery.TrackingCode
		booking["tracking_url"] = strings.TrimRight(a.cfg.AppURL, "/") + "/track/" + *delivery.TrackingCode
	}
	c.JSON(http.StatusCreated, gin.H{"booking": booking})
}

func validCoordinatePair(latitude, longitude *float64) bool {
	return latitude != nil && longitude != nil &&
		*latitude >= -90 && *latitude <= 90 &&
		*longitude >= -180 && *longitude <= 180
}

func optionalUUID(value string) *uuid.UUID {
	parsed, err := uuid.Parse(strings.TrimSpace(value))
	if err != nil {
		return nil
	}
	return &parsed
}

func deliveryPaymentDeadline(requestStatus string, paymentSeconds int) *time.Time {
	if requestStatus != requestAwaitingPay || paymentSeconds <= 0 {
		return nil
	}
	deadline := time.Now().Add(time.Duration(paymentSeconds) * time.Second)
	return &deadline
}

func optionalNumeric(value *float64) pgtype.Numeric {
	if value == nil {
		return pgtype.Numeric{}
	}
	return float64ToNumeric(*value)
}
