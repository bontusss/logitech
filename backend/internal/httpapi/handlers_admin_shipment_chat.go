package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/bol-platform/backend/internal/service"
)

// adminChatEvent describes one staff action on a shipment conversation. Every
// call writes a row to shipment_chat_admin_events and, when possible, to the
// global audit log.
type adminChatEvent struct {
	DeliveryID     uuid.UUID
	ConversationID *uuid.UUID
	MessageID      *uuid.UUID
	FlagID         *uuid.UUID
	Action         string
	Note           string
	Actor          chatParticipant
	Metadata       map[string]any
	ThrottleView   bool
}

func (a *API) logAdminChatEvent(c *gin.Context, ev adminChatEvent) {
	ctx := c.Request.Context()
	actorID := ev.Actor.UserID
	name := ev.Actor.Name
	email := ""
	role := ev.Actor.Role
	if user, ok := currentUser(c); ok {
		id := user.ID
		actorID = &id
		if strings.TrimSpace(user.FullName) != "" {
			name = user.FullName
		}
		email = user.Email
		if user.PlatformRole != nil {
			role = *user.PlatformRole
		}
	}

	if ev.ThrottleView && actorID != nil {
		var recent bool
		_ = a.svc.DB.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM shipment_chat_admin_events
				WHERE delivery_id = $1 AND actor_user_id = $2 AND action = 'viewed'
				  AND created_at > now() - interval '2 minutes'
			)`, ev.DeliveryID, *actorID).Scan(&recent)
		if recent {
			return
		}
	}

	metadata := []byte("{}")
	if len(ev.Metadata) > 0 {
		if encoded, err := json.Marshal(ev.Metadata); err == nil {
			metadata = encoded
		}
	}
	ip := c.ClientIP()
	userAgent := c.Request.UserAgent()
	if _, err := a.svc.DB.Exec(ctx, `
		INSERT INTO shipment_chat_admin_events
			(delivery_id, conversation_id, message_id, flag_id, actor_user_id,
			 actor_name, actor_email, actor_role, action, note, metadata, ip, user_agent)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`,
		ev.DeliveryID, ev.ConversationID, ev.MessageID, ev.FlagID, actorID,
		name, email, role, ev.Action, ev.Note, metadata, ip, userAgent,
	); err != nil {
		a.log.Warn("could not write shipment chat admin event", "error", err, "delivery_id", ev.DeliveryID, "action", ev.Action)
	}

	auditAction := "admin.shipment_chat_" + ev.Action
	deliveryID := ev.DeliveryID
	meta := map[string]any{"action": ev.Action}
	if ev.Note != "" {
		meta["note"] = ev.Note
	}
	if ev.MessageID != nil {
		meta["message_id"] = ev.MessageID.String()
	}
	if ev.FlagID != nil {
		meta["flag_id"] = ev.FlagID.String()
	}
	for key, value := range ev.Metadata {
		meta[key] = value
	}
	a.svc.Audit(ctx, service.AuditEntry{
		ActorID:    actorID,
		Action:     auditAction,
		EntityType: "delivery",
		EntityID:   &deliveryID,
		Metadata:   meta,
		IP:         ip,
		UserAgent:  userAgent,
	})
}

type adminChatListItem struct {
	ConversationID uuid.UUID  `json:"conversation_id"`
	DeliveryID     uuid.UUID  `json:"delivery_id"`
	Status         string     `json:"status"`
	CanSend        bool       `json:"can_send"`
	ClosedAt       *time.Time `json:"closed_at"`
	ReadOnlyAt     *time.Time `json:"read_only_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	TrackingCode   *string    `json:"tracking_code"`
	DeliveryStatus string     `json:"delivery_status"`
	RequestStatus  string     `json:"request_status"`
	ProviderName   string     `json:"provider_name"`
	CustomerName   *string    `json:"customer_name"`
	CustomerEmail  *string    `json:"customer_email"`
	SenderName     string     `json:"sender_name"`
	ReceiverName   string     `json:"receiver_name"`
	MessageCount   int        `json:"message_count"`
	OpenFlags      int        `json:"open_flags"`
	TotalFlags     int        `json:"total_flags"`
	LastMessage    *string    `json:"last_message"`
	LastMessageAt  *time.Time `json:"last_message_at"`
}

