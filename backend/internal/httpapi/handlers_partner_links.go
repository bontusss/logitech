package httpapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bol-platform/backend/internal/auth"
	db "github.com/bol-platform/backend/internal/db/sqlc"
	"github.com/bol-platform/backend/internal/notifications"
	"github.com/bol-platform/backend/internal/service"
)

const partnerLegLinkTTL = 7 * 24 * time.Hour

var errLinkAlreadyUsed = errors.New("partner link already used")

func partnerLegLinkState(link db.PartnerLegLink) string {
	now := time.Now()
	switch {
	case link.RevokedAt != nil:
		return "revoked"
	case link.UsedAt != nil:
		return "used"
	case !link.ExpiresAt.After(now):
		return "expired"
	default:
		return "active"
	}
}

func failPartnerLinkState(c *gin.Context, state string) {
	switch state {
	case "revoked":
		fail(c, http.StatusGone, "link_revoked", "This link was cancelled by the provider.")
	case "used":
		fail(c, http.StatusGone, "link_used", "This link has already been used.")
	case "expired":
		fail(c, http.StatusGone, "link_expired", "This link has expired. Ask the provider for a new link.")
	default:
		fail(c, http.StatusNotFound, "link_not_found", "That link was not found.")
	}
}

func canReport(can []string, action string) bool {
	for _, value := range can {
		if strings.EqualFold(strings.TrimSpace(value), action) {
			return true
		}
	}
	return false
}

// lookupPartnerLegLink resolves the raw token to an active link and its leg.
func (a *API) lookupPartnerLegLink(c *gin.Context) (db.PartnerLegLink, db.DeliveryLeg, bool) {
	raw := strings.TrimSpace(c.Param("token"))
	if raw == "" {
		fail(c, http.StatusNotFound, "link_not_found", "That link was not found.")
		return db.PartnerLegLink{}, db.DeliveryLeg{}, false
	}
	link, err := a.svc.Q.GetPartnerLegLinkByHash(c.Request.Context(), auth.HashToken(raw))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusNotFound, "link_not_found", "That link was not found.")
			return db.PartnerLegLink{}, db.DeliveryLeg{}, false
		}
		a.handleServiceError(c, err)
		return db.PartnerLegLink{}, db.DeliveryLeg{}, false
	}
	if state := partnerLegLinkState(link); state != "active" {
		failPartnerLinkState(c, state)
		return db.PartnerLegLink{}, db.DeliveryLeg{}, false
	}
	leg, err := a.svc.Q.GetDeliveryLegByID(c.Request.Context(), db.GetDeliveryLegByIDParams{ID: link.LegID, CompanyID: link.CompanyID})
	if err != nil {
		a.handleServiceError(c, err)
		return db.PartnerLegLink{}, db.DeliveryLeg{}, false
	}
	return link, leg, true
}

// publicPartnerLegPayload returns only what a partner needs: their leg cities,
// status, the shipment reference and the waybill. No customer details, address
// or money values.
func (a *API) publicPartnerLegPayload(ctx context.Context, link db.PartnerLegLink, leg db.DeliveryLeg) gin.H {
	var trackingCode, deliveryStatus string
	_ = a.svc.DB.QueryRow(ctx, `
		SELECT COALESCE(tracking_code, ''), status FROM deliveries
		WHERE id = $1 AND company_id = $2`, link.DeliveryID, link.CompanyID).Scan(&trackingCode, &deliveryStatus)
	waybill := ""
	_ = a.svc.DB.QueryRow(ctx, `
		SELECT waybill_reference FROM leg_handovers
		WHERE to_leg_id = $1 AND delivery_id = $2
		ORDER BY created_at DESC LIMIT 1`, leg.ID, link.DeliveryID).Scan(&waybill)
	canReceive := leg.IsCurrent && leg.CompletedAt == nil && leg.StartedAt == nil && canReport(link.CanReport, "received")
	canDeliver := leg.IsCurrent && leg.CompletedAt == nil && canReport(link.CanReport, "delivered")
	return gin.H{
		"reference":         trackingCode,
		"delivery_status":   deliveryStatus,
		"state":             "active",
		"expires_at":        link.ExpiresAt,
		"received_at":       link.ReceivedAt,
		"waybill_reference": waybill,
		"leg": gin.H{
			"sequence":     leg.Sequence,
			"from":         leg.FromLabel,
			"to":           leg.ToLabel,
			"operator":     leg.OperatorName,
			"status":       leg.Status,
			"is_current":   leg.IsCurrent,
			"started_at":   leg.StartedAt,
			"completed_at": leg.CompletedAt,
			"can_receive":  canReceive,
			"can_deliver":  canDeliver,
		},
	}
}

