package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	db "github.com/bol-platform/backend/internal/db/sqlc"
	"github.com/bol-platform/backend/internal/service"
)

func providerZoneDTO(row db.ListCompanyServiceZonesRow) gin.H {
	return gin.H{
		"id":             row.ID,
		"name":           row.Name,
		"geo_zone_id":    row.GeoZoneID,
		"state":          row.GeoState,
		"lga":            row.GeoLga,
		"geo_name":       row.GeoName,
		"parent_zone_id": row.ParentZoneID,
		"created_at":     row.CreatedAt,
		"updated_at":     row.UpdatedAt,
	}
}

func providerZoneRouteDTO(row db.ListCompanyZoneRoutesRow) gin.H {
	return gin.H{
		"id":                          row.ID,
		"from_zone_id":                row.FromZoneID,
		"from_zone_name":              row.FromZoneName,
		"from_state":                  row.FromState,
		"from_lga":                    row.FromLga,
		"to_zone_id":                  row.ToZoneID,
		"to_zone_name":                row.ToZoneName,
		"to_state":                    row.ToState,
		"to_lga":                      row.ToLga,
		"price_minor":                 row.PriceMinor,
		"included_weight_kg":          numericToFloat64(row.IncludedWeightKg),
		"additional_weight_fee_minor": row.AdditionalWeightFeeMinor,
		"pickup_available":            row.PickupAvailable,
		"dropoff_available":           row.DropoffAvailable,
		"estimated_pickup_hours":      numericPointer(row.EstimatedPickupHours),
		"estimated_delivery_hours":    numericPointer(row.EstimatedDeliveryHours),
		"dropoff_branch_id":           row.DropoffBranchID,
		"dropoff_branch_name":         row.DropoffBranchName,
		"dropoff_branch_address":      row.DropoffBranchAddress,
		"max_weight_kg":               numericPointer(row.MaxWeightKg),
		"max_length_cm":               numericPointer(row.MaxLengthCm),
		"max_width_cm":                numericPointer(row.MaxWidthCm),
		"max_height_cm":               numericPointer(row.MaxHeightCm),
		"restricted_items":            nonNilStrings(row.RestrictedItems),
		"capacity_per_day":            row.CapacityPerDay,
		"status":                      row.Status,
		"created_at":                  row.CreatedAt,
		"updated_at":                  row.UpdatedAt,
	}
}

func (a *API) listGeoStates(c *gin.Context) {
	states, err := a.svc.Q.ListGeoStates(c.Request.Context())
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"states": nonNilStrings(states)})
}

func (a *API) listGeoLgas(c *gin.Context) {
	state := strings.TrimSpace(c.Query("state"))
	if state == "" {
		fail(c, http.StatusBadRequest, "invalid_state", "Choose a state.")
		return
	}
	lgas, err := a.svc.Q.ListGeoLgas(c.Request.Context(), state)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"state": state, "lgas": nonNilStrings(lgas)})
}

func (a *API) listGeoZones(c *gin.Context) {
	params := db.ListGeoZonesParams{}
	if state := strings.TrimSpace(c.Query("state")); state != "" {
		params.State = &state
	}
	if lga := strings.TrimSpace(c.Query("lga")); lga != "" {
		params.Lga = &lga
	}
	rows, err := a.svc.Q.ListGeoZones(c.Request.Context(), params)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	zones := make([]gin.H, 0, len(rows))
	for _, row := range rows {
		zones = append(zones, gin.H{
			"id": row.ID, "state": row.State, "lga": row.Lga, "name": row.Name,
			"parent_id": row.ParentID,
		})
	}
	c.JSON(http.StatusOK, gin.H{"zones": zones})
}

func (a *API) listReachableZones(c *gin.Context) {
	originID, err := uuid.Parse(c.Query("origin_zone_id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_zone", "Choose a pickup or drop-off zone.")
		return
	}
	serviceMode := strings.TrimSpace(c.Query("service_mode"))
	if serviceMode == "" {
		serviceMode = "pickup"
	}
	if serviceMode != "pickup" && serviceMode != "dropoff" {
		fail(c, http.StatusBadRequest, "invalid_service_mode", "Choose pickup or drop-off.")
		return
	}
	rows, err := a.svc.Q.ListReachableDestinationZones(c.Request.Context(), db.ListReachableDestinationZonesParams{
		ServiceMode:  serviceMode,
		OriginZoneID: originID,
	})
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	zones := make([]gin.H, 0, len(rows))
	for _, row := range rows {
		zones = append(zones, gin.H{"id": row.ID, "state": row.State, "lga": row.Lga, "name": row.Name, "parent_id": row.ParentID})
	}
	c.JSON(http.StatusOK, gin.H{"zones": zones})
}