func (a *API) listAdminShipmentChats(c *gin.Context) {
	q := strings.TrimSpace(c.Query("q"))
	flaggedOnly := c.Query("flagged") == "1" || c.Query("flagged") == "true"
	limit := 100
	rows, err := a.svc.DB.Query(c.Request.Context(), `
		SELECT sc.id, sc.delivery_id, sc.status, sc.closed_at, sc.read_only_at, sc.updated_at,
		       d.tracking_code, d.status, d.request_status, co.name,
		       u.full_name, u.email::text, d.sender_name, d.receiver_name,
		       (SELECT count(*)::int FROM shipment_messages m WHERE m.conversation_id = sc.id),
		       (SELECT count(*)::int FROM shipment_chat_flags f WHERE f.delivery_id = d.id AND f.status = 'open'),
		       (SELECT count(*)::int FROM shipment_chat_flags f WHERE f.delivery_id = d.id),
		       lm.body, lm.created_at
		FROM shipment_conversations sc
		JOIN deliveries d ON d.id = sc.delivery_id
		JOIN companies co ON co.id = d.company_id
		LEFT JOIN users u ON u.id = d.customer_id
		LEFT JOIN LATERAL (
			SELECT m.body, m.created_at FROM shipment_messages m
			WHERE m.conversation_id = sc.id
			ORDER BY m.created_at DESC, m.id DESC
			LIMIT 1
		) lm ON true
		WHERE (
			$1 = ''
			OR d.id::text = $1
			OR COALESCE(d.tracking_code, '') ILIKE '%' || $1 || '%'
			OR co.name ILIKE '%' || $1 || '%'
			OR COALESCE(u.full_name, '') ILIKE '%' || $1 || '%'
			OR COALESCE(u.email::text, '') ILIKE '%' || $1 || '%'
			OR d.sender_name ILIKE '%' || $1 || '%'
			OR d.receiver_name ILIKE '%' || $1 || '%'
		)
		AND (
			NOT $2
			OR EXISTS (
				SELECT 1 FROM shipment_chat_flags f
				WHERE f.delivery_id = d.id AND f.status = 'open'
			)
		)
		ORDER BY (EXISTS (
			SELECT 1 FROM shipment_chat_flags f WHERE f.delivery_id = d.id AND f.status = 'open'
		)) DESC, sc.updated_at DESC
		LIMIT $3`, q, flaggedOnly, limit)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	defer rows.Close()

	items := make([]adminChatListItem, 0)
	for rows.Next() {
		var item adminChatListItem
		if err := rows.Scan(
			&item.ConversationID, &item.DeliveryID, &item.Status, &item.ClosedAt, &item.ReadOnlyAt, &item.UpdatedAt,
			&item.TrackingCode, &item.DeliveryStatus, &item.RequestStatus, &item.ProviderName,
			&item.CustomerName, &item.CustomerEmail, &item.SenderName, &item.ReceiverName,
			&item.MessageCount, &item.OpenFlags, &item.TotalFlags,
			&item.LastMessage, &item.LastMessageAt,
		); err != nil {
			a.handleServiceError(c, err)
			return
		}
		item.CanSend = item.Status != "read_only" && (item.ReadOnlyAt == nil || time.Now().Before(*item.ReadOnlyAt))
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		a.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"conversations": items})
}

type adminChatFlagDTO struct {
	ID             uuid.UUID  `json:"id"`
	ConversationID uuid.UUID  `json:"conversation_id"`
	DeliveryID     uuid.UUID  `json:"delivery_id"`
	MessageID      *uuid.UUID `json:"message_id"`
	Category       string     `json:"category"`
	Note           string     `json:"note"`
	Status         string     `json:"status"`
	FlaggedByName  string     `json:"flagged_by_name"`
	FlaggedByRole  string     `json:"flagged_by_role"`
	ResolvedByName string     `json:"resolved_by_name"`
	ResolutionNote string     `json:"resolution_note"`
	ResolvedAt     *time.Time `json:"resolved_at"`
	CreatedAt      time.Time  `json:"created_at"`
}

