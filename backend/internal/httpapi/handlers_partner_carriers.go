package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	db "github.com/bol-platform/backend/internal/db/sqlc"
	"github.com/bol-platform/backend/internal/files"
	"github.com/bol-platform/backend/internal/notifications"
	"github.com/bol-platform/backend/internal/service"
)

// ---------------------------------------------------------------------------
// Feature gate and shared helpers
// ---------------------------------------------------------------------------

// partnerCarriersGate rejects the request while partner carriers are disabled
// for the platform and for the provider. Old code paths never reach this.
func (a *API) partnerCarriersGate(c *gin.Context, companyID uuid.UUID) bool {
	enabled, err := a.svc.Q.PartnerCarriersEnabledForCompany(c.Request.Context(), companyID)
	if err != nil {
		a.handleServiceError(c, err)
		return false
	}
	if !enabled {
		fail(c, http.StatusForbidden, "partner_carriers_disabled", "Partner carriers are not enabled for this company yet.")
		return false
	}
	return true
}

func pcStrPtr(value string) *string {
	return &value
}

func pcTrimmedPtr(value string) *string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func cleanCitiesServed(values []string) []string {
	cleaned := make([]string, 0, len(values))
	seen := map[string]bool{}
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" || seen[strings.ToLower(trimmed)] {
			continue
		}
		seen[strings.ToLower(trimmed)] = true
		cleaned = append(cleaned, trimmed)
	}
	return cleaned
}

func geozoneLabel(zone db.GeoZone) string {
	if strings.TrimSpace(zone.Lga) != "" {
		return strings.TrimSpace(zone.Lga) + ", " + strings.TrimSpace(zone.State)
	}
	return strings.TrimSpace(zone.Name) + ", " + strings.TrimSpace(zone.State)
}

func (a *API) providerDisplayName(ctx context.Context, companyID uuid.UUID) string {
	company, err := a.svc.Q.GetCompanyByID(ctx, companyID)
	if err != nil || strings.TrimSpace(company.Name) == "" {
		return "Provider"
	}
	return strings.TrimSpace(company.Name)
}

// ---------------------------------------------------------------------------
// Partner directory
// ---------------------------------------------------------------------------

type partnerInput struct {
	Name            string   `json:"name" binding:"required,min=2,max=120"`
	PartnerType     string   `json:"partner_type" binding:"required,oneof=interstate_carrier destination_courier motor_park own_fleet"`
	ContactPerson   string   `json:"contact_person" binding:"max=120"`
	ContactPhone    string   `json:"contact_phone" binding:"max=30"`
	CitiesServed    []string `json:"cities_served"`
	HandoverAddress string   `json:"handover_address" binding:"max=300"`
	HandoverHours   string   `json:"handover_hours" binding:"max=120"`
	Notes           string   `json:"notes" binding:"max=1000"`
}

func partnerDTO(p db.CompanyPartner) gin.H {
	return gin.H{
		"id":                  p.ID,
		"name":                p.Name,
		"partner_type":        p.PartnerType,
		"contact_person":      p.ContactPerson,
		"contact_phone":       p.ContactPhone,
		"cities_served":       nonNilStrings(p.CitiesServed),
		"handover_address":    p.HandoverAddress,
		"handover_hours":      p.HandoverHours,
		"notes":               p.Notes,
		"verification_status": p.VerificationStatus,
		"status":              p.Status,
		"created_at":          p.CreatedAt,
		"updated_at":          p.UpdatedAt,
	}
}

func (a *API) listPartners(c *gin.Context) {
	tenant, _ := currentTenant(c)
	if !a.partnerCarriersGate(c, tenant.CompanyID) {
		return
	}
	rows, err := a.svc.Q.ListPartners(c.Request.Context(), tenant.CompanyID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	partners := make([]gin.H, 0, len(rows))
	for _, row := range rows {
		partners = append(partners, partnerDTO(row))
	}
	c.JSON(http.StatusOK, gin.H{"partners": partners})
}

func (a *API) createPartner(c *gin.Context) {
	tenant, _ := currentTenant(c)
	if !a.partnerCarriersGate(c, tenant.CompanyID) {
		return
	}
	var req partnerInput
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_partner", "Enter a partner name, type and valid contact details.")
		return
	}
	created, err := a.svc.Q.CreatePartner(c.Request.Context(), db.CreatePartnerParams{
		CompanyID:       tenant.CompanyID,
		Name:            strings.TrimSpace(req.Name),
		PartnerType:     req.PartnerType,
		ContactPerson:   strings.TrimSpace(req.ContactPerson),
		ContactPhone:    strings.TrimSpace(req.ContactPhone),
		CitiesServed:    cleanCitiesServed(req.CitiesServed),
		HandoverAddress: strings.TrimSpace(req.HandoverAddress),
		HandoverHours:   strings.TrimSpace(req.HandoverHours),
		Notes:           strings.TrimSpace(req.Notes),
		CreatedBy:       actorID(c),
	})
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	a.svc.Audit(c.Request.Context(), service.AuditEntry{
		ActorID:    actorID(c),
		CompanyID:  &tenant.CompanyID,
		Action:     "company.partner_created",
		EntityType: "partner",
		EntityID:   &created.ID,
		Metadata:   map[string]any{"partner_type": created.PartnerType},
		IP:         c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
	})
	c.JSON(http.StatusCreated, gin.H{"partner": partnerDTO(created)})
}