func (a *API) createPartnerLegLink(c *gin.Context) {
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
	leg, err := a.svc.Q.GetDeliveryLeg(ctx, db.GetDeliveryLegParams{ID: legID, DeliveryID: deliveryID, CompanyID: tenant.CompanyID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusNotFound, "leg_not_found", "That leg was not found on this shipment.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	if leg.OperatorType != service.OperatorPartner {
		fail(c, http.StatusUnprocessableEntity, "partner_leg_required", "Share links only for partner-operated legs.")
		return
	}
	if leg.CompletedAt != nil {
		fail(c, http.StatusConflict, "leg_completed", "This leg is already complete. A link is not needed.")
		return
	}
	raw, hash, err := auth.GenerateOpaqueToken()
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	expiresAt := time.Now().Add(partnerLegLinkTTL)
	link, err := a.svc.Q.UpsertPartnerLegLink(ctx, db.UpsertPartnerLegLinkParams{
		CompanyID: tenant.CompanyID, DeliveryID: deliveryID, LegID: legID,
		TokenHash: hash, ExpiresAt: expiresAt,
	})
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	a.svc.Audit(ctx, service.AuditEntry{
		ActorID: actorID(c), CompanyID: &tenant.CompanyID,
		Action: "company.partner_leg_link_created", EntityType: "delivery", EntityID: &deliveryID,
		Metadata: map[string]any{"leg_id": legID, "expires_at": expiresAt},
		IP:       c.ClientIP(), UserAgent: c.Request.UserAgent(),
	})
	url := strings.TrimRight(a.cfg.AppURL, "/") + "/partner-leg/" + raw
	c.JSON(http.StatusOK, gin.H{
		"link": gin.H{
			"id": link.ID, "leg_id": link.LegID, "token": raw, "url": url, "expires_at": link.ExpiresAt,
		},
	})
}

func (a *API) revokePartnerLegLink(c *gin.Context) {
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
	ctx := c.Request.Context()
	revoked, err := a.svc.Q.RevokePartnerLegLink(ctx, db.RevokePartnerLegLinkParams{LegID: legID, CompanyID: tenant.CompanyID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusNotFound, "link_not_found", "This leg has no active link.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	a.svc.Audit(ctx, service.AuditEntry{
		ActorID: actorID(c), CompanyID: &tenant.CompanyID,
		Action: "company.partner_leg_link_revoked", EntityType: "delivery", EntityID: &deliveryID,
		Metadata: map[string]any{"leg_id": legID},
		IP:       c.ClientIP(), UserAgent: c.Request.UserAgent(),
	})
	c.JSON(http.StatusOK, gin.H{"revoked": true, "leg_id": revoked.LegID, "revoked_at": revoked.RevokedAt})
}

func (a *API) getPublicPartnerLeg(c *gin.Context) {
	link, leg, ok := a.lookupPartnerLegLink(c)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, a.publicPartnerLegPayload(c.Request.Context(), link, leg))
}

func (a *API) notifyProviderPartnerUpdate(ctx context.Context, companyID, deliveryID uuid.UUID, leg db.DeliveryLeg, event, waybill string) {
	body := fmt.Sprintf("%s reported leg %d (%s to %s) as %s using the partner link.",
		leg.OperatorName, leg.Sequence, leg.FromLabel, leg.ToLabel, event)
	if strings.TrimSpace(waybill) != "" {
		body += " Waybill " + strings.TrimSpace(waybill) + "."
	}
	for _, userID := range a.companyMemberIDs(ctx, companyID) {
		a.createNotification(ctx, userID, notifications.Input{
			Kind:  "delivery_status",
			Title: fmt.Sprintf("Partner update on leg %d", leg.Sequence),
			Body:  body,
			URL:   "/dashboard/deliveries?booking=" + deliveryID.String(),
			Data: map[string]any{
				"delivery_id": deliveryID.String(), "leg_id": leg.ID.String(),
				"event": event, "source": "partner_link", "milestone": "partner_reported",
			},
		})
	}
}