type adminChatEventDTO struct {
	ID         uuid.UUID      `json:"id"`
	ActorName  string         `json:"actor_name"`
	ActorEmail string         `json:"actor_email"`
	ActorRole  string         `json:"actor_role"`
	Action     string         `json:"action"`
	Note       string         `json:"note"`
	MessageID  *uuid.UUID     `json:"message_id"`
	FlagID     *uuid.UUID     `json:"flag_id"`
	Metadata   map[string]any `json:"metadata"`
	IP         string         `json:"ip"`
	UserAgent  string         `json:"user_agent"`
	CreatedAt  time.Time      `json:"created_at"`
}

func (a *API) adminChatConversationByDelivery(ctx context.Context, deliveryID uuid.UUID) (uuid.UUID, shipmentConversationRow, error) {
	var conv shipmentConversationRow
	err := a.svc.DB.QueryRow(ctx, `
		SELECT id, delivery_id, status, closed_at, read_only_at
		FROM shipment_conversations WHERE delivery_id = $1`, deliveryID,
	).Scan(&conv.ID, &conv.DeliveryID, &conv.Status, &conv.ClosedAt, &conv.ReadOnlyAt)
	if err != nil {
		return uuid.Nil, conv, err
	}
	return conv.ID, a.refreshConversationState(ctx, conv), nil
}