func (a *API) updatePartner(c *gin.Context) {
	tenant, _ := currentTenant(c)
	if !a.partnerCarriersGate(c, tenant.CompanyID) {
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_partner", "That partner id is invalid.")
		return
	}
	var req partnerInput
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_partner", "Enter a partner name, type and valid contact details.")
		return
	}
	updated, err := a.svc.Q.UpdatePartner(c.Request.Context(), db.UpdatePartnerParams{
		ID:              id,
		CompanyID:       tenant.CompanyID,
		Name:            strings.TrimSpace(req.Name),
		PartnerType:     req.PartnerType,
		ContactPerson:   strings.TrimSpace(req.ContactPerson),
		ContactPhone:    strings.TrimSpace(req.ContactPhone),
		CitiesServed:    cleanCitiesServed(req.CitiesServed),
		HandoverAddress: strings.TrimSpace(req.HandoverAddress),
		HandoverHours:   strings.TrimSpace(req.HandoverHours),
		Notes:           strings.TrimSpace(req.Notes),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusNotFound, "partner_not_found", "That partner was not found.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	// Editing a partner never touches booked shipments: their legs keep the
	// operator name, address and cost snapshot from booking time.
	a.svc.Audit(c.Request.Context(), service.AuditEntry{
		ActorID:    actorID(c),
		CompanyID:  &tenant.CompanyID,
		Action:     "company.partner_updated",
		EntityType: "partner",
		EntityID:   &updated.ID,
		IP:         c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
	})
	c.JSON(http.StatusOK, gin.H{"partner": partnerDTO(updated)})
}

func (a *API) setPartnerStatus(c *gin.Context) {
	tenant, _ := currentTenant(c)
	if !a.partnerCarriersGate(c, tenant.CompanyID) {
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_partner", "That partner id is invalid.")
		return
	}
	var req struct {
		Status string `json:"status" binding:"required,oneof=active inactive"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_status", "Choose active or inactive.")
		return
	}
	updated, err := a.svc.Q.SetPartnerStatus(c.Request.Context(), db.SetPartnerStatusParams{
		ID: id, CompanyID: tenant.CompanyID, Status: req.Status,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusNotFound, "partner_not_found", "That partner was not found.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	a.svc.Audit(c.Request.Context(), service.AuditEntry{
		ActorID:    actorID(c),
		CompanyID:  &tenant.CompanyID,
		Action:     "company.partner_status_updated",
		EntityType: "partner",
		EntityID:   &updated.ID,
		Metadata:   map[string]any{"status": updated.Status},
		IP:         c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
	})
	c.JSON(http.StatusOK, gin.H{"partner": partnerDTO(updated)})
}

// ---------------------------------------------------------------------------
// Route legs
// ---------------------------------------------------------------------------

type routeLegInput struct {
	OperatorType           string  `json:"operator_type" binding:"required,oneof=self partner"`
	PartnerID              *string `json:"partner_id"`
	ToGeoZoneID            string  `json:"to_geo_zone_id" binding:"required,uuid"`
	AgreedCostMinor        int64   `json:"agreed_cost_minor" binding:"gte=0"`
	EstimatedDurationHours float64 `json:"estimated_duration_hours" binding:"gte=0,lte=720"`
	HandoverBufferHours    float64 `json:"handover_buffer_hours" binding:"gte=0,lte=720"`
	TrackingMode           string  `json:"tracking_mode" binding:"omitempty,oneof=reference_only provider_reported"`
	PickupAddress          string  `json:"pickup_address" binding:"max=300"`
	PickupHours            string  `json:"pickup_hours" binding:"max=120"`
}

func routeLegDTO(leg db.RouteLeg, partnerName string) gin.H {
	return gin.H{
		"id":                       leg.ID,
		"sequence":                 leg.Sequence,
		"operator_type":            leg.OperatorType,
		"partner_id":               leg.PartnerID,
		"partner_name":             partnerName,
		"from_geo_zone_id":         leg.FromGeoZoneID,
		"from_label":               leg.FromLabel,
		"to_geo_zone_id":           leg.ToGeoZoneID,
		"to_label":                 leg.ToLabel,
		"agreed_cost_minor":        leg.AgreedCostMinor,
		"estimated_duration_hours": numericToFloat64(leg.EstimatedDurationHours),
		"handover_buffer_hours":    numericToFloat64(leg.HandoverBufferHours),
		"tracking_mode":            leg.TrackingMode,
		"pickup_address":           leg.PickupAddress,
		"pickup_hours":             leg.PickupHours,
	}
}

// routeLegsPayload builds the provider-only route leg view: legs, the
// computed delivery window, total partner cost and margin per sell option.
func (a *API) routeLegsPayload(ctx context.Context, companyID, routeID uuid.UUID) (gin.H, error) {
	q := a.svc.Q
	route, err := q.GetCompanyZoneRoute(ctx, db.GetCompanyZoneRouteParams{CompanyID: companyID, ID: routeID})
	if err != nil {
		return nil, err
	}
	originGeo, err := q.GetServiceZoneGeoZone(ctx, db.GetServiceZoneGeoZoneParams{ID: route.FromZoneID, CompanyID: companyID})
	if err != nil {
		return nil, err
	}
	destGeo, err := q.GetServiceZoneGeoZone(ctx, db.GetServiceZoneGeoZoneParams{ID: route.ToZoneID, CompanyID: companyID})
	if err != nil {
		return nil, err
	}
	rows, err := q.ListRouteLegsByRoute(ctx, db.ListRouteLegsByRouteParams{CompanyID: companyID, RouteID: routeID})
	if err != nil {
		return nil, err
	}
	legs := make([]gin.H, 0, len(rows))
	costs := make([]service.RouteLegCost, 0, len(rows))
	for _, row := range rows {
		legs = append(legs, routeLegDTO(row.RouteLeg, row.PartnerName))
		costs = append(costs, service.RouteLegCost{
			OperatorType:           row.RouteLeg.OperatorType,
			AgreedCostMinor:        row.RouteLeg.AgreedCostMinor,
			EstimatedDurationHours: numericToFloat64(row.RouteLeg.EstimatedDurationHours),
			HandoverBufferHours:    numericToFloat64(row.RouteLeg.HandoverBufferHours),
		})
	}
	options, err := q.ListServiceOptionsByRouteIDs(ctx, []uuid.UUID{routeID})
	if err != nil {
		return nil, err
	}
	sellOptions := make([]service.SellOption, 0, len(options))
	for _, option := range options {
		sellOptions = append(sellOptions, service.SellOption{Speed: option.Speed, PriceMinor: option.PriceMinor})
	}
	if len(sellOptions) == 0 {
		sellOptions = append(sellOptions, service.SellOption{Speed: "standard", PriceMinor: route.PriceMinor})
	}
	margins, warnings := service.CalculateRouteMargins(sellOptions, costs)
	windowHours := service.RouteWindowHours(costs)
	if len(rows) == 0 {
		windowHours = numericToFloat64(route.EstimatedDeliveryHours)
	}
	marginRows := make([]gin.H, 0, len(margins))
	for _, m := range margins {
		marginRows = append(marginRows, gin.H{
			"speed": m.Speed, "sell_price_minor": m.SellPriceMinor,
			"total_leg_cost_minor": m.TotalLegCostMinor, "margin_minor": m.MarginMinor, "negative": m.Negative,
		})
	}
	originLabel, destLabel := "", ""
	if originGeo != nil {
		if zone, zoneErr := q.GetGeoZone(ctx, *originGeo); zoneErr == nil {
			originLabel = geozoneLabel(zone)
		}
	}
	if destGeo != nil {
		if zone, zoneErr := q.GetGeoZone(ctx, *destGeo); zoneErr == nil {
			destLabel = geozoneLabel(zone)
		}
	}
	return gin.H{
		"route": gin.H{
			"id":                       route.ID,
			"from_geo_zone_id":         originGeo,
			"to_geo_zone_id":           destGeo,
			"from_label":               originLabel,
			"to_label":                 destLabel,
			"price_minor":              route.PriceMinor,
			"estimated_delivery_hours": numericPointer(route.EstimatedDeliveryHours),
		},
		"is_multi_leg":          len(rows) > 0,
		"legs":                  legs,
		"delivery_window_hours": windowHours,
		"total_leg_cost_minor":  service.TotalLegCostMinor(costs),
		"margins":               marginRows,
		"warnings":              warnings,
	}, nil
}

func failRouteLegError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrLegChainInvalid):
		fail(c, http.StatusUnprocessableEntity, "invalid_legs", "Legs must connect: the first starts at the route origin, each leg starts where the last ends, and the last ends at the route destination. Add at least two legs.")
	case errors.Is(err, service.ErrLegOperatorInvalid):
		fail(c, http.StatusUnprocessableEntity, "invalid_leg_operator", "Choose Own fleet or one of your active partners for every leg.")
	case errors.Is(err, service.ErrLegTrackingModeInvalid):
		fail(c, http.StatusUnprocessableEntity, "invalid_tracking_mode", "Choose reference only or provider reported tracking for every leg.")
	case errors.Is(err, service.ErrLegPickupAddressRequired):
		fail(c, http.StatusUnprocessableEntity, "pickup_address_required", "The final leg is operated by your own fleet. Add a pickup address for customer collection.")
	default:
		fail(c, http.StatusUnprocessableEntity, "invalid_legs", "Check the route legs and try again.")
	}
}

func (a *API) getRouteLegs(c *gin.Context) {
	tenant, _ := currentTenant(c)
	if !a.partnerCarriersGate(c, tenant.CompanyID) {
		return
	}
	routeID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_route", "That route id is invalid.")
		return
	}
	payload, err := a.routeLegsPayload(c.Request.Context(), tenant.CompanyID, routeID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusNotFound, "route_not_found", "That route was not found.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, payload)
}

func (a *API) putRouteLegs(c *gin.Context) {
	tenant, _ := currentTenant(c)
	if !a.partnerCarriersGate(c, tenant.CompanyID) {
		return
	}
	routeID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_route", "That route id is invalid.")
		return
	}
	var req struct {
		Legs []routeLegInput `json:"legs"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_legs", "Check the legs. Every leg needs an operator, a destination city, a cost and a duration.")
		return
	}
	ctx := c.Request.Context()
	q := a.svc.Q
	route, err := q.GetCompanyZoneRoute(ctx, db.GetCompanyZoneRouteParams{CompanyID: tenant.CompanyID, ID: routeID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusNotFound, "route_not_found", "That route was not found.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	originGeo, err := q.GetServiceZoneGeoZone(ctx, db.GetServiceZoneGeoZoneParams{ID: route.FromZoneID, CompanyID: tenant.CompanyID})
	if err != nil || originGeo == nil {
		fail(c, http.StatusUnprocessableEntity, "invalid_route", "This route has no origin city. Recreate the route first.")
		return
	}
	destGeo, err := q.GetServiceZoneGeoZone(ctx, db.GetServiceZoneGeoZoneParams{ID: route.ToZoneID, CompanyID: tenant.CompanyID})
	if err != nil || destGeo == nil {
		fail(c, http.StatusUnprocessableEntity, "invalid_route", "This route has no destination city. Recreate the route first.")
		return
	}

	if len(req.Legs) == 0 {
		// Removing the legs turns the route back into a normal single-leg route.
		err = pgx.BeginFunc(ctx, a.svc.DB, func(tx pgx.Tx) error {
			return a.svc.Q.WithTx(tx).DeleteRouteLegsByRoute(ctx, db.DeleteRouteLegsByRouteParams{RouteID: routeID, CompanyID: tenant.CompanyID})
		})
		if err != nil {
			a.handleServiceError(c, err)
			return
		}
		payload, payloadErr := a.routeLegsPayload(ctx, tenant.CompanyID, routeID)
		if payloadErr != nil {
			a.handleServiceError(c, payloadErr)
			return
		}
		c.JSON(http.StatusOK, payload)
		return
	}

	// Resolve zone labels and operators before saving anything.
	geoLabels := map[uuid.UUID]string{}
	labelFor := func(id uuid.UUID) (string, error) {
		if label, ok := geoLabels[id]; ok {
			return label, nil
		}
		zone, zoneErr := q.GetGeoZone(ctx, id)
		if zoneErr != nil || zone.Status != "active" {
			return "", fmt.Errorf("unknown city")
		}
		geoLabels[id] = geozoneLabel(zone)
		return geoLabels[id], nil
	}
	chain := make([]service.RouteLegCost, 0, len(req.Legs))
	partnerForLeg := make([]*uuid.UUID, 0, len(req.Legs))
	partnerNameForLeg := make([]string, 0, len(req.Legs))
	fromIDs := make([]uuid.UUID, 0, len(req.Legs))
	toIDs := make([]uuid.UUID, 0, len(req.Legs))
	partnerIDs := map[string]db.CompanyPartner{}

	prev := *originGeo
	for i, in := range req.Legs {
		toID, parseErr := uuid.Parse(strings.TrimSpace(in.ToGeoZoneID))
		if parseErr != nil {
			fail(c, http.StatusUnprocessableEntity, "invalid_legs", fmt.Sprintf("Leg %d needs a valid destination city.", i+1))
			return
		}
		_, labelErr := labelFor(toID)
		if labelErr != nil {
			fail(c, http.StatusUnprocessableEntity, "invalid_legs", fmt.Sprintf("Leg %d has an unknown destination city.", i+1))
			return
		}
		if _, labelErr := labelFor(prev); labelErr != nil {
			fail(c, http.StatusUnprocessableEntity, "invalid_legs", fmt.Sprintf("Leg %d has an unknown start city.", i+1))
			return
		}
		operatorType := in.OperatorType
		var partnerID *uuid.UUID
		partnerName := ""
		if operatorType == service.OperatorPartner {
			rawPartner := ""
			if in.PartnerID != nil {
				rawPartner = strings.TrimSpace(*in.PartnerID)
			}
			pid, pidErr := uuid.Parse(rawPartner)
			if pidErr != nil {
				fail(c, http.StatusUnprocessableEntity, "invalid_leg_operator", fmt.Sprintf("Leg %d needs one of your partners.", i+1))
				return
			}
			partner, ok := partnerIDs[pid.String()]
			if !ok {
				found, findErr := q.GetPartner(ctx, db.GetPartnerParams{ID: pid, CompanyID: tenant.CompanyID})
				if findErr != nil {
					if errors.Is(findErr, pgx.ErrNoRows) {
						fail(c, http.StatusUnprocessableEntity, "invalid_leg_operator", fmt.Sprintf("The partner on leg %d was not found.", i+1))
						return
					}
					a.handleServiceError(c, findErr)
					return
				}
				partner = found
				partnerIDs[pid.String()] = found
			}
			if partner.Status != "active" {
				fail(c, http.StatusUnprocessableEntity, "invalid_leg_operator", fmt.Sprintf("%s is inactive. Activate the partner or choose another one for leg %d.", partner.Name, i+1))
				return
			}
			partnerID = &pid
			partnerName = partner.Name
		}
		trackingMode := in.TrackingMode
		if trackingMode == "" {
			trackingMode = service.TrackingProviderReported
		}
		chain = append(chain, service.RouteLegCost{
			OperatorType: operatorType,
			PartnerID: func() string {
				if partnerID != nil {
					return partnerID.String()
				}
				return ""
			}(),
			FromGeoZoneID:          prev.String(),
			ToGeoZoneID:            toID.String(),
			AgreedCostMinor:        in.AgreedCostMinor,
			EstimatedDurationHours: in.EstimatedDurationHours,
			HandoverBufferHours:    in.HandoverBufferHours,
			TrackingMode:           trackingMode,
			PickupAddress:          strings.TrimSpace(in.PickupAddress),
			PickupHours:            strings.TrimSpace(in.PickupHours),
		})
		partnerForLeg = append(partnerForLeg, partnerID)
		partnerNameForLeg = append(partnerNameForLeg, partnerName)
		fromIDs = append(fromIDs, prev)
		toIDs = append(toIDs, toID)
		prev = toID
	}
	if err := service.ValidateRouteLegChain(chain, originGeo.String(), destGeo.String()); err != nil {
		failRouteLegError(c, err)
		return
	}
	window := service.RouteWindowHours(chain)
	activePartnerIDs := []uuid.UUID{}
	for _, pid := range partnerForLeg {
		if pid != nil {
			activePartnerIDs = append(activePartnerIDs, *pid)
		}
	}

	err = pgx.BeginFunc(ctx, a.svc.DB, func(tx pgx.Tx) error {
		qtx := a.svc.Q.WithTx(tx)
		if err := qtx.DeleteRouteLegsByRoute(ctx, db.DeleteRouteLegsByRouteParams{RouteID: routeID, CompanyID: tenant.CompanyID}); err != nil {
			return err
		}
		for i, leg := range chain {
			fromID := fromIDs[i]
			toID := toIDs[i]
			if _, err := qtx.InsertRouteLeg(ctx, db.InsertRouteLegParams{
				CompanyID:              tenant.CompanyID,
				RouteID:                routeID,
				Sequence:               int32(i + 1),
				OperatorType:           leg.OperatorType,
				PartnerID:              partnerForLeg[i],
				FromGeoZoneID:          &fromID,
				FromLabel:              geoLabels[fromID],
				ToGeoZoneID:            &toID,
				ToLabel:                geoLabels[toID],
				AgreedCostMinor:        leg.AgreedCostMinor,
				EstimatedDurationHours: float64ToNumeric(leg.EstimatedDurationHours),
				HandoverBufferHours:    float64ToNumeric(leg.HandoverBufferHours),
				TrackingMode:           leg.TrackingMode,
				PickupAddress:          leg.PickupAddress,
				PickupHours:            leg.PickupHours,
			}); err != nil {
				return err
			}
		}
		return qtx.UpdateRouteEstimatedDeliveryHours(ctx, db.UpdateRouteEstimatedDeliveryHoursParams{
			ID: routeID, CompanyID: tenant.CompanyID, EstimatedDeliveryHours: float64ToNumeric(window),
		})
	})
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	_ = activePartnerIDs
	a.svc.Audit(ctx, service.AuditEntry{
		ActorID:    actorID(c),
		CompanyID:  &tenant.CompanyID,
		Action:     "company.route_legs_updated",
		EntityType: "route",
		EntityID:   &routeID,
		Metadata:   map[string]any{"legs": len(chain), "delivery_window_hours": window},
		IP:         c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
	})
	payload, err := a.routeLegsPayload(ctx, tenant.CompanyID, routeID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, payload)
}

// ---------------------------------------------------------------------------
// Shipment legs, status updates and handovers
// ---------------------------------------------------------------------------

func deliveryLegDTO(leg db.DeliveryLeg, now time.Time) gin.H {
	return gin.H{
		"id":                         leg.ID,
		"delivery_id":                leg.DeliveryID,
		"sequence":                   leg.Sequence,
		"operator_type":              leg.OperatorType,
		"partner_id":                 leg.PartnerID,
		"operator_name":              leg.OperatorName,
		"from_label":                 leg.FromLabel,
		"to_label":                   leg.ToLabel,
		"agreed_cost_minor":          leg.AgreedCostMinor,
		"estimated_duration_hours":   numericToFloat64(leg.EstimatedDurationHours),
		"handover_buffer_hours":      numericToFloat64(leg.HandoverBufferHours),
		"tracking_mode":              leg.TrackingMode,
		"pickup_address":             leg.PickupAddress,
		"pickup_hours":               leg.PickupHours,
		"status":                     leg.Status,
		"is_current":                 leg.IsCurrent,
		"started_at":                 leg.StartedAt,
		"expected_by":                leg.ExpectedBy,
		"completed_at":               leg.CompletedAt,
		"no_recent_update":           service.LegIsStale(now, leg.ExpectedBy, leg.CompletedAt),
		"reporting_stale_flagged_at": leg.ReportingStaleFlaggedAt,
		"reporting_escalated_at":     leg.ReportingEscalatedAt,
	}
}

func legHandoverDTO(h db.LegHandover) gin.H {
	return gin.H{
		"id":                   h.ID,
		"delivery_id":          h.DeliveryID,
		"from_leg_id":          h.FromLegID,
		"to_leg_id":            h.ToLegID,
		"from_operator_name":   h.FromOperatorName,
		"to_operator_name":     h.ToOperatorName,
		"handed_over_at":       h.HandedOverAt,
		"location":             h.Location,
		"waybill_reference":    h.WaybillReference,
		"partner_tracking_url": h.PartnerTrackingUrl,
		"proof_file_id":        h.ProofFileID,
		"created_at":           h.CreatedAt,
	}
}

func (a *API) listDeliveryLegs(c *gin.Context) {
	tenant, _ := currentTenant(c)
	if !a.partnerCarriersGate(c, tenant.CompanyID) {
		return
	}
	deliveryID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_delivery", "That delivery id is invalid.")
		return
	}
	ctx := c.Request.Context()
	delivery, err := a.svc.Q.GetPartnerCarrierDelivery(ctx, db.GetPartnerCarrierDeliveryParams{ID: deliveryID, CompanyID: tenant.CompanyID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusNotFound, "delivery_not_found", "That delivery was not found.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	legs, err := a.svc.Q.ListDeliveryLegs(ctx, db.ListDeliveryLegsParams{DeliveryID: deliveryID, CompanyID: tenant.CompanyID})
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	handovers, err := a.svc.Q.ListLegHandovers(ctx, db.ListLegHandoversParams{DeliveryID: deliveryID, CompanyID: tenant.CompanyID})
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	now := time.Now()
	legRows := make([]gin.H, 0, len(legs))
	anyStale := false
	for _, leg := range legs {
		dto := deliveryLegDTO(leg, now)
		if dto["no_recent_update"] == true {
			anyStale = true
		}
		legRows = append(legRows, dto)
	}
	handoverRows := make([]gin.H, 0, len(handovers))
	for _, handover := range handovers {
		handoverRows = append(handoverRows, legHandoverDTO(handover))
	}
	var pickupSnapshot any
	if len(delivery.PickupPointSnapshot) > 0 {
		_ = json.Unmarshal(delivery.PickupPointSnapshot, &pickupSnapshot)
	}
	c.JSON(http.StatusOK, gin.H{
		"delivery_id":           deliveryID,
		"status":                delivery.Status,
		"is_paid":               delivery.IsPaid,
		"is_multi_leg":          delivery.IsMultiLeg,
		"final_delivery_mode":   delivery.FinalDeliveryMode,
		"pickup_point_snapshot": pickupSnapshot,
		"current_leg_id":        delivery.CurrentLegID,
		"no_recent_update":      anyStale,
		"legs":                  legRows,
		"handovers":             handoverRows,
		"server_time":           now,
	})
}

func (a *API) updateDeliveryLegStatus(c *gin.Context) {
	tenant, _ := currentTenant(c)
	if !a.partnerCarriersGate(c, tenant.CompanyID) {
		return
	}
	deliveryID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_delivery", "That delivery id is invalid.")
		return
	}
	legID, err := uuid.Parse(c.Param("legId"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_leg", "That leg id is invalid.")
		return
	}
	var req struct {
		Status string `json:"status" binding:"required"`
		Note   string `json:"note" binding:"max=500"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_status", "Choose a valid leg status.")
		return
	}
	if !service.ProviderLegStatusAllowed(req.Status) {
		if req.Status == service.LegStatusDelivered {
			fail(c, http.StatusConflict, "delivery_verification_required", "Confirm final delivery with the receiver's delivery code instead of setting the leg to delivered.")
			return
		}
		fail(c, http.StatusBadRequest, "invalid_status", "Choose a valid leg status.")
		return
	}
	ctx := c.Request.Context()
	delivery, err := a.svc.Q.GetPartnerCarrierDelivery(ctx, db.GetPartnerCarrierDeliveryParams{ID: deliveryID, CompanyID: tenant.CompanyID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusNotFound, "delivery_not_found", "That delivery was not found.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	if delivery.Status == "delivered" || delivery.Status == "cancelled" {
		fail(c, http.StatusConflict, "delivery_closed", "This shipment is already closed.")
		return
	}
	leg, err := a.svc.Q.GetDeliveryLeg(ctx, db.GetDeliveryLegParams{ID: legID, DeliveryID: deliveryID, CompanyID: tenant.CompanyID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusNotFound, "leg_not_found", "That leg was not found on this shipment.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	if !leg.IsCurrent {
		fail(c, http.StatusConflict, "leg_not_current", "Only the current leg can be updated. Record the handover first to move custody to the next leg.")
		return
	}
	var updated db.DeliveryLeg
	var coarse string
	err = pgx.BeginFunc(ctx, a.svc.DB, func(tx pgx.Tx) error {
		qtx := a.svc.Q.WithTx(tx)
		now := time.Now()
		if leg.StartedAt == nil {
			expected := service.ComputeExpectedBy(now,
				numericToFloat64(leg.EstimatedDurationHours), numericToFloat64(leg.HandoverBufferHours))
			started, startErr := qtx.StartDeliveryLeg(ctx, db.StartDeliveryLegParams{
				ID: leg.ID, CompanyID: tenant.CompanyID, Status: req.Status, ExpectedBy: &expected,
			})
			if startErr != nil {
				return startErr
			}
			updated = started
		} else {
			changed, changeErr := qtx.UpdateDeliveryLegStatus(ctx, db.UpdateDeliveryLegStatusParams{
				ID: leg.ID, CompanyID: tenant.CompanyID, Status: req.Status,
			})
			if changeErr != nil {
				return changeErr
			}
			updated = changed
		}
		if mapped, ok := service.DeliveryStatusForLeg(req.Status); ok {
			coarse = mapped
			if err := qtx.UpdateCompanyDeliveryStatusOnly(ctx, db.UpdateCompanyDeliveryStatusOnlyParams{
				ID: deliveryID, CompanyID: tenant.CompanyID, Status: mapped,
			}); err != nil {
				return err
			}
		}
		note := strings.TrimSpace(req.Note)
		if note == "" {
			note = "Leg status updated by provider"
		}
		_, err := qtx.InsertLegTimelineEvent(ctx, db.InsertLegTimelineEventParams{
			DeliveryID: deliveryID, CompanyID: tenant.CompanyID, LegID: &leg.ID,
			Status: req.Status, Note: &note, CreatedBy: actorID(c),
			Source: service.TimelineSourceProvider, CustodianName: pcStrPtr(leg.OperatorName),
		})
		return err
	})
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	a.svc.Audit(ctx, service.AuditEntry{
		ActorID: actorID(c), CompanyID: &tenant.CompanyID,
		Action: "company.delivery_leg_status_updated", EntityType: "delivery", EntityID: &deliveryID,
		Metadata: map[string]any{"leg_id": legID, "status": req.Status},
		IP:       c.ClientIP(), UserAgent: c.Request.UserAgent(),
	})
	a.handleLegStatusMilestones(ctx, tenant.CompanyID, deliveryID, updated, req.Status)
	c.JSON(http.StatusOK, gin.H{"leg": deliveryLegDTO(updated, time.Now()), "delivery_status": coarse})
}

func (a *API) recordLegHandover(c *gin.Context) {
	tenant, _ := currentTenant(c)
	if !a.partnerCarriersGate(c, tenant.CompanyID) {
		return
	}
	deliveryID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_delivery", "That delivery id is invalid.")
		return
	}
	legID, err := uuid.Parse(c.Param("legId"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_leg", "That leg id is invalid.")
		return
	}
	var req struct {
		Location           string     `json:"location" binding:"max=300"`
		WaybillReference   string     `json:"waybill_reference" binding:"max=120"`
		PartnerTrackingURL string     `json:"partner_tracking_url" binding:"max=500"`
		ProofFileID        string     `json:"proof_file_id" binding:"omitempty,uuid"`
		HandedOverAt       *time.Time `json:"handed_over_at"`
		Note               string     `json:"note" binding:"max=500"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_handover", "Check the handover details.")
		return
	}
	if err := service.ValidateHandover(req.WaybillReference, req.ProofFileID); err != nil {
		fail(c, http.StatusUnprocessableEntity, "handover_proof_required", "Record a waybill/reference number or attach a photo of the waybill or parcel.")
		return
	}
	ctx := c.Request.Context()
	delivery, err := a.svc.Q.GetPartnerCarrierDelivery(ctx, db.GetPartnerCarrierDeliveryParams{ID: deliveryID, CompanyID: tenant.CompanyID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusNotFound, "delivery_not_found", "That delivery was not found.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	if delivery.Status == "delivered" || delivery.Status == "cancelled" || delivery.Status == "returned" {
		fail(c, http.StatusConflict, "delivery_closed", "This shipment is already closed.")
		return
	}
	var proofFileID *uuid.UUID
	if strings.TrimSpace(req.ProofFileID) != "" {
		parsed, parseErr := uuid.Parse(strings.TrimSpace(req.ProofFileID))
		if parseErr != nil {
			fail(c, http.StatusBadRequest, "invalid_proof", "Upload the proof photo again.")
			return
		}
		if a.svc.Files == nil {
			fail(c, http.StatusBadRequest, "invalid_proof", "Photo uploads are not available.")
			return
		}
		file, fileErr := a.svc.Files.Get(ctx, parsed)
		if fileErr != nil || file.CompanyID == nil || *file.CompanyID != tenant.CompanyID || file.Status != files.StatusUploaded {
			fail(c, http.StatusBadRequest, "invalid_proof", "Upload the proof photo for this company first.")
			return
		}
		proofFileID = &parsed
	}
	trackingURL := strings.TrimSpace(req.PartnerTrackingURL)
	if trackingURL != "" && !strings.HasPrefix(trackingURL, "http://") && !strings.HasPrefix(trackingURL, "https://") {
		trackingURL = "https://" + trackingURL
	}

	legs, err := a.svc.Q.ListDeliveryLegs(ctx, db.ListDeliveryLegsParams{DeliveryID: deliveryID, CompanyID: tenant.CompanyID})
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	fromIndex := -1
	for i := range legs {
		if legs[i].ID == legID {
			fromIndex = i
			break
		}
	}
	if fromIndex == -1 {
		fail(c, http.StatusNotFound, "leg_not_found", "That leg was not found on this shipment.")
		return
	}
	fromLeg := legs[fromIndex]
	if !fromLeg.IsCurrent {
		fail(c, http.StatusConflict, "leg_not_current", "Only the current leg can be handed over.")
		return
	}
	if fromLeg.CompletedAt != nil {
		fail(c, http.StatusConflict, "leg_already_handed_over", "This leg has already been handed over.")
		return
	}
	if fromIndex == len(legs)-1 {
		fail(c, http.StatusUnprocessableEntity, "final_leg_handover", "This is the final leg. Confirm delivery with the receiver's code instead of handing it over.")
		return
	}
	nextLeg := legs[fromIndex+1]
	if nextLeg.IsCurrent || nextLeg.StartedAt != nil {
		fail(c, http.StatusConflict, "handover_already_recorded", "The next leg has already started. Record handovers in order.")
		return
	}
	handedOverAt := time.Now().UTC()
	if req.HandedOverAt != nil && !req.HandedOverAt.IsZero() {
		handedOverAt = req.HandedOverAt.UTC()
	}
	note := strings.TrimSpace(req.Note)
	if note == "" {
		note = "Handed over to " + nextLeg.OperatorName
		if ref := strings.TrimSpace(req.WaybillReference); ref != "" {
			note += " · Waybill " + ref
		}
	}

	var handover db.LegHandover
	var updatedNext db.DeliveryLeg
	err = pgx.BeginFunc(ctx, a.svc.DB, func(tx pgx.Tx) error {
		qtx := a.svc.Q.WithTx(tx)
		if _, closeErr := qtx.CloseDeliveryLeg(ctx, db.CloseDeliveryLegParams{ID: fromLeg.ID, CompanyID: tenant.CompanyID}); closeErr != nil {
			return closeErr
		}
		if settErr := a.ensurePartnerLegSettlementTx(ctx, qtx, fromLeg); settErr != nil {
			return settErr
		}
		created, createErr := qtx.CreateLegHandover(ctx, db.CreateLegHandoverParams{
			DeliveryID: deliveryID, CompanyID: tenant.CompanyID,
			FromLegID: fromLeg.ID, ToLegID: nextLeg.ID,
			FromOperatorName: fromLeg.OperatorName, ToOperatorName: nextLeg.OperatorName,
			HandedOverAt: handedOverAt, Location: strings.TrimSpace(req.Location),
			WaybillReference: strings.TrimSpace(req.WaybillReference), PartnerTrackingUrl: trackingURL,
			ProofFileID: proofFileID, RecordedBy: actorID(c),
		})
		if createErr != nil {
			return createErr
		}
		handover = created
		if markErr := qtx.ClearCurrentDeliveryLeg(ctx, db.ClearCurrentDeliveryLegParams{DeliveryID: deliveryID, CompanyID: tenant.CompanyID}); markErr != nil {
			return markErr
		}
		if markErr := qtx.MarkDeliveryLegCurrent(ctx, db.MarkDeliveryLegCurrentParams{ID: nextLeg.ID, CompanyID: tenant.CompanyID}); markErr != nil {
			return markErr
		}
		if setErr := qtx.SetDeliveryCurrentLeg(ctx, db.SetDeliveryCurrentLegParams{ID: deliveryID, CurrentLegID: &nextLeg.ID, CompanyID: tenant.CompanyID}); setErr != nil {
			return setErr
		}
		if statusErr := qtx.UpdateCompanyDeliveryStatusOnly(ctx, db.UpdateCompanyDeliveryStatusOnlyParams{
			ID: deliveryID, CompanyID: tenant.CompanyID, Status: "in_transit",
		}); statusErr != nil {
			return statusErr
		}
		if _, eventErr := qtx.InsertLegTimelineEvent(ctx, db.InsertLegTimelineEventParams{
			DeliveryID: deliveryID, CompanyID: tenant.CompanyID, LegID: &nextLeg.ID,
			Status: service.LegStatusInTransit, Note: &note, CreatedBy: actorID(c),
			Source: service.TimelineSourceProvider, CustodianName: pcStrPtr(nextLeg.OperatorName),
			ProofFileID: proofFileID, WaybillReference: pcTrimmedPtr(req.WaybillReference),
			TrackingUrl: pcTrimmedPtr(trackingURL),
		}); eventErr != nil {
			return eventErr
		}
		loaded, loadErr := qtx.GetDeliveryLeg(ctx, db.GetDeliveryLegParams{ID: nextLeg.ID, DeliveryID: deliveryID, CompanyID: tenant.CompanyID})
		if loadErr != nil {
			return loadErr
		}
		updatedNext = loaded
		return nil
	})
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	a.svc.Audit(ctx, service.AuditEntry{
		ActorID: actorID(c), CompanyID: &tenant.CompanyID,
		Action: "company.delivery_leg_handover_recorded", EntityType: "delivery", EntityID: &deliveryID,
		Metadata: map[string]any{"from_leg_id": fromLeg.ID, "to_leg_id": nextLeg.ID},
		IP:       c.ClientIP(), UserAgent: c.Request.UserAgent(),
	})
	if nextLeg.OperatorType == service.OperatorPartner {
		a.notifyShipmentMilestone(ctx, tenant.CompanyID, deliveryID, milestoneHandedToPartner, map[string]string{
			"carrier":      nextLeg.OperatorName,
			"waybill":      strings.TrimSpace(req.WaybillReference),
			"tracking_url": strings.TrimSpace(trackingURL),
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"handover":       legHandoverDTO(handover),
		"current_leg_id": nextLeg.ID,
		"next_leg":       deliveryLegDTO(updatedNext, time.Now()),
	})
}

func (a *API) updateDeliveryLegOperator(c *gin.Context) {
	tenant, _ := currentTenant(c)
	if !a.partnerCarriersGate(c, tenant.CompanyID) {
		return
	}
	deliveryID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_delivery", "That delivery id is invalid.")
		return
	}
	legID, err := uuid.Parse(c.Param("legId"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_leg", "That leg id is invalid.")
		return
	}
	var req struct {
		OperatorType    string  `json:"operator_type" binding:"required,oneof=self partner"`
		PartnerID       *string `json:"partner_id"`
		AgreedCostMinor *int64  `json:"agreed_cost_minor" binding:"required,gte=0"`
		TrackingMode    string  `json:"tracking_mode" binding:"omitempty,oneof=reference_only provider_reported"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_leg_operator", "Choose the new operator and enter the agreed leg cost.")
		return
	}
	ctx := c.Request.Context()
	delivery, err := a.svc.Q.GetPartnerCarrierDelivery(ctx, db.GetPartnerCarrierDeliveryParams{ID: deliveryID, CompanyID: tenant.CompanyID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusNotFound, "delivery_not_found", "That delivery was not found.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	if delivery.Status == "delivered" || delivery.Status == "cancelled" {
		fail(c, http.StatusConflict, "delivery_closed", "This shipment is already closed.")
		return
	}
	leg, err := a.svc.Q.GetDeliveryLeg(ctx, db.GetDeliveryLegParams{ID: legID, DeliveryID: deliveryID, CompanyID: tenant.CompanyID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusNotFound, "leg_not_found", "That leg was not found on this shipment.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	if leg.StartedAt != nil || leg.CompletedAt != nil || leg.IsCurrent {
		fail(c, http.StatusConflict, "leg_already_started", "The operator can only change before the leg starts.")
		return
	}
	var handoversForLeg int
	if err := a.svc.DB.QueryRow(ctx, `SELECT count(*) FROM leg_handovers WHERE (to_leg_id = $1 OR from_leg_id = $1) AND delivery_id = $2`, legID, deliveryID).Scan(&handoversForLeg); err != nil {
		a.handleServiceError(c, err)
		return
	}
	if handoversForLeg > 0 {
		fail(c, http.StatusConflict, "leg_already_started", "The operator can only change before the leg starts.")
		return
	}
	operatorName := ""
	var partnerID *uuid.UUID
	if req.OperatorType == service.OperatorPartner {
		rawPartner := ""
		if req.PartnerID != nil {
			rawPartner = strings.TrimSpace(*req.PartnerID)
		}
		pid, pidErr := uuid.Parse(rawPartner)
		if pidErr != nil {
			fail(c, http.StatusUnprocessableEntity, "invalid_leg_operator", "Choose one of your partners for this leg.")
			return
		}
		partner, findErr := a.svc.Q.GetPartner(ctx, db.GetPartnerParams{ID: pid, CompanyID: tenant.CompanyID})
		if findErr != nil {
			if errors.Is(findErr, pgx.ErrNoRows) {
				fail(c, http.StatusUnprocessableEntity, "invalid_leg_operator", "That partner was not found.")
				return
			}
			a.handleServiceError(c, findErr)
			return
		}
		if partner.Status != "active" {
			fail(c, http.StatusUnprocessableEntity, "invalid_leg_operator", partner.Name+" is inactive. Activate the partner or choose another one.")
			return
		}
		operatorName = partner.Name
		partnerID = &pid
	} else {
		operatorName = a.providerDisplayName(ctx, tenant.CompanyID)
	}
	trackingMode := req.TrackingMode
	if trackingMode == "" {
		trackingMode = leg.TrackingMode
	}
	var updated db.DeliveryLeg
	err = pgx.BeginFunc(ctx, a.svc.DB, func(tx pgx.Tx) error {
		qtx := a.svc.Q.WithTx(tx)
		changed, changeErr := qtx.UpdateDeliveryLegOperator(ctx, db.UpdateDeliveryLegOperatorParams{
			ID: leg.ID, CompanyID: tenant.CompanyID,
			OperatorType: req.OperatorType, PartnerID: partnerID,
			OperatorName: operatorName, AgreedCostMinor: *req.AgreedCostMinor, TrackingMode: trackingMode,
		})
		if changeErr != nil {
			return changeErr
		}
		updated = changed
		if settErr := a.adaptLegSettlementOnOperatorChangeTx(ctx, qtx, leg, req.OperatorType, partnerID, operatorName, *req.AgreedCostMinor); settErr != nil {
			return settErr
		}
		note := "Carrier changed to " + operatorName
		_, eventErr := qtx.InsertLegTimelineEvent(ctx, db.InsertLegTimelineEventParams{
			DeliveryID: deliveryID, CompanyID: tenant.CompanyID, LegID: &leg.ID,
			Status: leg.Status, Note: &note, CreatedBy: actorID(c),
			Source: service.TimelineSourceProvider,
		})
		return eventErr
	})
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	a.svc.Audit(ctx, service.AuditEntry{
		ActorID: actorID(c), CompanyID: &tenant.CompanyID,
		Action: "company.delivery_leg_operator_updated", EntityType: "delivery", EntityID: &deliveryID,
		Metadata: map[string]any{"leg_id": leg.ID, "operator_type": req.OperatorType, "operator_name": operatorName, "agreed_cost_minor": *req.AgreedCostMinor},
		IP:       c.ClientIP(), UserAgent: c.Request.UserAgent(),
	})
	c.JSON(http.StatusOK, gin.H{"leg": deliveryLegDTO(updated, time.Now())})
}

// ---------------------------------------------------------------------------
// Snapshot at booking and completion hook
// ---------------------------------------------------------------------------

// snapshotDeliveryLegs freezes the route legs (or one self leg for a normal
// route) onto a newly created delivery. It runs inside the caller's
// transaction so a shipment never exists without its legs.
func (a *API) snapshotDeliveryLegs(ctx context.Context, tx pgx.Tx, companyID, deliveryID uuid.UUID, routeID *uuid.UUID, selfName, deliveryStatus, finalDeliveryMode string, pickupPointSnapshot []byte) error {
	qtx := a.svc.Q.WithTx(tx)
	if strings.TrimSpace(selfName) == "" {
		selfName = "Provider"
	}
	var routeLegs []db.ListRouteLegsByRouteRow
	if routeID != nil {
		rows, err := qtx.ListRouteLegsByRoute(ctx, db.ListRouteLegsByRouteParams{CompanyID: companyID, RouteID: *routeID})
		if err != nil {
			return err
		}
		routeLegs = rows
	}
	if len(routeLegs) == 0 {
		leg, err := qtx.InsertDeliveryLeg(ctx, db.InsertDeliveryLegParams{
			DeliveryID: deliveryID, CompanyID: companyID, Sequence: 1,
			OperatorType: service.OperatorSelf, OperatorName: selfName,
			TrackingMode:           service.TrackingProviderReported,
			EstimatedDurationHours: float64ToNumeric(0),
			HandoverBufferHours:    float64ToNumeric(0),
		})
		if err != nil {
			return err
		}
		if err := qtx.MarkDeliveryLegCurrent(ctx, db.MarkDeliveryLegCurrentParams{ID: leg.ID, CompanyID: companyID}); err != nil {
			return err
		}
		if err := qtx.SetDeliveryCurrentLeg(ctx, db.SetDeliveryCurrentLegParams{ID: deliveryID, CurrentLegID: &leg.ID, CompanyID: companyID}); err != nil {
			return err
		}
		if err := qtx.MarkDeliveryMultiLeg(ctx, db.MarkDeliveryMultiLegParams{ID: deliveryID, IsMultiLeg: false, CompanyID: companyID}); err != nil {
			return err
		}
		if deliveryStatus == "assigned" {
			if _, err := qtx.UpdateDeliveryLegStatus(ctx, db.UpdateDeliveryLegStatusParams{ID: leg.ID, CompanyID: companyID, Status: service.LegStatusAssigned}); err != nil {
				return err
			}
		}
		return nil
	}
	var firstLegID uuid.UUID
	for i, row := range routeLegs {
		operatorName := selfName
		if row.RouteLeg.OperatorType == service.OperatorPartner && strings.TrimSpace(row.PartnerName) != "" {
			operatorName = row.PartnerName
		}
		leg, err := qtx.InsertDeliveryLeg(ctx, db.InsertDeliveryLegParams{
			DeliveryID: deliveryID, CompanyID: companyID, Sequence: int32(i + 1),
			OperatorType: row.RouteLeg.OperatorType, PartnerID: row.RouteLeg.PartnerID, OperatorName: operatorName,
			FromLabel: row.RouteLeg.FromLabel, ToLabel: row.RouteLeg.ToLabel,
			AgreedCostMinor:        row.RouteLeg.AgreedCostMinor,
			EstimatedDurationHours: row.RouteLeg.EstimatedDurationHours,
			HandoverBufferHours:    row.RouteLeg.HandoverBufferHours,
			TrackingMode:           row.RouteLeg.TrackingMode,
			PickupAddress:          row.RouteLeg.PickupAddress, PickupHours: row.RouteLeg.PickupHours,
		})
		if err != nil {
			return err
		}
		if i == 0 {
			firstLegID = leg.ID
		}
	}
	if err := qtx.MarkDeliveryLegCurrent(ctx, db.MarkDeliveryLegCurrentParams{ID: firstLegID, CompanyID: companyID}); err != nil {
		return err
	}
	if err := qtx.SetDeliveryCurrentLeg(ctx, db.SetDeliveryCurrentLegParams{ID: deliveryID, CurrentLegID: &firstLegID, CompanyID: companyID}); err != nil {
		return err
	}
	if err := qtx.MarkDeliveryMultiLeg(ctx, db.MarkDeliveryMultiLegParams{ID: deliveryID, IsMultiLeg: true, CompanyID: companyID}); err != nil {
		return err
	}
	if finalDeliveryMode == "" {
		finalDeliveryMode = "doorstep"
	}
	return qtx.SetDeliveryLegPreferences(ctx, db.SetDeliveryLegPreferencesParams{
		ID: deliveryID, CompanyID: companyID,
		FinalDeliveryMode: &finalDeliveryMode,
		Column4:           pickupPointSnapshot,
	})
}

// completeCurrentDeliveryLeg marks the leg that currently holds the parcel as
// delivered. Called from the verified-delivery flow, so final delivery still
// requires the receiver's code.
func (a *API) completeCurrentDeliveryLeg(ctx context.Context, tx pgx.Tx, companyID, deliveryID uuid.UUID) error {
	var legID uuid.UUID
	err := tx.QueryRow(ctx,
		`SELECT id FROM delivery_legs WHERE delivery_id = $1 AND company_id = $2 AND is_current ORDER BY sequence LIMIT 1`,
		deliveryID, companyID).Scan(&legID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	qtx := a.svc.Q.WithTx(tx)
	leg, err := qtx.GetDeliveryLeg(ctx, db.GetDeliveryLegParams{ID: legID, DeliveryID: deliveryID, CompanyID: companyID})
	if err != nil {
		return err
	}
	if _, err := qtx.CompleteDeliveryLeg(ctx, db.CompleteDeliveryLegParams{
		ID: legID, CompanyID: companyID, Status: service.LegStatusDelivered,
	}); err != nil {
		return err
	}
	if err := a.ensurePartnerLegSettlementTx(ctx, qtx, leg); err != nil {
		return err
	}
	if _, err := qtx.InsertLegTimelineEvent(ctx, db.InsertLegTimelineEventParams{
		DeliveryID: deliveryID, CompanyID: companyID, LegID: &legID,
		Status: service.LegStatusDelivered, Note: pcStrPtr("Delivery confirmed with the receiver's code"),
		Source: service.TimelineSourceSystem, CustodianName: pcStrPtr(leg.OperatorName),
	}); err != nil {
		return err
	}
	return qtx.SetDeliveryCurrentLeg(ctx, db.SetDeliveryCurrentLegParams{ID: deliveryID, CurrentLegID: nil, CompanyID: companyID})
}

// flagStalePartnerLegs runs from the booking jobs ticker: every current leg
// past its expected time gets a "no recent update" flag and one in-app alert
// per company member. It only acts for companies with partner carriers on.
func (a *API) flagStalePartnerLegs(ctx context.Context) {
	legs, err := a.svc.Q.FlagStaleDeliveryLegs(ctx)
	if err != nil {
		a.log.Warn("could not flag stale delivery legs", "error", err)
		return
	}
	for _, leg := range legs {
		enabled, enabledErr := a.svc.Q.PartnerCarriersEnabledForCompany(ctx, leg.CompanyID)
		if enabledErr != nil || !enabled {
			continue
		}
		who := leg.OperatorName
		if strings.TrimSpace(who) == "" {
			who = "The current carrier"
		}
		body := fmt.Sprintf("%s has had no update on leg %d past its expected time. Update the shipment or contact the partner.", who, leg.Sequence)
		for _, userID := range a.companyMemberIDs(ctx, leg.CompanyID) {
			a.createNotification(ctx, userID, notifications.Input{
				Kind: "delivery_status", Title: "No recent update on a partner leg", Body: body,
				URL: "/dashboard/deliveries",
				Data: map[string]any{
					"delivery_id": leg.DeliveryID.String(), "leg_id": leg.ID.String(),
					"milestone": "no_recent_update",
				},
			})
		}
	}
	a.escalateStalePartnerLegs(ctx)
}