func (a *API) receivePublicPartnerLeg(c *gin.Context) {
	link, leg, ok := a.lookupPartnerLegLink(c)
	if !ok {
		return
	}
	if !canReport(link.CanReport, "received") {
		fail(c, http.StatusForbidden, "link_action_not_allowed", "This link cannot start the leg.")
		return
	}
	if !leg.IsCurrent || leg.CompletedAt != nil {
		fail(c, http.StatusConflict, "leg_not_current", "This leg is not waiting for a handover right now.")
		return
	}
	if leg.StartedAt != nil {
		fail(c, http.StatusConflict, "leg_already_started", "This leg has already started.")
		return
	}
	ctx := c.Request.Context()
	status := service.LegStatusInTransit
	if leg.Sequence == 1 {
		status = service.LegStatusPickedUp
	}
	note := "Received by partner via link"
	var updated db.DeliveryLeg
	err := pgx.BeginFunc(ctx, a.svc.DB, func(tx pgx.Tx) error {
		qtx := a.svc.Q.WithTx(tx)
		now := time.Now()
		expected := service.ComputeExpectedBy(now,
			numericToFloat64(leg.EstimatedDurationHours), numericToFloat64(leg.HandoverBufferHours))
		started, startErr := qtx.StartDeliveryLeg(ctx, db.StartDeliveryLegParams{
			ID: leg.ID, CompanyID: link.CompanyID, Status: status, ExpectedBy: &expected,
		})
		if startErr != nil {
			return startErr
		}
		updated = started
		if mapped, ok := service.DeliveryStatusForLeg(status); ok {
			if err := qtx.UpdateCompanyDeliveryStatusOnly(ctx, db.UpdateCompanyDeliveryStatusOnlyParams{
				ID: link.DeliveryID, CompanyID: link.CompanyID, Status: mapped,
			}); err != nil {
				return err
			}
		}
		if _, err := qtx.InsertLegTimelineEvent(ctx, db.InsertLegTimelineEventParams{
			DeliveryID: link.DeliveryID, CompanyID: link.CompanyID, LegID: &leg.ID,
			Status: status, Note: &note, Source: service.TimelineSourcePartner,
			CustodianName: pcStrPtr(leg.OperatorName),
		}); err != nil {
			return err
		}
		_, err := qtx.MarkPartnerLegLinkReceived(ctx, link.ID)
		return err
	})
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	a.svc.Audit(ctx, service.AuditEntry{
		CompanyID: &link.CompanyID, Action: "partner_link.leg_received", EntityType: "delivery", EntityID: &link.DeliveryID,
		Metadata: map[string]any{"leg_id": leg.ID, "source": "partner_link"},
		IP:       c.ClientIP(), UserAgent: c.Request.UserAgent(),
	})
	a.handleLegStatusMilestones(ctx, link.CompanyID, link.DeliveryID, updated, status)
	a.notifyProviderPartnerUpdate(ctx, link.CompanyID, link.DeliveryID, leg, "received", "")
	refreshed, _ := a.svc.Q.GetPartnerLegLinkByHash(ctx, link.TokenHash)
	c.JSON(http.StatusOK, a.publicPartnerLegPayload(ctx, refreshed, updated))
}