func (a *API) loadAdminChatFlags(ctx context.Context, deliveryID uuid.UUID) ([]adminChatFlagDTO, error) {
	rows, err := a.svc.DB.Query(ctx, `
		SELECT id, conversation_id, delivery_id, message_id, category, note, status,
		       flagged_by_name, flagged_by_role, resolved_by_name, resolution_note,
		       resolved_at, created_at
		FROM shipment_chat_flags
		WHERE delivery_id = $1
		ORDER BY (status = 'open') DESC, created_at DESC`, deliveryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	flags := make([]adminChatFlagDTO, 0)
	for rows.Next() {
		var flag adminChatFlagDTO
		if err := rows.Scan(
			&flag.ID, &flag.ConversationID, &flag.DeliveryID, &flag.MessageID, &flag.Category, &flag.Note, &flag.Status,
			&flag.FlaggedByName, &flag.FlaggedByRole, &flag.ResolvedByName, &flag.ResolutionNote,
			&flag.ResolvedAt, &flag.CreatedAt,
		); err != nil {
			return nil, err
		}
		flags = append(flags, flag)
	}
	return flags, rows.Err()
}

func (a *API) loadAdminChatEvents(ctx context.Context, deliveryID uuid.UUID) ([]adminChatEventDTO, error) {
	rows, err := a.svc.DB.Query(ctx, `
		SELECT id, actor_name, actor_email, actor_role, action, note, message_id, flag_id,
		       metadata, ip, user_agent, created_at
		FROM shipment_chat_admin_events
		WHERE delivery_id = $1
		ORDER BY created_at DESC
		LIMIT 100`, deliveryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	events := make([]adminChatEventDTO, 0)
	for rows.Next() {
		var event adminChatEventDTO
		var metadata []byte
		if err := rows.Scan(
			&event.ID, &event.ActorName, &event.ActorEmail, &event.ActorRole, &event.Action, &event.Note,
			&event.MessageID, &event.FlagID, &metadata, &event.IP, &event.UserAgent, &event.CreatedAt,
		); err != nil {
			return nil, err
		}
		event.Metadata = map[string]any{}
		if len(metadata) > 0 {
			_ = json.Unmarshal(metadata, &event.Metadata)
		}
		events = append(events, event)
	}
	return events, rows.Err()
}

func (a *API) getAdminShipmentChat(c *gin.Context) {
	deliveryID, err := uuid.Parse(c.Param("deliveryId"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_delivery", "That shipment id is invalid.")
		return
	}
	ctx := c.Request.Context()
	d, err := a.loadDeliveryForChat(ctx, deliveryID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusNotFound, "delivery_not_found", "That shipment could not be found.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	if d.CustomerID == nil {
		fail(c, http.StatusNotFound, "chat_unavailable", "This shipment has no customer account, so chat is not available.")
		return
	}
	_, conv, err := a.adminChatConversationByDelivery(ctx, deliveryID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusNotFound, "chat_not_started", "This shipment has no conversation yet.")
			return
		}
		a.handleServiceError(c, err)
		return
	}

	user, _ := currentUser(c)
	userID := user.ID
	p := chatParticipant{
		Role:         "support",
		UserID:       &userID,
		Name:         user.FullName,
		CanIntervene: user.PlatformRole != nil && *user.PlatformRole != "support",
	}
	messages, unread, err := a.loadShipmentChatMessages(ctx, d, conv, p)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	flags, err := a.loadAdminChatFlags(ctx, deliveryID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	a.logAdminChatEvent(c, adminChatEvent{
		DeliveryID:     d.ID,
		ConversationID: &conv.ID,
		Action:         "viewed",
		Actor:          p,
		ThrottleView:   true,
	})
	events, err := a.loadAdminChatEvents(ctx, deliveryID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}

	canSend := conversationCanSend(conv) && p.CanIntervene
	roleLabel := "Support"
	if user.PlatformRole != nil {
		roleLabel = *user.PlatformRole
	}
	c.JSON(http.StatusOK, gin.H{
		"delivery": gin.H{
			"id":             d.ID,
			"tracking_code":  d.TrackingCode,
			"status":         d.Status,
			"request_status": d.RequestStatus,
			"provider_name":  d.ProviderName,
			"customer_name":  d.CustomerName,
			"customer_email": d.CustomerEmail,
			"driver_name":    d.DriverName,
			"has_driver":     d.AssignedDriverID != nil,
			"reference":      shipmentChatReference(d),
		},
		"conversation": chatConversationDTO{
			ID:         conv.ID,
			DeliveryID: d.ID,
			Status:     conv.Status,
			CanSend:    canSend,
			ClosedAt:   conv.ClosedAt,
			ReadOnlyAt: conv.ReadOnlyAt,
		},
		"messages": messages,
		"unread":   unread,
		"flags":    flags,
		"events":   events,
		"me": gin.H{
			"role":          "support",
			"role_label":    roleLabel,
			"name":          user.FullName,
			"can_intervene": p.CanIntervene,
			"can_moderate":  true,
		},
		"permissions": gin.H{
			"can_moderate":  true,
			"can_intervene": p.CanIntervene,
		},
	})
}

func (a *API) createAdminChatFlag(c *gin.Context) {
	deliveryID, err := uuid.Parse(c.Param("deliveryId"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_delivery", "That shipment id is invalid.")
		return
	}
	var req struct {
		MessageID string `json:"message_id"`
		Category  string `json:"category"`
		Note      string `json:"note" binding:"max=1000"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_flag", "Choose a reason and add a short note.")
		return
	}
	category := strings.TrimSpace(req.Category)
	if category == "" {
		category = "other"
	}
	switch category {
	case "delivery_issue", "cancellation", "payment", "complaint", "abuse", "other":
	default:
		fail(c, http.StatusBadRequest, "invalid_flag", "Choose a valid flag reason.")
		return
	}
	note := strings.TrimSpace(req.Note)

	ctx := c.Request.Context()
	conversationID, _, err := a.adminChatConversationByDelivery(ctx, deliveryID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusNotFound, "chat_not_started", "This shipment has no conversation yet.")
			return
		}
		a.handleServiceError(c, err)
		return
	}

	var messageID *uuid.UUID
	if value := strings.TrimSpace(req.MessageID); value != "" {
		parsed, parseErr := uuid.Parse(value)
		if parseErr != nil {
			fail(c, http.StatusBadRequest, "invalid_flag", "That message id is invalid.")
			return
		}
		var belongs bool
		if err := a.svc.DB.QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM shipment_messages WHERE id = $1 AND conversation_id = $2)`,
			parsed, conversationID).Scan(&belongs); err != nil {
			a.handleServiceError(c, err)
			return
		}
		if !belongs {
			fail(c, http.StatusBadRequest, "invalid_flag", "That message is not part of this conversation.")
			return
		}
		messageID = &parsed
	}

	user, _ := currentUser(c)
	role := "platform"
	if user.PlatformRole != nil {
		role = *user.PlatformRole
	}
	var flagID uuid.UUID
	err = a.svc.DB.QueryRow(ctx, `
		INSERT INTO shipment_chat_flags
			(conversation_id, delivery_id, message_id, category, note, flagged_by, flagged_by_name, flagged_by_role)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id`,
		conversationID, deliveryID, messageID, category, note, user.ID, user.FullName, role,
	).Scan(&flagID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			fail(c, http.StatusConflict, "already_flagged", "This is already flagged for investigation.")
			return
		}
		a.handleServiceError(c, err)
		return
	}

	actorID := user.ID
	action := "flagged_conversation"
	meta := map[string]any{"category": category}
	if messageID != nil {
		action = "flagged_message"
		meta["category"] = category
	}
	a.logAdminChatEvent(c, adminChatEvent{
		DeliveryID:     deliveryID,
		ConversationID: &conversationID,
		MessageID:      messageID,
		FlagID:         &flagID,
		Action:         action,
		Note:           note,
		Actor:          chatParticipant{Role: "support", UserID: &actorID, Name: user.FullName},
		Metadata:       meta,
	})

	flag := adminChatFlagDTO{
		ID:             flagID,
		ConversationID: conversationID,
		DeliveryID:     deliveryID,
		MessageID:      messageID,
		Category:       category,
		Note:           note,
		Status:         "open",
		FlaggedByName:  user.FullName,
		FlaggedByRole:  role,
		CreatedAt:      time.Now(),
	}
	c.JSON(http.StatusCreated, gin.H{"flag": flag})
}

func (a *API) updateAdminChatFlag(c *gin.Context) {
	flagID, err := uuid.Parse(c.Param("flagId"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_flag", "That flag id is invalid.")
		return
	}
	var req struct {
		Status         string `json:"status" binding:"required"`
		ResolutionNote string `json:"resolution_note" binding:"max=1000"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_flag", "Choose how to close this flag.")
		return
	}
	status := strings.TrimSpace(req.Status)
	switch status {
	case "resolved", "dismissed", "open":
	default:
		fail(c, http.StatusBadRequest, "invalid_flag", "Choose resolved, dismissed or open.")
		return
	}
	note := strings.TrimSpace(req.ResolutionNote)
	if (status == "resolved" || status == "dismissed") && note == "" {
		fail(c, http.StatusBadRequest, "resolution_note_required", "Add a short note that explains this decision.")
		return
	}

	ctx := c.Request.Context()
	var deliveryID, conversationID uuid.UUID
	var messageID *uuid.UUID
	var currentStatus string
	err = a.svc.DB.QueryRow(ctx, `
		SELECT delivery_id, conversation_id, message_id, status
		FROM shipment_chat_flags WHERE id = $1`, flagID,
	).Scan(&deliveryID, &conversationID, &messageID, &currentStatus)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusNotFound, "flag_not_found", "That flag could not be found.")
			return
		}
		a.handleServiceError(c, err)
		return
	}

	user, _ := currentUser(c)
	var resolvedBy *uuid.UUID
	resolvedByName := ""
	var resolvedAt *time.Time
	if status == "resolved" || status == "dismissed" {
		id := user.ID
		resolvedBy = &id
		resolvedByName = user.FullName
		now := time.Now()
		resolvedAt = &now
	}
	_, err = a.svc.DB.Exec(ctx, `
		UPDATE shipment_chat_flags
		SET status = $2, resolved_by = $3, resolved_by_name = $4, resolution_note = $5,
		    resolved_at = $6, updated_at = now()
		WHERE id = $1`, flagID, status, resolvedBy, resolvedByName, note, resolvedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			fail(c, http.StatusConflict, "already_flagged", "This is already flagged for investigation.")
			return
		}
		a.handleServiceError(c, err)
		return
	}

	action := "flag_" + status
	if status == "open" {
		action = "flag_reopened"
	}
	actorID := user.ID
	a.logAdminChatEvent(c, adminChatEvent{
		DeliveryID:     deliveryID,
		ConversationID: &conversationID,
		MessageID:      messageID,
		FlagID:         &flagID,
		Action:         action,
		Note:           note,
		Actor:          chatParticipant{Role: "support", UserID: &actorID, Name: user.FullName},
	})
	c.JSON(http.StatusOK, gin.H{"flag": gin.H{
		"id":               flagID,
		"status":           status,
		"resolution_note":  note,
		"resolved_by_name": resolvedByName,
		"resolved_at":      resolvedAt,
	}})
}
