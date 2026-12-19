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

	db "github.com/bol-platform/backend/internal/db/sqlc"
	"github.com/bol-platform/backend/internal/files"
	"github.com/bol-platform/backend/internal/service"
)

func validExceptionType(value string) bool {
	switch value {
	case "delay", "damage", "loss", "failed_delivery", "return":
		return true
	default:
		return false
	}
}

func validSettlementStatus(value string) bool {
	return value == "owed" || value == "paid" || value == "disputed"
}

func parseDateFilter(value string, endOfDay bool) (*time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	if parsed, err := time.Parse(time.RFC3339, value); err == nil {
		if endOfDay {
			parsed = parsed.Add(time.Second)
		}
		return &parsed, nil
	}
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return nil, err
	}
	if endOfDay {
		parsed = parsed.Add(24 * time.Hour)
	}
	return &parsed, nil
}

// ensurePartnerLegSettlementTx creates the primary "owed" ledger row for a
// partner-operated leg when it is missing. Self legs are never recorded.
func (a *API) ensurePartnerLegSettlementTx(ctx context.Context, q *db.Queries, leg db.DeliveryLeg) error {
	if leg.OperatorType != service.OperatorPartner || leg.PartnerID == nil {
		return nil
	}
	_, err := q.GetPrimaryLegSettlement(ctx, db.GetPrimaryLegSettlementParams{LegID: leg.ID, CompanyID: leg.CompanyID})
	if err == nil {
		return nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	_, err = q.CreateLegSettlement(ctx, db.CreateLegSettlementParams{
		CompanyID: leg.CompanyID, DeliveryID: leg.DeliveryID, LegID: leg.ID,
		PartnerID: leg.PartnerID, AmountMinor: int32(leg.AgreedCostMinor),
		Status: "owed", IsAdjustment: false,
	})
	return err
}

// markLegSettlementDisputedTx records a loss mid-leg: the partner leg cost
// defaults to disputed. A paid record is never changed.
func (a *API) markLegSettlementDisputedTx(ctx context.Context, q *db.Queries, leg db.DeliveryLeg, note string) error {
	if leg.OperatorType != service.OperatorPartner || leg.PartnerID == nil {
		return nil
	}
	existing, err := q.GetPrimaryLegSettlement(ctx, db.GetPrimaryLegSettlementParams{LegID: leg.ID, CompanyID: leg.CompanyID})
	if errors.Is(err, pgx.ErrNoRows) {
		_, err = q.CreateLegSettlement(ctx, db.CreateLegSettlementParams{
			CompanyID: leg.CompanyID, DeliveryID: leg.DeliveryID, LegID: leg.ID,
			PartnerID: leg.PartnerID, AmountMinor: int32(leg.AgreedCostMinor),
			Status: "disputed", IsAdjustment: false, Note: note,
		})
		return err
	}
	if err != nil {
		return err
	}
	if existing.Status == "paid" {
		return nil
	}
	_, err = q.SetLegSettlementStatus(ctx, db.SetLegSettlementStatusParams{
		ID: existing.ID, CompanyID: leg.CompanyID, Status: "disputed", Column4: note,
	})
	return err
}

// adaptLegSettlementOnOperatorChangeTx keeps the ledger in step with a carrier
// change before a leg starts. Owed rows are updated; paid or disputed rows stay
// untouched and a partner change adds a separate adjustment row.
func (a *API) adaptLegSettlementOnOperatorChangeTx(ctx context.Context, q *db.Queries, oldLeg db.DeliveryLeg, newOperatorType string, newPartnerID *uuid.UUID, newOperatorName string, newCost int64) error {
	if oldLeg.OperatorType != service.OperatorPartner {
		return nil
	}
	existing, err := q.GetPrimaryLegSettlement(ctx, db.GetPrimaryLegSettlementParams{LegID: oldLeg.ID, CompanyID: oldLeg.CompanyID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if existing.Status == "owed" {
		if newOperatorType != service.OperatorPartner {
			return q.DeleteOwedLegSettlement(ctx, db.DeleteOwedLegSettlementParams{LegID: oldLeg.ID, CompanyID: oldLeg.CompanyID})
		}
		_, err = q.UpdateLegSettlement(ctx, db.UpdateLegSettlementParams{
			ID: existing.ID, CompanyID: oldLeg.CompanyID, AmountMinor: int32(newCost),
			PartnerID: newPartnerID, Note: "Leg cost updated after carrier change to " + newOperatorName,
		})
		return err
	}
	if newOperatorType == service.OperatorPartner {
		_, err = q.CreateLegSettlement(ctx, db.CreateLegSettlementParams{
			CompanyID: oldLeg.CompanyID, DeliveryID: oldLeg.DeliveryID, LegID: oldLeg.ID,
			PartnerID: newPartnerID, AmountMinor: int32(newCost), Status: "owed", IsAdjustment: true,
			Note: fmt.Sprintf("Adjustment after carrier change to %s; earlier record kept", newOperatorName),
		})
		return err
	}
	return nil
}

func settlementDTO(row db.LegSettlement, partnerName, trackingCode string, legSequence int32, fromLabel, toLabel string) gin.H {
	return gin.H{
		"id": row.ID, "delivery_id": row.DeliveryID, "leg_id": row.LegID,
		"partner_id": row.PartnerID, "partner_name": partnerName,
		"amount_minor": row.AmountMinor, "status": row.Status,
		"is_adjustment": row.IsAdjustment, "note": row.Note,
		"marked_by": row.MarkedBy, "marked_at": row.MarkedAt, "paid_at": row.PaidAt,
		"created_at": row.CreatedAt, "updated_at": row.UpdatedAt,
		"tracking_code": trackingCode, "leg_sequence": legSequence,
		"from_label": fromLabel, "to_label": toLabel,
	}
}

func (a *API) listLegSettlements(c *gin.Context) {
	tenant, _ := currentTenant(c)
	if !a.partnerCarriersGate(c, tenant.CompanyID) {
		return
	}
	ctx := c.Request.Context()
	params := db.ListLegSettlementsParams{CompanyID: tenant.CompanyID}
	if raw := strings.TrimSpace(c.Query("partner_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			fail(c, http.StatusBadRequest, "invalid_partner", "That partner id is invalid.")
			return
		}
		params.PartnerID = &id
	}
	if raw := strings.TrimSpace(c.Query("status")); raw != "" {
		if !validSettlementStatus(raw) {
			fail(c, http.StatusBadRequest, "invalid_status", "Choose owed, paid or disputed.")
			return
		}
		params.Status = &raw
	}
	from, err := parseDateFilter(c.Query("from"), false)
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_date", "Use a valid start date.")
		return
	}
	to, err := parseDateFilter(c.Query("to"), true)
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_date", "Use a valid end date.")
		return
	}
	params.From, params.To = from, to
	rows, err := a.svc.Q.ListLegSettlements(ctx, params)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	items := make([]gin.H, 0, len(rows))
	for _, row := range rows {
		items = append(items, settlementDTO(db.LegSettlement{
			ID: row.ID, CompanyID: row.CompanyID, DeliveryID: row.DeliveryID, LegID: row.LegID,
			PartnerID: row.PartnerID, AmountMinor: row.AmountMinor, Status: row.Status,
			IsAdjustment: row.IsAdjustment, Note: row.Note, MarkedBy: row.MarkedBy,
			MarkedAt: row.MarkedAt, PaidAt: row.PaidAt, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		}, row.PartnerName, derefString(row.TrackingCode), row.LegSequence, row.FromLabel, row.ToLabel))
	}
	totals, err := a.svc.Q.SettlementTotalsByPartner(ctx, tenant.CompanyID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	totalItems := make([]gin.H, 0, len(totals))
	for _, total := range totals {
		totalItems = append(totalItems, gin.H{
			"partner_id": total.PartnerID, "partner_name": total.PartnerName,
			"owed_minor": total.OwedMinor, "paid_minor": total.PaidMinor, "disputed_minor": total.DisputedMinor,
		})
	}
	c.JSON(http.StatusOK, gin.H{"settlements": items, "totals_by_partner": totalItems})
}

func (a *API) createLegSettlement(c *gin.Context) {
	tenant, _ := currentTenant(c)
	if !a.partnerCarriersGate(c, tenant.CompanyID) {
		return
	}
	var req struct {
		LegID       string `json:"leg_id" binding:"required,uuid"`
		AmountMinor *int64 `json:"amount_minor" binding:"omitempty,gte=0"`
		Status      string `json:"status" binding:"omitempty,oneof=owed disputed"`
		Note        string `json:"note" binding:"max=1000"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_settlement", "Choose the leg and enter a valid amount.")
		return
	}
	ctx := c.Request.Context()
	legID, _ := uuid.Parse(req.LegID)
	leg, err := a.svc.Q.GetDeliveryLegByID(ctx, db.GetDeliveryLegByIDParams{ID: legID, CompanyID: tenant.CompanyID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusNotFound, "leg_not_found", "That leg was not found.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	if leg.OperatorType != service.OperatorPartner || leg.PartnerID == nil {
		fail(c, http.StatusUnprocessableEntity, "partner_leg_required", "Only partner-operated legs are recorded in the ledger.")
		return
	}
	amount := leg.AgreedCostMinor
	if req.AmountMinor != nil {
		amount = *req.AmountMinor
	}
	if amount < 0 || amount > int64(^uint32(0)>>1) {
		fail(c, http.StatusBadRequest, "invalid_settlement", "Enter a valid amount.")
		return
	}
	status := req.Status
	if status == "" {
		status = "owed"
	}
	note := strings.TrimSpace(req.Note)
	var saved db.LegSettlement
	err = pgx.BeginFunc(ctx, a.svc.DB, func(tx pgx.Tx) error {
		qtx := a.svc.Q.WithTx(tx)
		existing, findErr := qtx.GetPrimaryLegSettlement(ctx, db.GetPrimaryLegSettlementParams{LegID: leg.ID, CompanyID: tenant.CompanyID})
		if findErr == nil {
			if existing.Status != "owed" {
				return errSettlementLocked
			}
			if note == "" {
				note = existing.Note
			}
			updated, updateErr := qtx.UpdateLegSettlement(ctx, db.UpdateLegSettlementParams{
				ID: existing.ID, CompanyID: tenant.CompanyID, AmountMinor: int32(amount),
				PartnerID: leg.PartnerID, Note: note,
			})
			if updateErr != nil {
				return updateErr
			}
			saved = updated
			return nil
		}
		if !errors.Is(findErr, pgx.ErrNoRows) {
			return findErr
		}
		created, createErr := qtx.CreateLegSettlement(ctx, db.CreateLegSettlementParams{
			CompanyID: tenant.CompanyID, DeliveryID: leg.DeliveryID, LegID: leg.ID,
			PartnerID: leg.PartnerID, AmountMinor: int32(amount), Status: status,
			IsAdjustment: false, Note: note, MarkedBy: actorID(c),
		})
		if createErr != nil {
			return createErr
		}
		saved = created
		return nil
	})
	if errors.Is(err, errSettlementLocked) {
		fail(c, http.StatusConflict, "settlement_locked", "This leg already has a paid or disputed ledger record. Add an adjustment instead.")
		return
	}
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	a.svc.Audit(ctx, service.AuditEntry{
		ActorID: actorID(c), CompanyID: &tenant.CompanyID,
		Action: "company.leg_settlement_saved", EntityType: "delivery", EntityID: &leg.DeliveryID,
		Metadata: map[string]any{"leg_id": leg.ID, "settlement_id": saved.ID, "status": saved.Status, "amount_minor": saved.AmountMinor},
		IP:       c.ClientIP(), UserAgent: c.Request.UserAgent(),
	})
	c.JSON(http.StatusCreated, gin.H{"settlement": settlementDTO(saved, leg.OperatorName, "", leg.Sequence, leg.FromLabel, leg.ToLabel)})
}

var errSettlementLocked = errors.New("settlement is locked")

func (a *API) updateLegSettlement(c *gin.Context) {
	tenant, _ := currentTenant(c)
	if !a.partnerCarriersGate(c, tenant.CompanyID) {
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_settlement", "That settlement id is invalid.")
		return
	}
	var req struct {
		Status string     `json:"status" binding:"required,oneof=owed paid disputed"`
		Note   string     `json:"note" binding:"max=1000"`
		PaidAt *time.Time `json:"paid_at"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_settlement", "Choose owed, paid or disputed and add a note if needed.")
		return
	}
	ctx := c.Request.Context()
	existing, err := a.svc.Q.GetLegSettlement(ctx, db.GetLegSettlementParams{ID: id, CompanyID: tenant.CompanyID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusNotFound, "settlement_not_found", "That ledger record was not found.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	if existing.Status == "paid" {
		fail(c, http.StatusConflict, "paid_settlement_locked", "A paid ledger record cannot be changed. Add an adjustment instead.")
		return
	}
	note := strings.TrimSpace(req.Note)
	if note == "" && existing.Note != "" {
		note = existing.Note
	}
	updated, err := a.svc.Q.SetLegSettlementStatus(ctx, db.SetLegSettlementStatusParams{
		ID: id, CompanyID: tenant.CompanyID, Status: req.Status, Column4: note,
		MarkedBy: actorID(c), PaidAt: req.PaidAt,
	})
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	a.svc.Audit(ctx, service.AuditEntry{
		ActorID: actorID(c), CompanyID: &tenant.CompanyID,
		Action: "company.leg_settlement_status_updated", EntityType: "settlement", EntityID: &id,
		Metadata: map[string]any{"from": existing.Status, "to": req.Status},
		IP:       c.ClientIP(), UserAgent: c.Request.UserAgent(),
	})
	c.JSON(http.StatusOK, gin.H{"settlement": settlementDTO(updated, "", "", 0, "", "")})
}

func exceptionDTO(e db.LegException, legSequence int32) gin.H {
	photos := make([]string, 0, len(e.PhotoFileIds))
	for _, id := range e.PhotoFileIds {
		photos = append(photos, id.String())
	}
	return gin.H{
		"id": e.ID, "delivery_id": e.DeliveryID, "leg_id": e.LegID, "leg_sequence": legSequence,
		"custodian_name": e.CustodianName, "exception_type": e.ExceptionType,
		"note": e.Note, "photo_file_ids": photos, "status": e.Status, "fee_minor": e.FeeMinor,
		"reported_by": e.ReportedBy, "resolved_by": e.ResolvedBy, "resolved_at": e.ResolvedAt,
		"created_at": e.CreatedAt, "updated_at": e.UpdatedAt,
	}
}

func (a *API) listDeliveryExceptions(c *gin.Context) {
	tenant, _ := currentTenant(c)
	if !a.partnerCarriersGate(c, tenant.CompanyID) {
		return
	}
	deliveryID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_delivery", "That delivery id is invalid.")
		return
	}
	if _, err := a.svc.Q.GetPartnerCarrierDelivery(c.Request.Context(), db.GetPartnerCarrierDeliveryParams{ID: deliveryID, CompanyID: tenant.CompanyID}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusNotFound, "delivery_not_found", "That delivery was not found.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	rows, err := a.svc.Q.ListLegExceptionsByDelivery(c.Request.Context(), db.ListLegExceptionsByDeliveryParams{DeliveryID: deliveryID, CompanyID: tenant.CompanyID})
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	items := make([]gin.H, 0, len(rows))
	for _, row := range rows {
		items = append(items, exceptionDTO(db.LegException{
			ID: row.ID, CompanyID: row.CompanyID, DeliveryID: row.DeliveryID, LegID: row.LegID,
			CustodianName: row.CustodianName, ExceptionType: row.ExceptionType, Note: row.Note,
			PhotoFileIds: row.PhotoFileIds, Status: row.Status, FeeMinor: row.FeeMinor,
			ReportedBy: row.ReportedBy, ResolvedBy: row.ResolvedBy, ResolvedAt: row.ResolvedAt,
			CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		}, row.LegSequence))
	}
	c.JSON(http.StatusOK, gin.H{"exceptions": items})
}

func (a *API) createDeliveryException(c *gin.Context) {
	tenant, _ := currentTenant(c)
	if !a.partnerCarriersGate(c, tenant.CompanyID) {
		return
	}
	deliveryID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_delivery", "That delivery id is invalid.")
		return
	}
	var req struct {
		LegID         string   `json:"leg_id" binding:"required,uuid"`
		ExceptionType string   `json:"exception_type" binding:"required"`
		Note          string   `json:"note" binding:"max=1000"`
		PhotoFileIDs  []string `json:"photo_file_ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_exception", "Choose the leg, exception type and add a note.")
		return
	}
	if !validExceptionType(req.ExceptionType) {
		fail(c, http.StatusBadRequest, "invalid_exception", "Choose delay, damage, loss, failed delivery or return.")
		return
	}
	if len(req.PhotoFileIDs) > 5 {
		fail(c, http.StatusBadRequest, "invalid_photos", "Attach up to five photos.")
		return
	}
	ctx := c.Request.Context()
	delivery, err := a.svc.Q.GetDeliveryFull(ctx, deliveryID)
	if err != nil || delivery.CompanyID != tenant.CompanyID {
		if err == nil || errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusNotFound, "delivery_not_found", "That delivery was not found.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	legID, _ := uuid.Parse(req.LegID)
	leg, err := a.svc.Q.GetDeliveryLeg(ctx, db.GetDeliveryLegParams{ID: legID, DeliveryID: deliveryID, CompanyID: tenant.CompanyID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusNotFound, "leg_not_found", "That leg was not found on this shipment.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	photos := make([]uuid.UUID, 0, len(req.PhotoFileIDs))
	for _, raw := range req.PhotoFileIDs {
		parsed, parseErr := uuid.Parse(strings.TrimSpace(raw))
		if parseErr != nil {
			fail(c, http.StatusBadRequest, "invalid_photos", "Upload the exception photos again.")
			return
		}
		if a.svc.Files == nil {
			fail(c, http.StatusBadRequest, "invalid_photos", "Photo uploads are not available.")
			return
		}
		file, fileErr := a.svc.Files.Get(ctx, parsed)
		if fileErr != nil || file.CompanyID == nil || *file.CompanyID != tenant.CompanyID || file.Status != files.StatusUploaded {
			fail(c, http.StatusBadRequest, "invalid_photos", "Upload the exception photos for this company first.")
			return
		}
		photos = append(photos, parsed)
	}
	fee := int64(0)
	if req.ExceptionType == "failed_delivery" {
		fee = delivery.FailedDeliveryFeeMinor
	}
	note := strings.TrimSpace(req.Note)
	var created db.LegException
	err = pgx.BeginFunc(ctx, a.svc.DB, func(tx pgx.Tx) error {
		qtx := a.svc.Q.WithTx(tx)
		row, createErr := qtx.CreateLegException(ctx, db.CreateLegExceptionParams{
			CompanyID: tenant.CompanyID, DeliveryID: deliveryID, LegID: leg.ID,
			CustodianName: leg.OperatorName, ExceptionType: req.ExceptionType, Note: note,
			PhotoFileIds: photos, FeeMinor: int32(fee), ReportedBy: actorID(c),
		})
		if createErr != nil {
			return createErr
		}
		created = row
		if leg.CompletedAt == nil {
			if _, updateErr := qtx.UpdateDeliveryLegStatus(ctx, db.UpdateDeliveryLegStatusParams{
				ID: leg.ID, CompanyID: tenant.CompanyID, Status: service.LegStatusException,
			}); updateErr != nil {
				return updateErr
			}
			if leg.IsCurrent {
				if statusErr := qtx.UpdateCompanyDeliveryStatusOnly(ctx, db.UpdateCompanyDeliveryStatusOnlyParams{
					ID: deliveryID, CompanyID: tenant.CompanyID, Status: "exception",
				}); statusErr != nil {
					return statusErr
				}
			}
			eventNote := "Exception logged: " + strings.ReplaceAll(req.ExceptionType, "_", " ")
			if note != "" {
				eventNote += " — " + note
			}
			var firstPhoto *uuid.UUID
			if len(photos) > 0 {
				firstPhoto = &photos[0]
			}
			if _, eventErr := qtx.InsertLegTimelineEvent(ctx, db.InsertLegTimelineEventParams{
				DeliveryID: deliveryID, CompanyID: tenant.CompanyID, LegID: &leg.ID,
				Status: service.LegStatusException, Note: &eventNote, CreatedBy: actorID(c),
				Source: service.TimelineSourceProvider, CustodianName: pcStrPtr(leg.OperatorName),
				ProofFileID: firstPhoto,
			}); eventErr != nil {
				return eventErr
			}
		}
		if req.ExceptionType == "loss" && leg.OperatorType == service.OperatorPartner {
			return a.markLegSettlementDisputedTx(ctx, qtx, leg, "Loss exception reported on this leg")
		}
		return nil
	})
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	a.svc.Audit(ctx, service.AuditEntry{
		ActorID: actorID(c), CompanyID: &tenant.CompanyID,
		Action: "company.leg_exception_logged", EntityType: "delivery", EntityID: &deliveryID,
		Metadata: map[string]any{"leg_id": leg.ID, "exception_id": created.ID, "exception_type": req.ExceptionType, "fee_minor": created.FeeMinor},
		IP:       c.ClientIP(), UserAgent: c.Request.UserAgent(),
	})
	c.JSON(http.StatusCreated, gin.H{"exception": exceptionDTO(created, leg.Sequence)})
}

func (a *API) resolveDeliveryException(c *gin.Context) {
	tenant, _ := currentTenant(c)
	if !a.partnerCarriersGate(c, tenant.CompanyID) {
		return
	}
	deliveryID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_delivery", "That delivery id is invalid.")
		return
	}
	exceptionID, err := uuid.Parse(c.Param("exceptionId"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_exception", "That exception id is invalid.")
		return
	}
	var req struct {
		Status string `json:"status" binding:"required,oneof=open resolved"`
		Note   string `json:"note" binding:"max=1000"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_exception", "Choose open or resolved.")
		return
	}
	ctx := c.Request.Context()
	existing, err := a.svc.Q.GetLegException(ctx, db.GetLegExceptionParams{ID: exceptionID, CompanyID: tenant.CompanyID})
	if err != nil || existing.DeliveryID != deliveryID {
		if err == nil || errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusNotFound, "exception_not_found", "That exception was not found.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	resolvedBy := uuid.Nil
	if id := actorID(c); id != nil {
		resolvedBy = *id
	}
	updated, err := a.svc.Q.ResolveLegException(ctx, db.ResolveLegExceptionParams{
		ID: exceptionID, CompanyID: tenant.CompanyID, Status: req.Status,
		Column4: strings.TrimSpace(req.Note), Column5: resolvedBy,
	})
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	leg, _ := a.svc.Q.GetDeliveryLegByID(ctx, db.GetDeliveryLegByIDParams{ID: updated.LegID, CompanyID: tenant.CompanyID})
	a.svc.Audit(ctx, service.AuditEntry{
		ActorID: actorID(c), CompanyID: &tenant.CompanyID,
		Action: "company.leg_exception_updated", EntityType: "delivery", EntityID: &deliveryID,
		Metadata: map[string]any{"exception_id": exceptionID, "status": req.Status},
		IP:       c.ClientIP(), UserAgent: c.Request.UserAgent(),
	})
	c.JSON(http.StatusOK, gin.H{"exception": exceptionDTO(updated, leg.Sequence)})
}

func (a *API) partnerAnalytics(c *gin.Context) {
	tenant, _ := currentTenant(c)
	if !a.partnerCarriersGate(c, tenant.CompanyID) {
		return
	}
	rows, err := a.svc.Q.PartnerLegAnalytics(c.Request.Context(), tenant.CompanyID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	partners := make([]gin.H, 0, len(rows))
	var totals struct {
		LegsTotal      int64 `json:"legs_total"`
		LegsCompleted  int64 `json:"legs_completed"`
		LegsOpen       int64 `json:"legs_open"`
		LegsStale      int64 `json:"legs_stale"`
		PartnerCost    int64 `json:"partner_cost_minor"`
		Exceptions     int64 `json:"exceptions_total"`
		ExceptionsOpen int64 `json:"exceptions_open"`
		Revenue        int64 `json:"attributed_revenue_minor"`
		Margin         int64 `json:"attributed_margin_minor"`
	}
	for _, row := range rows {
		partners = append(partners, gin.H{
			"partner_id": row.PartnerID, "partner_name": row.PartnerName,
			"legs_total": row.LegsTotal, "legs_completed": row.LegsCompleted, "legs_open": row.LegsOpen,
			"legs_stale": row.LegsStale, "partner_cost_minor": row.PartnerCostMinor,
			"exceptions_total": row.ExceptionsTotal, "exceptions_open": row.ExceptionsOpen,
			"attributed_revenue_minor": row.AttributedRevenueMinor,
			"attributed_margin_minor":  row.AttributedMarginMinor,
		})
		totals.LegsTotal += row.LegsTotal
		totals.LegsCompleted += row.LegsCompleted
		totals.LegsOpen += row.LegsOpen
		totals.LegsStale += row.LegsStale
		totals.PartnerCost += row.PartnerCostMinor
		totals.Exceptions += row.ExceptionsTotal
		totals.ExceptionsOpen += row.ExceptionsOpen
		totals.Revenue += row.AttributedRevenueMinor
		totals.Margin += row.AttributedMarginMinor
	}
	c.JSON(http.StatusOK, gin.H{"partners": partners, "totals": gin.H{
		"legs_total": totals.LegsTotal, "legs_completed": totals.LegsCompleted, "legs_open": totals.LegsOpen,
		"legs_stale": totals.LegsStale, "partner_cost_minor": totals.PartnerCost,
		"exceptions_total": totals.Exceptions, "exceptions_open": totals.ExceptionsOpen,
		"attributed_revenue_minor": totals.Revenue, "attributed_margin_minor": totals.Margin,
	}})
}