func (a *API) deliverPublicPartnerLeg(c *gin.Context) {
	link, leg, ok := a.lookupPartnerLegLink(c)
	if !ok {
		return
	}
	if !canReport(link.CanReport, "delivered") {
		fail(c, http.StatusForbidden, "link_action_not_allowed", "This link cannot complete the leg.")
		return
	}
	if !leg.IsCurrent || leg.CompletedAt != nil {
		fail(c, http.StatusConflict, "leg_not_current", "This leg is not active right now.")
		return
	}
	var req struct {
		WaybillReference string `json:"waybill_reference" binding:"max=120"`
		DeliveryCode     string `json:"delivery_code" binding:"max=12"`
		RecipientName    string `json:"recipient_name" binding:"max=120"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_delivery_submit", "Enter the waybill or delivery reference number.")
		return
	}
	ctx := c.Request.Context()
	waybill := strings.TrimSpace(req.WaybillReference)
	if waybill == "" {
		fail(c, http.StatusUnprocessableEntity, "waybill_required", "Enter the waybill or delivery reference number.")
		return
	}
	legs, err := a.svc.Q.ListDeliveryLegs(ctx, db.ListDeliveryLegsParams{DeliveryID: link.DeliveryID, CompanyID: link.CompanyID})
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	index := -1
	for i := range legs {
		if legs[i].ID == leg.ID {
			index = i
			break
		}
	}
	if index == -1 {
		fail(c, http.StatusNotFound, "leg_not_found", "That leg was not found on this shipment.")
		return
	}
	isLast := index == len(legs)-1

	if isLast {
		// Final delivery still needs the receiver's 6-digit code. The partner
		// enters it on the link page after the receiver reads it out.
		code := strings.TrimSpace(req.DeliveryCode)
		if code == "" {
			fail(c, http.StatusUnprocessableEntity, "delivery_code_required", "Enter the receiver's six-digit delivery code to complete the final leg.")
			return
		}
		result, verifyErr := a.completeVerifiedDelivery(ctx, link.DeliveryID, &link.CompanyID, code, nil, "", strings.TrimSpace(req.RecipientName), "partner_link")
		if verifyErr != nil {
			a.handleDeliveryVerificationError(c, verifyErr)
			return
		}
		if _, useErr := a.svc.Q.MarkPartnerLegLinkUsed(ctx, link.ID); useErr != nil && !errors.Is(useErr, pgx.ErrNoRows) {
			a.log.Warn("could not mark partner link used", "link_id", link.ID, "error", useErr)
		}
		a.svc.Audit(ctx, service.AuditEntry{
			CompanyID: &link.CompanyID, Action: "partner_link.leg_delivered", EntityType: "delivery", EntityID: &link.DeliveryID,
			Metadata: map[string]any{"leg_id": leg.ID, "waybill_reference": waybill, "source": "partner_link", "final": true},
			IP:       c.ClientIP(), UserAgent: c.Request.UserAgent(),
		})
		a.notifyProviderPartnerUpdate(ctx, link.CompanyID, link.DeliveryID, leg, "delivered", waybill)
		result["link_used"] = true
		c.JSON(http.StatusOK, result)
		return
	}

	nextLeg := legs[index+1]
	if nextLeg.IsCurrent || nextLeg.StartedAt != nil {
		fail(c, http.StatusConflict, "handover_already_recorded", "The next leg has already started. Record handovers in order.")
		return
	}
	note := "Handed over to " + nextLeg.OperatorName + " by " + leg.OperatorName + " via partner link · Waybill " + waybill
	err = pgx.BeginFunc(ctx, a.svc.DB, func(tx pgx.Tx) error {
		qtx := a.svc.Q.WithTx(tx)
		if _, useErr := qtx.MarkPartnerLegLinkUsed(ctx, link.ID); useErr != nil {
			if errors.Is(useErr, pgx.ErrNoRows) {
				return errLinkAlreadyUsed
			}
			return useErr
		}
		if _, closeErr := qtx.CloseDeliveryLeg(ctx, db.CloseDeliveryLegParams{ID: leg.ID, CompanyID: link.CompanyID}); closeErr != nil {
			return closeErr
		}
		if err := a.ensurePartnerLegSettlementTx(ctx, qtx, leg); err != nil {
			return err
		}
		if _, createErr := qtx.CreateLegHandover(ctx, db.CreateLegHandoverParams{
			DeliveryID: link.DeliveryID, CompanyID: link.CompanyID,
			FromLegID: leg.ID, ToLegID: nextLeg.ID,
			FromOperatorName: leg.OperatorName, ToOperatorName: nextLeg.OperatorName,
			HandedOverAt: time.Now().UTC(), Location: "", WaybillReference: waybill,
			PartnerTrackingUrl: "", RecordedBy: nil,
		}); createErr != nil {
			return createErr
		}
		if err := qtx.ClearCurrentDeliveryLeg(ctx, db.ClearCurrentDeliveryLegParams{DeliveryID: link.DeliveryID, CompanyID: link.CompanyID}); err != nil {
			return err
		}
		if err := qtx.MarkDeliveryLegCurrent(ctx, db.MarkDeliveryLegCurrentParams{ID: nextLeg.ID, CompanyID: link.CompanyID}); err != nil {
			return err
		}
		if err := qtx.SetDeliveryCurrentLeg(ctx, db.SetDeliveryCurrentLegParams{ID: link.DeliveryID, CurrentLegID: &nextLeg.ID, CompanyID: link.CompanyID}); err != nil {
			return err
		}
		if err := qtx.UpdateCompanyDeliveryStatusOnly(ctx, db.UpdateCompanyDeliveryStatusOnlyParams{
			ID: link.DeliveryID, CompanyID: link.CompanyID, Status: "in_transit",
		}); err != nil {
			return err
		}
		_, err := qtx.InsertLegTimelineEvent(ctx, db.InsertLegTimelineEventParams{
			DeliveryID: link.DeliveryID, CompanyID: link.CompanyID, LegID: &nextLeg.ID,
			Status: service.LegStatusInTransit, Note: &note, Source: service.TimelineSourcePartner,
			CustodianName: pcStrPtr(nextLeg.OperatorName), WaybillReference: &waybill,
		})
		return err
	})
	if errors.Is(err, errLinkAlreadyUsed) {
		fail(c, http.StatusGone, "link_used", "This link has already been used.")
		return
	}
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	a.svc.Audit(ctx, service.AuditEntry{
		CompanyID: &link.CompanyID, Action: "partner_link.leg_delivered", EntityType: "delivery", EntityID: &link.DeliveryID,
		Metadata: map[string]any{"leg_id": leg.ID, "waybill_reference": waybill, "source": "partner_link", "next_leg_id": nextLeg.ID},
		IP:       c.ClientIP(), UserAgent: c.Request.UserAgent(),
	})
	if nextLeg.OperatorType == service.OperatorPartner {
		a.notifyShipmentMilestone(ctx, link.CompanyID, link.DeliveryID, milestoneHandedToPartner, map[string]string{
			"carrier": nextLeg.OperatorName, "waybill": waybill,
		})
	}
	a.notifyProviderPartnerUpdate(ctx, link.CompanyID, link.DeliveryID, leg, "delivered and handed over", waybill)
	c.JSON(http.StatusOK, gin.H{
		"ok": true, "link_used": true, "delivered": true,
		"handed_over_to": nextLeg.OperatorName,
	})
}

// platformAdminIDs returns every active platform account for escalation alerts.
func (a *API) platformAdminIDs(ctx context.Context) []uuid.UUID {
	rows, err := a.svc.DB.Query(ctx, `
		SELECT id FROM users
		WHERE account_type = 'platform' AND platform_role IS NOT NULL AND status = 'active' AND deleted_at IS NULL`)
	if err != nil {
		a.log.Warn("could not load platform admins for alert", "error", err)
		return nil
	}
	defer rows.Close()
	ids := []uuid.UUID{}
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err == nil {
			ids = append(ids, id)
		}
	}
	return ids
}

// escalateStalePartnerLegs escalates flagged legs that stayed without update
// past the grace period, and alerts platform admins once per leg.
func (a *API) escalateStalePartnerLegs(ctx context.Context) {
	legs, err := a.svc.Q.FlagEscalatedDeliveryLegs(ctx)
	if err != nil {
		a.log.Warn("could not escalate stale delivery legs", "error", err)
		return
	}
	if len(legs) == 0 {
		return
	}
	admins := a.platformAdminIDs(ctx)
	for _, leg := range legs {
		enabled, enabledErr := a.svc.Q.PartnerCarriersEnabledForCompany(ctx, leg.CompanyID)
		if enabledErr != nil || !enabled {
			continue
		}
		body := fmt.Sprintf("%s leg %d for %s has no update past the grace period. Contact the company or check the shipment.",
			leg.OperatorName, leg.Sequence, leg.CompanyName)
		for _, adminID := range admins {
			a.createNotification(ctx, adminID, notifications.Input{
				Kind:  "delivery_status",
				Title: "Partner leg overdue",
				Body:  body,
				URL:   "/admin/partner-carriers/stale",
				Data: map[string]any{
					"delivery_id": leg.DeliveryID.String(), "leg_id": leg.ID.String(),
					"company_id": leg.CompanyID.String(), "milestone": "stale_escalated",
				},
			})
		}
	}
}

func (a *API) adminListStalePartnerLegs(c *gin.Context) {
	rows, err := a.svc.Q.ListEscalatedDeliveryLegs(c.Request.Context())
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	items := make([]gin.H, 0, len(rows))
	for _, row := range rows {
		items = append(items, gin.H{
			"id": row.ID, "delivery_id": row.DeliveryID, "company_id": row.CompanyID,
			"company_name": row.CompanyName, "tracking_code": derefString(row.TrackingCode),
			"sequence": row.Sequence, "operator_name": row.OperatorName, "operator_type": row.OperatorType,
			"from_label": row.FromLabel, "to_label": row.ToLabel, "status": row.Status,
			"started_at": row.StartedAt, "expected_by": row.ExpectedBy,
			"reporting_stale_flagged_at": row.ReportingStaleFlaggedAt,
			"reporting_escalated_at":     row.ReportingEscalatedAt,
		})
	}
	c.JSON(http.StatusOK, gin.H{"legs": items})
}