// listDropoffDestinationZones returns the destination zones a customer can
// reach by dropping a parcel at a provider hub, regardless of where they live.
func (a *API) listDropoffDestinationZones(c *gin.Context) {
	rows, err := a.svc.Q.ListDropoffDestinationZones(c.Request.Context())
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	zones := make([]gin.H, 0, len(rows))
	for _, row := range rows {
		zones = append(zones, gin.H{"id": row.ID, "state": row.State, "lga": row.Lga, "name": row.Name, "parent_id": row.ParentID})
	}
	c.JSON(http.StatusOK, gin.H{"zones": zones})
}

func (a *API) listProviderServiceZones(c *gin.Context) {
	tenant, _ := currentTenant(c)
	rows, err := a.svc.Q.ListCompanyServiceZones(c.Request.Context(), tenant.CompanyID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	zones := make([]gin.H, 0, len(rows))
	for _, row := range rows {
		zones = append(zones, providerZoneDTO(row))
	}
	c.JSON(http.StatusOK, gin.H{"zones": zones})
}

func (a *API) createProviderServiceZone(c *gin.Context) {
	tenant, _ := currentTenant(c)
	var req struct {
		GeoZoneID    string  `json:"geo_zone_id" binding:"required,uuid"`
		ParentZoneID *string `json:"parent_zone_id"`
		AreaName     string  `json:"area_name" binding:"omitempty,max=120"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_service_zone", "Choose a state, LGA or area for this zone.")
		return
	}
	geoZoneID, err := uuid.Parse(req.GeoZoneID)
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_service_zone", "Choose a valid state and LGA.")
		return
	}
	if areaName := strings.TrimSpace(req.AreaName); areaName != "" {
		areaID, areaErr := a.resolveAreaZone(c, geoZoneID, areaName)
		if areaErr != nil {
			return
		}
		geoZoneID = areaID
	}
	var parentID *uuid.UUID
	if req.ParentZoneID != nil && strings.TrimSpace(*req.ParentZoneID) != "" {
		parsed, parseErr := uuid.Parse(strings.TrimSpace(*req.ParentZoneID))
		if parseErr != nil {
			fail(c, http.StatusBadRequest, "invalid_parent_zone", "Choose a valid parent zone.")
			return
		}
		parentID = &parsed
	}
	zone, err := a.svc.Q.CreateCompanyServiceZone(c.Request.Context(), db.CreateCompanyServiceZoneParams{
		CompanyID:    tenant.CompanyID,
		GeoZoneID:    geoZoneID,
		ParentZoneID: parentID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			fail(c, http.StatusUnprocessableEntity, "invalid_service_zone", "That state or LGA is not available.")
			return
		}
		if isUniqueViolation(err) {
			fail(c, http.StatusConflict, "service_zone_exists", "You already cover that LGA.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"zone": gin.H{
		"id": zone.ID, "name": zone.Name, "geo_zone_id": zone.GeoZoneID,
		"parent_zone_id": zone.ParentZoneID, "state": zone.State, "lga": zone.Lga,
		"created_at": zone.CreatedAt, "updated_at": zone.UpdatedAt,
	}})
}

// resolveAreaZone finds or seeds the shared neighbourhood catalogue row under
// an LGA. The first provider to use a name creates it for everyone.
func (a *API) resolveAreaZone(c *gin.Context, lgaID uuid.UUID, name string) (uuid.UUID, error) {
	ctx := c.Request.Context()
	lga, err := a.svc.Q.GetGeoZone(ctx, lgaID)
	if err == pgx.ErrNoRows {
		fail(c, http.StatusUnprocessableEntity, "invalid_service_zone", "That LGA is not available.")
		return uuid.Nil, err
	}
	if err != nil {
		a.handleServiceError(c, err)
		return uuid.Nil, err
	}
	if lga.ParentID != nil {
		fail(c, http.StatusUnprocessableEntity, "invalid_service_zone", "Areas can only be added under an LGA.")
		return uuid.Nil, pgx.ErrNoRows
	}
	area, err := a.svc.Q.GetGeoAreaZoneByName(ctx, db.GetGeoAreaZoneByNameParams{ParentID: &lgaID, Name: name})
	if err == pgx.ErrNoRows {
		area, err = a.svc.Q.CreateGeoAreaZone(ctx, db.CreateGeoAreaZoneParams{Name: name, ParentID: lgaID})
		if isUniqueViolation(err) {
			area, err = a.svc.Q.GetGeoAreaZoneByName(ctx, db.GetGeoAreaZoneByNameParams{ParentID: &lgaID, Name: name})
		}
	}
	if err != nil {
		a.handleServiceError(c, err)
		return uuid.Nil, err
	}
	return area.ID, nil
}

func (a *API) listZoneRouteBranches(c *gin.Context) {
	tenant, _ := currentTenant(c)
	rows, err := a.svc.Q.ListCompanyActiveBranches(c.Request.Context(), tenant.CompanyID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	branches := make([]gin.H, 0, len(rows))
	for _, row := range rows {
		branches = append(branches, gin.H{
			"id": row.ID, "name": row.Name, "address": row.Address, "city": row.City, "state": row.State,
		})
	}
	c.JSON(http.StatusOK, gin.H{"branches": branches})
}

func (a *API) deleteProviderServiceZone(c *gin.Context) {
	tenant, _ := currentTenant(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_service_zone", "That zone id is invalid.")
		return
	}
	if err := a.svc.Q.DeleteCompanyServiceZone(c.Request.Context(), db.DeleteCompanyServiceZoneParams{
		CompanyID: tenant.CompanyID, ID: id,
	}); err != nil {
		a.handleServiceError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (a *API) listProviderZoneRoutes(c *gin.Context) {
	tenant, _ := currentTenant(c)
	rows, err := a.svc.Q.ListCompanyZoneRoutes(c.Request.Context(), tenant.CompanyID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	options, err := a.svc.Q.ListCompanyRouteServiceOptions(c.Request.Context(), tenant.CompanyID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	byRoute := make(map[uuid.UUID][]gin.H)
	for _, option := range options {
		byRoute[option.RouteID] = append(byRoute[option.RouteID], routeServiceOptionDTO(option))
	}
	routes := make([]gin.H, 0, len(rows))
	for _, row := range rows {
		dto := providerZoneRouteDTO(row)
		dto["service_options"] = byRoute[row.ID]
		routes = append(routes, dto)
	}
	c.JSON(http.StatusOK, gin.H{"routes": routes})
}

type providerServiceOptionInput struct {
	Speed          string   `json:"speed" binding:"required,oneof=instant same_day standard"`
	PriceMinor     int64    `json:"price_minor" binding:"gte=0"`
	SurchargeType  string   `json:"surcharge_type" binding:"omitempty,oneof=flat percent"`
	SurchargeValue *float64 `json:"surcharge_value" binding:"omitempty,gte=0"`
	DeliveryHours  *float64 `json:"delivery_hours" binding:"omitempty,gte=0,lte=2160"`
	CutoffTime     string   `json:"cutoff_time" binding:"omitempty,max=5"`
	Status         string   `json:"status" binding:"omitempty,oneof=active inactive"`
}

type providerZoneRouteInput struct {
	FromZoneID               string                       `json:"from_zone_id" binding:"required,uuid"`
	ToZoneID                 string                       `json:"to_zone_id" binding:"required,uuid"`
	PriceMinor               int64                        `json:"price_minor" binding:"gt=0"`
	IncludedWeightKg         float64                      `json:"included_weight_kg" binding:"gte=0,lte=500"`
	AdditionalWeightFeeMinor int64                        `json:"additional_weight_fee_minor" binding:"gte=0"`
	PickupAvailable          *bool                        `json:"pickup_available"`
	DropoffAvailable         *bool                        `json:"dropoff_available"`
	EstimatedPickupHours     *float64                     `json:"estimated_pickup_hours" binding:"omitempty,gte=0,lte=720"`
	EstimatedDeliveryHours   *float64                     `json:"estimated_delivery_hours" binding:"omitempty,gte=0,lte=2160"`
	DropoffBranchID          *string                      `json:"dropoff_branch_id"`
	Status                   string                       `json:"status" binding:"omitempty,oneof=active inactive"`
	MaxWeightKg              *float64                     `json:"max_weight_kg" binding:"omitempty,gte=0,lte=500"`
	MaxLengthCm              *float64                     `json:"max_length_cm" binding:"omitempty,gte=0,lte=300"`
	MaxWidthCm               *float64                     `json:"max_width_cm" binding:"omitempty,gte=0,lte=300"`
	MaxHeightCm              *float64                     `json:"max_height_cm" binding:"omitempty,gte=0,lte=300"`
	RestrictedItems          []string                     `json:"restricted_items"`
	CapacityPerDay           int32                        `json:"capacity_per_day" binding:"gte=0"`
	PickupFeeMinor           int64                        `json:"pickup_fee_minor" binding:"gte=0"`
	HubDropoffDiscountMinor  int64                        `json:"hub_dropoff_discount_minor" binding:"gte=0"`
	SizeTiers                []service.SizeTier           `json:"size_tiers"`
	VolumetricWeightEnabled  bool                         `json:"volumetric_weight_enabled"`
	DistanceKm               *float64                     `json:"distance_km" binding:"omitempty,gte=0,lte=100000"`
	PickupWindowUnit         string                       `json:"pickup_window_unit" binding:"omitempty,oneof=hours days business_days"`
	DeliveryWindowUnit       string                       `json:"delivery_window_unit" binding:"omitempty,oneof=hours days business_days"`
	CodFeeType               string                       `json:"cod_fee_type" binding:"omitempty,oneof=flat percent"`
	CodFeeMinor              int64                        `json:"cod_fee_minor" binding:"gte=0"`
	CodFeePercent            float64                      `json:"cod_fee_percent" binding:"omitempty,gte=0,lte=100"`
	ReturnFeeMinor           int64                        `json:"return_fee_minor" binding:"gte=0"`
	EffectiveFrom            *string                      `json:"effective_from"`
	ServiceOptions           []providerServiceOptionInput `json:"service_options"`
}

// routePricingArgs normalises optional pricing controls and marshals size tiers
// for the database. Empty or missing values keep the legacy defaults.
func (r providerZoneRouteInput) routePricingArgs() (sizeTiers []byte, pickupUnit, deliveryUnit, codType string, effectiveFrom *time.Time, err error) {
	for _, tier := range r.SizeTiers {
		if strings.TrimSpace(tier.Label) == "" {
			return nil, "", "", "", nil, errors.New("size tier labels are required")
		}
		if tier.ExtraChargeMinor < 0 {
			return nil, "", "", "", nil, errors.New("size tier charges must be zero or more")
		}
		for _, dim := range []*float64{tier.MaxLengthCM, tier.MaxWidthCM, tier.MaxHeightCM} {
			if dim != nil && *dim <= 0 {
				return nil, "", "", "", nil, errors.New("size tier dimensions must be positive")
			}
		}
	}
	if len(r.SizeTiers) == 0 {
		sizeTiers = []byte("[]")
	} else {
		sizeTiers, err = json.Marshal(r.SizeTiers)
		if err != nil {
			return nil, "", "", "", nil, err
		}
	}
	pickupUnit = r.PickupWindowUnit
	if pickupUnit == "" {
		pickupUnit = "hours"
	}
	deliveryUnit = r.DeliveryWindowUnit
	if deliveryUnit == "" {
		deliveryUnit = "hours"
	}
	codType = r.CodFeeType
	if codType == "" {
		codType = "flat"
	}
	if r.EffectiveFrom != nil && strings.TrimSpace(*r.EffectiveFrom) != "" {
		raw := strings.TrimSpace(*r.EffectiveFrom)
		for _, layout := range []string{time.RFC3339, "2006-01-02"} {
			if parsed, parseErr := time.Parse(layout, raw); parseErr == nil {
				effectiveFrom = &parsed
				break
			}
		}
		if effectiveFrom == nil {
			return nil, "", "", "", nil, errors.New("effective date must be a valid date")
		}
	}
	return sizeTiers, pickupUnit, deliveryUnit, codType, effectiveFrom, nil
}

func (r providerZoneRouteInput) dropoffBranchID() (*uuid.UUID, bool) {
	if r.DropoffBranchID == nil || strings.TrimSpace(*r.DropoffBranchID) == "" {
		return nil, true
	}
	parsed, err := uuid.Parse(strings.TrimSpace(*r.DropoffBranchID))
	if err != nil {
		return nil, false
	}
	return &parsed, true
}

// pickupFlag defaults to true so routes keep a working pickup option when the
// caller does not send the flag.
func (r providerZoneRouteInput) pickupFlag() bool {
	return r.PickupAvailable == nil || *r.PickupAvailable
}

func (r providerZoneRouteInput) dropoffFlag() bool {
	return r.DropoffAvailable == nil || *r.DropoffAvailable
}

func (a *API) createProviderZoneRoute(c *gin.Context) {
	tenant, _ := currentTenant(c)
	var req providerZoneRouteInput
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_zone_route", "Choose both zones and enter valid prices.")
		return
	}
	fromID, errFrom := uuid.Parse(req.FromZoneID)
	toID, errTo := uuid.Parse(req.ToZoneID)
	if errFrom != nil || errTo != nil {
		fail(c, http.StatusBadRequest, "invalid_zone_route", "Choose valid zones for this route.")
		return
	}
	if req.Status == "" {
		req.Status = "active"
	}
	branchID, branchOK := req.dropoffBranchID()
	if !branchOK {
		fail(c, http.StatusBadRequest, "invalid_zone_route", "Choose a valid drop-off hub.")
		return
	}
	sizeTiers, pickupUnit, deliveryUnit, codType, effectiveFrom, pricingErr := req.routePricingArgs()
	if pricingErr != nil {
		fail(c, http.StatusBadRequest, "invalid_zone_route", "Check the pricing options: "+pricingErr.Error()+".")
		return
	}
	ctx := c.Request.Context()
	var route db.PricingZoneRate
	var savedOptions []db.RouteServiceOption
	err := pgx.BeginFunc(ctx, a.svc.DB, func(tx pgx.Tx) error {
		q := a.svc.Q.WithTx(tx)
		created, err := q.CreateCompanyZoneRoute(ctx, db.CreateCompanyZoneRouteParams{
			CompanyID:                tenant.CompanyID,
			FromZoneID:               fromID,
			ToZoneID:                 toID,
			PriceMinor:               req.PriceMinor,
			IncludedWeightKg:         float64ToNumeric(req.IncludedWeightKg),
			AdditionalWeightFeeMinor: req.AdditionalWeightFeeMinor,
			Status:                   req.Status,
			PickupAvailable:          req.pickupFlag(),
			DropoffAvailable:         req.dropoffFlag(),
			EstimatedPickupHours:     optionalNumeric(req.EstimatedPickupHours),
			EstimatedDeliveryHours:   optionalNumeric(req.EstimatedDeliveryHours),
			DropoffBranchID:          branchID,
			MaxWeightKg:              optionalNumeric(req.MaxWeightKg),
			MaxLengthCm:              optionalNumeric(req.MaxLengthCm),
			MaxWidthCm:               optionalNumeric(req.MaxWidthCm),
			MaxHeightCm:              optionalNumeric(req.MaxHeightCm),
			RestrictedItems:          nonNilStrings(req.RestrictedItems),
			CapacityPerDay:           req.CapacityPerDay,
			PickupFeeMinor:           req.PickupFeeMinor,
			HubDropoffDiscountMinor:  req.HubDropoffDiscountMinor,
			SizeTiers:                sizeTiers,
			VolumetricWeightEnabled:  req.VolumetricWeightEnabled,
			DistanceKm:               optionalNumeric(req.DistanceKm),
			PickupWindowUnit:         pickupUnit,
			DeliveryWindowUnit:       deliveryUnit,
			CodFeeType:               codType,
			CodFeeMinor:              req.CodFeeMinor,
			CodFeePercent:            float64ToNumeric(req.CodFeePercent),
			ReturnFeeMinor:           req.ReturnFeeMinor,
			EffectiveFrom:            effectiveFrom,
		})
		if err != nil {
			return err
		}
		route = created
		savedOptions, err = a.saveRouteServiceOptions(ctx, q, tenant.CompanyID, route.ID, fromID, toID,
			req.PriceMinor, req.EstimatedDeliveryHours, req.ServiceOptions)
		return err
	})
	if err != nil {
		switch {
		case errors.Is(err, errInstantIntercity):
			fail(c, http.StatusUnprocessableEntity, "instant_intracity_only", "Instant is only available when pickup and destination are in the same city.")
			return
		case errors.Is(err, errInvalidCutoff):
			fail(c, http.StatusBadRequest, "invalid_cutoff", "Enter cutoffs in 24-hour time, such as 12:00.")
			return
		}
		if err == pgx.ErrNoRows {
			fail(c, http.StatusUnprocessableEntity, "invalid_zone_route", "Both zones and the drop-off branch must belong to your company.")
			return
		}
		if isUniqueViolation(err) {
			fail(c, http.StatusConflict, "zone_route_exists", "A route already exists in that direction.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"route": routeDTOWithOptions(route, savedOptions)})
}

func (a *API) updateProviderZoneRoute(c *gin.Context) {
	tenant, _ := currentTenant(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_zone_route", "That route id is invalid.")
		return
	}
	var req providerZoneRouteInput
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_zone_route", "Choose both zones and enter valid prices.")
		return
	}
	fromID, errFrom := uuid.Parse(req.FromZoneID)
	toID, errTo := uuid.Parse(req.ToZoneID)
	if errFrom != nil || errTo != nil {
		fail(c, http.StatusBadRequest, "invalid_zone_route", "Choose valid zones for this route.")
		return
	}
	if req.Status == "" {
		req.Status = "active"
	}
	branchID, branchOK := req.dropoffBranchID()
	if !branchOK {
		fail(c, http.StatusBadRequest, "invalid_zone_route", "Choose a valid drop-off hub.")
		return
	}
	sizeTiers, pickupUnit, deliveryUnit, codType, effectiveFrom, pricingErr := req.routePricingArgs()
	if pricingErr != nil {
		fail(c, http.StatusBadRequest, "invalid_zone_route", "Check the pricing options: "+pricingErr.Error()+".")
		return
	}
	ctx := c.Request.Context()
	var route db.PricingZoneRate
	var savedOptions []db.RouteServiceOption
	err = pgx.BeginFunc(ctx, a.svc.DB, func(tx pgx.Tx) error {
		q := a.svc.Q.WithTx(tx)
		updated, err := q.UpdateCompanyZoneRoute(ctx, db.UpdateCompanyZoneRouteParams{
			CompanyID:                tenant.CompanyID,
			ID:                       id,
			FromZoneID:               fromID,
			ToZoneID:                 toID,
			PriceMinor:               req.PriceMinor,
			IncludedWeightKg:         float64ToNumeric(req.IncludedWeightKg),
			AdditionalWeightFeeMinor: req.AdditionalWeightFeeMinor,
			Status:                   req.Status,
			PickupAvailable:          req.pickupFlag(),
			DropoffAvailable:         req.dropoffFlag(),
			EstimatedPickupHours:     optionalNumeric(req.EstimatedPickupHours),
			EstimatedDeliveryHours:   optionalNumeric(req.EstimatedDeliveryHours),
			DropoffBranchID:          branchID,
			MaxWeightKg:              optionalNumeric(req.MaxWeightKg),
			MaxLengthCm:              optionalNumeric(req.MaxLengthCm),
			MaxWidthCm:               optionalNumeric(req.MaxWidthCm),
			MaxHeightCm:              optionalNumeric(req.MaxHeightCm),
			RestrictedItems:          nonNilStrings(req.RestrictedItems),
			CapacityPerDay:           req.CapacityPerDay,
			PickupFeeMinor:           req.PickupFeeMinor,
			HubDropoffDiscountMinor:  req.HubDropoffDiscountMinor,
			SizeTiers:                sizeTiers,
			VolumetricWeightEnabled:  req.VolumetricWeightEnabled,
			DistanceKm:               optionalNumeric(req.DistanceKm),
			PickupWindowUnit:         pickupUnit,
			DeliveryWindowUnit:       deliveryUnit,
			CodFeeType:               codType,
			CodFeeMinor:              req.CodFeeMinor,
			CodFeePercent:            float64ToNumeric(req.CodFeePercent),
			ReturnFeeMinor:           req.ReturnFeeMinor,
			EffectiveFrom:            effectiveFrom,
		})
		if err != nil {
			return err
		}
		route = updated
		savedOptions, err = a.saveRouteServiceOptions(ctx, q, tenant.CompanyID, route.ID, fromID, toID,
			req.PriceMinor, req.EstimatedDeliveryHours, req.ServiceOptions)
		return err
	})
	if err != nil {
		switch {
		case errors.Is(err, errInstantIntercity):
			fail(c, http.StatusUnprocessableEntity, "instant_intracity_only", "Instant is only available when pickup and destination are in the same city.")
			return
		case errors.Is(err, errInvalidCutoff):
			fail(c, http.StatusBadRequest, "invalid_cutoff", "Enter cutoffs in 24-hour time, such as 12:00.")
			return
		}
		if err == pgx.ErrNoRows {
			fail(c, http.StatusNotFound, "zone_route_not_found", "That route was not found, or the drop-off branch is not yours.")
			return
		}
		if isUniqueViolation(err) {
			fail(c, http.StatusConflict, "zone_route_exists", "A route already exists in that direction.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"route": routeDTOWithOptions(route, savedOptions)})
}

func (a *API) setProviderZoneRouteStatus(c *gin.Context) {
	tenant, _ := currentTenant(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_zone_route", "That route id is invalid.")
		return
	}
	var req struct {
		Status string `json:"status" binding:"required,oneof=active inactive"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_status", "Choose active or inactive.")
		return
	}
	route, err := a.svc.Q.SetCompanyZoneRouteStatus(c.Request.Context(), db.SetCompanyZoneRouteStatusParams{
		CompanyID: tenant.CompanyID, ID: id, Status: req.Status,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			fail(c, http.StatusNotFound, "zone_route_not_found", "That route was not found.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"route": gin.H{"id": route.ID, "status": route.Status}})
}

func (a *API) deleteProviderZoneRoute(c *gin.Context) {
	tenant, _ := currentTenant(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_zone_route", "That route id is invalid.")
		return
	}
	if err := a.svc.Q.DeleteCompanyZoneRoute(c.Request.Context(), db.DeleteCompanyZoneRouteParams{
		CompanyID: tenant.CompanyID, ID: id,
	}); err != nil {
		a.handleServiceError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (a *API) previewProviderZoneRoute(c *gin.Context) {
	tenant, _ := currentTenant(c)
	fromID, errFrom := uuid.Parse(c.Query("from_zone_id"))
	toID, errTo := uuid.Parse(c.Query("to_zone_id"))
	weight, errWeight := parsePositiveFloat(c.Query("weight_kg"))
	if errFrom != nil || errTo != nil || errWeight != nil {
		fail(c, http.StatusBadRequest, "invalid_preview", "Choose both zones and enter a package weight.")
		return
	}
	rows, err := a.svc.Q.ListCompanyZoneRoutes(c.Request.Context(), tenant.CompanyID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	for _, row := range rows {
		if row.FromZoneID != fromID || row.ToZoneID != toID || row.Status != "active" {
			continue
		}
		price, priceErr := service.CalculateZoneRoutePrice(service.ZoneRoutePricing{
			BasePriceMinor:           row.PriceMinor,
			IncludedWeightKg:         numericToFloat64(row.IncludedWeightKg),
			AdditionalWeightFeeMinor: row.AdditionalWeightFeeMinor,
		}, weight)
		if priceErr != nil {
			fail(c, http.StatusUnprocessableEntity, "missing_rate", "This route has no usable price.")
			return
		}
		c.JSON(http.StatusOK, gin.H{"quote": price})
		return
	}
	fail(c, http.StatusNotFound, "zone_route_not_found", "No active route matches those zones.")
}

var (
	errInstantIntercity = errors.New("instant is only available on intracity routes")
	errInvalidCutoff    = errors.New("cutoff must use 24-hour time")
)

func routeServiceOptionDTO(option db.RouteServiceOption) gin.H {
	return gin.H{
		"id":              option.ID,
		"speed":           option.Speed,
		"price_minor":     option.PriceMinor,
		"surcharge_type":  option.SurchargeType,
		"surcharge_value": numericToFloat64(option.SurchargeValue),
		"delivery_hours":  numericPointer(option.DeliveryHours),
		"cutoff_time":     option.CutoffTime,
		"status":          option.Status,
	}
}

func routeDTOWithOptions(route db.PricingZoneRate, options []db.RouteServiceOption) gin.H {
	serviceOptions := make([]gin.H, 0, len(options))
	for _, option := range options {
		serviceOptions = append(serviceOptions, routeServiceOptionDTO(option))
	}
	return gin.H{
		"id": route.ID, "from_zone_id": route.FromZoneID, "to_zone_id": route.ToZoneID,
		"price_minor": route.PriceMinor, "included_weight_kg": numericToFloat64(route.IncludedWeightKg),
		"additional_weight_fee_minor": route.AdditionalWeightFeeMinor, "status": route.Status,
		"pickup_available": route.PickupAvailable, "dropoff_available": route.DropoffAvailable,
		"estimated_pickup_hours":     numericPointer(route.EstimatedPickupHours),
		"estimated_delivery_hours":   numericPointer(route.EstimatedDeliveryHours),
		"dropoff_branch_id":          route.DropoffBranchID,
		"max_weight_kg":              numericPointer(route.MaxWeightKg),
		"max_length_cm":              numericPointer(route.MaxLengthCm),
		"max_width_cm":               numericPointer(route.MaxWidthCm),
		"max_height_cm":              numericPointer(route.MaxHeightCm),
		"restricted_items":           nonNilStrings(route.RestrictedItems),
		"capacity_per_day":           route.CapacityPerDay,
		"pickup_fee_minor":           route.PickupFeeMinor,
		"hub_dropoff_discount_minor": route.HubDropoffDiscountMinor,
		"size_tiers":                 service.ParseSizeTiers(route.SizeTiers),
		"volumetric_weight_enabled":  route.VolumetricWeightEnabled,
		"distance_km":                numericPointer(route.DistanceKm),
		"pickup_window_unit":         route.PickupWindowUnit,
		"delivery_window_unit":       route.DeliveryWindowUnit,
		"cod_fee_type":               route.CodFeeType,
		"cod_fee_minor":              route.CodFeeMinor,
		"cod_fee_percent":            numericToFloat64(route.CodFeePercent),
		"return_fee_minor":           route.ReturnFeeMinor,
		"effective_from":             route.EffectiveFrom,
		"service_options":            serviceOptions,
	}
}

// saveRouteServiceOptions replaces the speeds attached to one route. A route
// always keeps a standard option so the booking page never has an empty list.
func (a *API) saveRouteServiceOptions(
	ctx context.Context, q *db.Queries, companyID, routeID, fromID, toID uuid.UUID,
	basePrice int64, baseHours *float64, input []providerServiceOptionInput,
) ([]db.RouteServiceOption, error) {
	bySpeed := make(map[string]providerServiceOptionInput, len(input))
	for _, option := range input {
		if option.Speed == "" {
			continue
		}
		if option.SurchargeType == "" {
			option.SurchargeType = "flat"
		}
		if option.Status == "" {
			option.Status = "active"
		}
		if option.Speed != "standard" && option.SurchargeValue != nil {
			value := *option.SurchargeValue
			surcharge := value * 100
			if option.SurchargeType == "percent" {
				surcharge = float64(basePrice) * value / 100
			}
			option.PriceMinor = basePrice + int64(math.Round(surcharge))
		}
		if option.PriceMinor == 0 {
			option.PriceMinor = basePrice
		}
		bySpeed[option.Speed] = option
	}
	if _, ok := bySpeed["standard"]; !ok {
		bySpeed["standard"] = providerServiceOptionInput{
			Speed: "standard", PriceMinor: basePrice, SurchargeType: "flat", DeliveryHours: baseHours, Status: "active",
		}
	}

	intracity := false
	zoneInfo, zoneErr := q.GetRouteServiceZonesForValidation(ctx, db.GetRouteServiceZonesForValidationParams{
		CompanyID: companyID, FromZoneID: fromID, ToZoneID: toID,
	})
	if zoneErr == nil {
		intracity = strings.EqualFold(zoneInfo.FromState, zoneInfo.ToState) &&
			strings.EqualFold(zoneInfo.FromLga, zoneInfo.ToLga)
	}

	if err := q.DeleteCompanyRouteServiceOptions(ctx, db.DeleteCompanyRouteServiceOptionsParams{
		CompanyID: companyID, RouteID: routeID,
	}); err != nil {
		return nil, err
	}
	order := []string{"instant", "same_day", "standard"}
	saved := make([]db.RouteServiceOption, 0, len(bySpeed))
	for _, speed := range order {
		option, ok := bySpeed[speed]
		if !ok {
			continue
		}
		if speed == "instant" && !intracity {
			return nil, errInstantIntercity
		}
		cutoff := strings.TrimSpace(option.CutoffTime)
		var cutoffPtr *string
		if cutoff != "" {
			if _, err := time.Parse("15:04", cutoff); err != nil {
				return nil, errInvalidCutoff
			}
			cutoffPtr = &cutoff
		}
		surchargeValue := 0.0
		if option.SurchargeValue != nil {
			surchargeValue = *option.SurchargeValue
		}
		if speed == "standard" {
			option.PriceMinor = basePrice
			surchargeValue = 0
		}
		row, err := q.InsertRouteServiceOption(ctx, db.InsertRouteServiceOptionParams{
			CompanyID: companyID, RouteID: routeID, Speed: speed,
			PriceMinor: option.PriceMinor, DeliveryHours: optionalNumeric(option.DeliveryHours),
			CutoffTime: cutoffPtr, Status: option.Status,
			SurchargeType: option.SurchargeType, SurchargeValue: float64ToNumeric(surchargeValue),
		})
		if err != nil {
			return nil, err
		}
		saved = append(saved, row)
	}
	return saved, nil
}

func parsePositiveFloat(value string) (float64, error) {
	parsed, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil || parsed <= 0 {
		return 0, service.ErrInvalidWeight
	}
	return parsed, nil
}
