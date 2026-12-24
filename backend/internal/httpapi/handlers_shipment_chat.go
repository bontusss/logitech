package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/jackc/pgx/v5"

	"github.com/bol-platform/backend/internal/chat"
	db "github.com/bol-platform/backend/internal/db/sqlc"
	"github.com/bol-platform/backend/internal/files"
	"github.com/bol-platform/backend/internal/notifications"
	"github.com/bol-platform/backend/internal/storage"
)

var (
	errChatUnavailable = errors.New("shipment chat is not available for this shipment")
	errChatNotOpen     = errors.New("shipment chat opens when the shipment is confirmed")
	errChatReadOnly    = errors.New("shipment chat is read-only")
	errChatForbidden   = errors.New("not a participant in this shipment chat")
)

type chatDeliveryContext struct {
	ID               uuid.UUID
	CompanyID        uuid.UUID
	CustomerID       *uuid.UUID
	AssignedDriverID *uuid.UUID
	Status           string
	RequestStatus    string
	TrackingCode     *string
	ProviderName     string
	CustomerName     *string
	CustomerEmail    *string
	DriverName       *string
}

type chatParticipant struct {
	Role     string // customer | provider | support | driver
	UserID   *uuid.UUID
	DriverID *uuid.UUID
	Name     string
	// CanIntervene is true for platform admins and false for support staff.
	// Support staff get read-only access unless an admin sends a reply.
	CanIntervene bool
}

func (p chatParticipant) userKey() string {
	if p.DriverID != nil {
		return "driver:" + p.DriverID.String()
	}
	if p.UserID != nil {
		return "user:" + p.UserID.String()
	}
	return "anonymous"
}

func (p chatParticipant) isSender(senderUserID, senderDriverID *uuid.UUID) bool {
	if p.UserID != nil && senderUserID != nil && *p.UserID == *senderUserID {
		return true
	}
	if p.DriverID != nil && senderDriverID != nil && *p.DriverID == *senderDriverID {
		return true
	}
	return false
}

type shipmentConversationRow struct {
	ID         uuid.UUID
	DeliveryID uuid.UUID
	Status     string
	ClosedAt   *time.Time
	ReadOnlyAt *time.Time
}

type chatReadDTO struct {
	UserID   *uuid.UUID `json:"user_id"`
	DriverID *uuid.UUID `json:"driver_id"`
	Name     string     `json:"name"`
	Role     string     `json:"role"`
	ReadAt   time.Time  `json:"read_at"`
}

type chatMessageDTO struct {
	ID                    uuid.UUID     `json:"id"`
	ConversationID        uuid.UUID     `json:"conversation_id"`
	DeliveryID            uuid.UUID     `json:"delivery_id"`
	SenderUserID          *uuid.UUID    `json:"sender_user_id"`
	SenderDriverID        *uuid.UUID    `json:"sender_driver_id"`
	SenderRole            string        `json:"sender_role"`
	SenderName            string        `json:"sender_name"`
	Body                  string        `json:"body"`
	AttachmentURL         *string       `json:"attachment_url"`
	AttachmentName        *string       `json:"attachment_name"`
	AttachmentContentType *string       `json:"attachment_content_type"`
	AttachmentSizeBytes   *int64        `json:"attachment_size_bytes"`
	CreatedAt             time.Time     `json:"created_at"`
	ReadBy                []chatReadDTO `json:"read_by"`
	Mine                  bool          `json:"mine"`
}

type chatConversationDTO struct {
	ID         uuid.UUID  `json:"id"`
	DeliveryID uuid.UUID  `json:"delivery_id"`
	Status     string     `json:"status"`
	CanSend    bool       `json:"can_send"`
	ClosedAt   *time.Time `json:"closed_at"`
	ReadOnlyAt *time.Time `json:"read_only_at"`
}

func (a *API) loadDeliveryForChat(ctx context.Context, deliveryID uuid.UUID) (chatDeliveryContext, error) {
	var d chatDeliveryContext
	err := a.svc.DB.QueryRow(ctx, `
		SELECT d.id, d.company_id, d.customer_id, d.assigned_driver_id, d.status, d.request_status,
		       d.tracking_code, c.name, u.full_name, u.email::text, dp.full_name
		FROM deliveries d
		JOIN companies c ON c.id = d.company_id
		LEFT JOIN users u ON u.id = d.customer_id
		LEFT JOIN driver_profiles dp ON dp.id = d.assigned_driver_id
		WHERE d.id = $1`, deliveryID).Scan(
		&d.ID, &d.CompanyID, &d.CustomerID, &d.AssignedDriverID, &d.Status, &d.RequestStatus,
		&d.TrackingCode, &d.ProviderName, &d.CustomerName, &d.CustomerEmail, &d.DriverName,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return d, pgx.ErrNoRows
	}
	return d, err
}

func (a *API) resolveUserChatParticipant(ctx context.Context, user db.User, d chatDeliveryContext) (chatParticipant, error) {
	if user.AccountType == "platform" && user.PlatformRole != nil {
		userID := user.ID
		return chatParticipant{
			Role:         "support",
			UserID:       &userID,
			Name:         user.FullName,
			CanIntervene: *user.PlatformRole != "support",
		}, nil
	}
	if d.CustomerID != nil && *d.CustomerID == user.ID {
		userID := user.ID
		return chatParticipant{Role: "customer", UserID: &userID, Name: user.FullName}, nil
	}
	var isProvider bool
	if err := a.svc.DB.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM companies c
			WHERE c.id = $1 AND c.owner_user_id = $2 AND c.deleted_at IS NULL
		) OR EXISTS (
			SELECT 1 FROM company_members m
			WHERE m.company_id = $1 AND m.user_id = $2 AND m.status = 'active' AND m.deleted_at IS NULL
		)`, d.CompanyID, user.ID).Scan(&isProvider); err != nil {
		return chatParticipant{}, err
	}
	if isProvider {
		userID := user.ID
		return chatParticipant{Role: "provider", UserID: &userID, Name: user.FullName}, nil
	}
	return chatParticipant{}, errChatForbidden
}

func deliveryChatEligible(d chatDeliveryContext) bool {
	switch d.RequestStatus {
	case "awaiting_payment", "confirmed":
		return true
	}
	switch d.Status {
	case "assigned", "picked_up", "in_transit", "out_for_delivery", "delivered", "cancelled", "delivery_failed", "returned":
		return true
	}
	return false
}

func (a *API) failChatUnavailable(c *gin.Context, err error) {
	if errors.Is(err, errChatNotOpen) {
		fail(c, http.StatusConflict, "chat_not_open", "Chat opens when the provider confirms the shipment.")
		return
	}
	fail(c, http.StatusNotFound, "chat_unavailable", "This shipment has no customer account, so chat is not available.")
}

func (a *API) ensureShipmentConversation(ctx context.Context, d chatDeliveryContext) (shipmentConversationRow, error) {
	if d.CustomerID == nil {
		return shipmentConversationRow{}, errChatUnavailable
	}
	if !deliveryChatEligible(d) {
		return shipmentConversationRow{}, errChatNotOpen
	}
	var conv shipmentConversationRow
	err := a.svc.DB.QueryRow(ctx, `
		INSERT INTO shipment_conversations (delivery_id, company_id, customer_id)
		VALUES ($1, $2, $3)
		ON CONFLICT (delivery_id) DO UPDATE
			SET customer_id = COALESCE(shipment_conversations.customer_id, EXCLUDED.customer_id),
			    updated_at = now()
		RETURNING id, delivery_id, status, closed_at, read_only_at`,
		d.ID, d.CompanyID, *d.CustomerID,
	).Scan(&conv.ID, &conv.DeliveryID, &conv.Status, &conv.ClosedAt, &conv.ReadOnlyAt)
	if errors.Is(err, pgx.ErrNoRows) {
		// ON CONFLICT DO UPDATE with no change returns no row; fall back to a read.
		err = a.svc.DB.QueryRow(ctx, `
			SELECT id, delivery_id, status, closed_at, read_only_at
			FROM shipment_conversations WHERE delivery_id = $1`, d.ID,
		).Scan(&conv.ID, &conv.DeliveryID, &conv.Status, &conv.ClosedAt, &conv.ReadOnlyAt)
	}
	if err != nil {
		return conv, err
	}
	return a.refreshConversationState(ctx, conv), nil
}

// refreshConversationState moves a grace-period conversation to read-only once
// the grace window has ended.
func (a *API) refreshConversationState(ctx context.Context, conv shipmentConversationRow) shipmentConversationRow {
	if conv.Status != "read_only" && conv.ReadOnlyAt != nil && !time.Now().Before(*conv.ReadOnlyAt) {
		conv.Status = "read_only"
		_, _ = a.svc.DB.Exec(ctx, `UPDATE shipment_conversations SET status = 'read_only', updated_at = now() WHERE id = $1`, conv.ID)
	}
	return conv
}

func conversationCanSend(conv shipmentConversationRow) bool {
	if conv.Status == "read_only" {
		return false
	}
	if conv.ReadOnlyAt != nil && !time.Now().Before(*conv.ReadOnlyAt) {
		return false
	}
	return true
}

func (a *API) loadShipmentChatMessages(ctx context.Context, d chatDeliveryContext, conv shipmentConversationRow, p chatParticipant) ([]chatMessageDTO, int, error) {
	rows, err := a.svc.DB.Query(ctx, `
		SELECT * FROM (
			SELECT m.id, m.conversation_id, m.sender_user_id, m.sender_driver_id, m.sender_role,
			       COALESCE(u.full_name, dp.full_name, 'BOL support') AS sender_name,
			       m.body, m.attachment_url, m.attachment_name, m.attachment_content_type,
			       m.attachment_size_bytes, m.created_at
			FROM shipment_messages m
			LEFT JOIN users u ON u.id = m.sender_user_id
			LEFT JOIN driver_profiles dp ON dp.id = m.sender_driver_id
			WHERE m.conversation_id = $1
			ORDER BY m.created_at DESC, m.id DESC
			LIMIT 200
		) latest
		ORDER BY created_at ASC, id ASC`, conv.ID)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	messages := make([]chatMessageDTO, 0)
	index := make(map[uuid.UUID]*chatMessageDTO)
	for rows.Next() {
		var msg chatMessageDTO
		if err := rows.Scan(
			&msg.ID, &msg.ConversationID, &msg.SenderUserID, &msg.SenderDriverID, &msg.SenderRole,
			&msg.SenderName, &msg.Body, &msg.AttachmentURL, &msg.AttachmentName,
			&msg.AttachmentContentType, &msg.AttachmentSizeBytes, &msg.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		msg.DeliveryID = d.ID
		msg.Mine = p.isSender(msg.SenderUserID, msg.SenderDriverID)
		msg.ReadBy = []chatReadDTO{}
		messages = append(messages, msg)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	for i := range messages {
		index[messages[i].ID] = &messages[i]
	}

	readRows, err := a.svc.DB.Query(ctx, `
		SELECT r.message_id, r.user_id, r.driver_id, r.read_at,
		       COALESCE(u.full_name, dp.full_name, 'Participant') AS name,
		       CASE
		         WHEN r.driver_id IS NOT NULL THEN 'driver'
		         WHEN u.platform_role IS NOT NULL THEN 'support'
		         ELSE 'participant'
		       END
		FROM shipment_message_reads r
		JOIN shipment_messages m ON m.id = r.message_id
		LEFT JOIN users u ON u.id = r.user_id
		LEFT JOIN driver_profiles dp ON dp.id = r.driver_id
		WHERE m.conversation_id = $1
		ORDER BY r.read_at ASC`, conv.ID)
	if err != nil {
		return nil, 0, err
	}
	defer readRows.Close()
	for readRows.Next() {
		var messageID uuid.UUID
		var read chatReadDTO
		if err := readRows.Scan(&messageID, &read.UserID, &read.DriverID, &read.ReadAt, &read.Name, &read.Role); err != nil {
			return nil, 0, err
		}
		// Do not list the reader's own read row; "Seen" means another person read it.
		if (p.UserID != nil && read.UserID != nil && *p.UserID == *read.UserID) ||
			(p.DriverID != nil && read.DriverID != nil && *p.DriverID == *read.DriverID) {
			continue
		}
		if msg, ok := index[messageID]; ok {
			msg.ReadBy = append(msg.ReadBy, read)
		}
	}
	if err := readRows.Err(); err != nil {
		return nil, 0, err
	}

	unread, err := a.countChatUnread(ctx, conv.ID, p)
	if err != nil {
		return nil, 0, err
	}
	return messages, unread, nil
}

func (a *API) countChatUnread(ctx context.Context, conversationID uuid.UUID, p chatParticipant) (int, error) {
	var unread int
	err := a.svc.DB.QueryRow(ctx, `
		SELECT count(*)::int
		FROM shipment_messages m
		WHERE m.conversation_id = $1
		  AND m.sender_user_id IS DISTINCT FROM $2
		  AND m.sender_driver_id IS DISTINCT FROM $3
		  AND NOT EXISTS (
			SELECT 1 FROM shipment_message_reads r
			WHERE r.message_id = m.id
			  AND (($2::uuid IS NOT NULL AND r.user_id = $2) OR ($3::uuid IS NOT NULL AND r.driver_id = $3))
		  )`, conversationID, p.UserID, p.DriverID).Scan(&unread)
	return unread, err
}

type chatMessageInput struct {
	Body                  string
	AttachmentURL         string
	AttachmentName        string
	AttachmentContentType string
	AttachmentSizeBytes   int64
}

func (a *API) insertShipmentChatMessage(ctx context.Context, conv shipmentConversationRow, p chatParticipant, input chatMessageInput) (chatMessageDTO, error) {
	var id uuid.UUID
	var createdAt time.Time
	err := a.svc.DB.QueryRow(ctx, `
		INSERT INTO shipment_messages
			(conversation_id, sender_user_id, sender_driver_id, sender_role, body,
			 attachment_url, attachment_name, attachment_content_type, attachment_size_bytes)
		VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), NULLIF($7, ''), NULLIF($8, ''), NULLIF($9::bigint, 0))
		RETURNING id, created_at`,
		conv.ID, p.UserID, p.DriverID, p.Role, input.Body,
		input.AttachmentURL, input.AttachmentName, input.AttachmentContentType, input.AttachmentSizeBytes,
	).Scan(&id, &createdAt)
	if err != nil {
		return chatMessageDTO{}, err
	}
	if p.UserID != nil {
		_, _ = a.svc.DB.Exec(ctx, `INSERT INTO shipment_message_reads (message_id, user_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, id, *p.UserID)
	} else if p.DriverID != nil {
		_, _ = a.svc.DB.Exec(ctx, `INSERT INTO shipment_message_reads (message_id, driver_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, id, *p.DriverID)
	}
	_, _ = a.svc.DB.Exec(ctx, `UPDATE shipment_conversations SET updated_at = now() WHERE id = $1`, conv.ID)

	msg := chatMessageDTO{
		ID:             id,
		ConversationID: conv.ID,
		SenderUserID:   p.UserID,
		SenderDriverID: p.DriverID,
		SenderRole:     p.Role,
		SenderName:     p.Name,
		Body:           input.Body,
		CreatedAt:      createdAt,
		ReadBy:         []chatReadDTO{},
		Mine:           true,
	}
	if input.AttachmentURL != "" {
		url := input.AttachmentURL
		msg.AttachmentURL = &url
		if input.AttachmentName != "" {
			name := input.AttachmentName
			msg.AttachmentName = &name
		}
		if input.AttachmentContentType != "" {
			contentType := input.AttachmentContentType
			msg.AttachmentContentType = &contentType
		}
		if input.AttachmentSizeBytes > 0 {
			size := input.AttachmentSizeBytes
			msg.AttachmentSizeBytes = &size
		}
	}
	return msg, nil
}

func shipmentChatReference(d chatDeliveryContext) string {
	if d.TrackingCode != nil && strings.TrimSpace(*d.TrackingCode) != "" {
		return strings.TrimSpace(*d.TrackingCode)
	}
	return "REQ-" + strings.ToUpper(d.ID.String()[:8])
}

func messagePreview(msg chatMessageDTO) string {
	body := strings.TrimSpace(msg.Body)
	if body == "" {
		if msg.AttachmentURL != nil {
			return "Sent an image"
		}
		return "New message"
	}
	if len(body) > 140 {
		body = body[:137] + "…"
	}
	return body
}

func (a *API) publishShipmentChat(ctx context.Context, deliveryID uuid.UUID, eventType string, data any) {
	if a.chatHub == nil {
		return
	}
	a.chatHub.Publish(ctx, deliveryID, chat.Event{Type: eventType, Data: data})
}

func (a *API) notifyShipmentChatMessage(ctx context.Context, d chatDeliveryContext, msg chatMessageDTO, sender chatParticipant) {
	if a.svc.Notifications == nil {
		return
	}
	ref := shipmentChatReference(d)
	preview := messagePreview(msg)
	title := "New message about shipment " + ref

	notifyUser := func(userID uuid.UUID, url string) {
		if sender.UserID != nil && *sender.UserID == userID {
			return
		}
		if _, err := a.svc.Notifications.Create(ctx, userID, notifications.Input{
			Kind:  "shipment_chat",
			Title: title,
			Body:  preview,
			URL:   url,
			Data: map[string]any{
				"delivery_id":  d.ID.String(),
				"message_id":   msg.ID.String(),
				"conversation": msg.ConversationID.String(),
				"sender_role":  msg.SenderRole,
				"sender_name":  msg.SenderName,
			},
		}); err != nil {
			a.log.Warn("could not create shipment chat notification", "error", err, "user_id", userID)
		}
	}

	if d.CustomerID != nil {
		notifyUser(*d.CustomerID, "/dashboard/customer/shipments?chat="+d.ID.String())
	}

	rows, err := a.svc.DB.Query(ctx, `
		SELECT owner_user_id FROM companies WHERE id = $1 AND deleted_at IS NULL
		UNION
		SELECT user_id FROM company_members
		WHERE company_id = $1 AND status = 'active' AND deleted_at IS NULL`, d.CompanyID)
	if err != nil {
		a.log.Warn("could not load shipment chat provider recipients", "error", err, "company_id", d.CompanyID)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var userID uuid.UUID
		if err := rows.Scan(&userID); err == nil {
			notifyUser(userID, "/dashboard/deliveries?chat="+d.ID.String())
		}
	}
}

func (a *API) markConversationRead(ctx context.Context, conv shipmentConversationRow, p chatParticipant) (int64, error) {
	if p.UserID != nil {
		tag, err := a.svc.DB.Exec(ctx, `
			INSERT INTO shipment_message_reads (message_id, user_id)
			SELECT m.id, $2 FROM shipment_messages m
			WHERE m.conversation_id = $1
			  AND m.sender_user_id IS DISTINCT FROM $2
			  AND NOT EXISTS (
				SELECT 1 FROM shipment_message_reads r
				WHERE r.message_id = m.id AND r.user_id = $2
			  )
			ON CONFLICT DO NOTHING`, conv.ID, *p.UserID)
		if err != nil {
			return 0, err
		}
		return tag.RowsAffected(), nil
	}
	if p.DriverID != nil {
		tag, err := a.svc.DB.Exec(ctx, `
			INSERT INTO shipment_message_reads (message_id, driver_id)
			SELECT m.id, $2 FROM shipment_messages m
			WHERE m.conversation_id = $1
			  AND m.sender_driver_id IS DISTINCT FROM $2
			  AND NOT EXISTS (
				SELECT 1 FROM shipment_message_reads r
				WHERE r.message_id = m.id AND r.driver_id = $2
			  )
			ON CONFLICT DO NOTHING`, conv.ID, *p.DriverID)
		if err != nil {
			return 0, err
		}
		return tag.RowsAffected(), nil
	}
	return 0, nil
}

// chatRequestUser authenticates a WebSocket handshake. Browsers cannot set an
// Authorization header on WebSocket requests, so a ?token= query parameter is
// accepted alongside the access cookie.
func (a *API) chatRequestUser(c *gin.Context) (db.User, bool) {
	raw := strings.TrimSpace(c.Query("token"))
	if raw == "" {
		raw = accessTokenFromRequest(c)
	}
	if raw == "" {
		return db.User{}, false
	}
	claims, err := a.auth.Parse(raw)
	if err != nil {
		return db.User{}, false
	}
	if a.svc.IsAccessTokenRevoked(c.Request.Context(), claims.ID) {
		return db.User{}, false
	}
	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return db.User{}, false
	}
	user, err := a.svc.Q.GetUserByID(c.Request.Context(), userID)
	if err != nil || user.Status != "active" {
		return db.User{}, false
	}
	return user, true
}

// resolveChatActor loads the delivery, checks participation and returns the
// conversation for a chat request. It writes an error response when it fails.
func chatDeliveryIDParam(c *gin.Context) string {
	if value := strings.TrimSpace(c.Param("deliveryId")); value != "" {
		return value
	}
	return strings.TrimSpace(c.Param("id"))
}

func (a *API) resolveChatActor(c *gin.Context) (chatDeliveryContext, chatParticipant, shipmentConversationRow, bool) {
	deliveryID, err := uuid.Parse(chatDeliveryIDParam(c))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_delivery", "That shipment id is invalid.")
		return chatDeliveryContext{}, chatParticipant{}, shipmentConversationRow{}, false
	}
	d, err := a.loadDeliveryForChat(c.Request.Context(), deliveryID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusNotFound, "delivery_not_found", "That shipment could not be found.")
			return chatDeliveryContext{}, chatParticipant{}, shipmentConversationRow{}, false
		}
		a.handleServiceError(c, err)
		return chatDeliveryContext{}, chatParticipant{}, shipmentConversationRow{}, false
	}

	var p chatParticipant
	if c.Param("token") != "" {
		identity, ok := a.driverIdentityOrFail(c)
		if !ok {
			return chatDeliveryContext{}, chatParticipant{}, shipmentConversationRow{}, false
		}
		if d.CompanyID != identity.CompanyID || d.AssignedDriverID == nil || *d.AssignedDriverID != identity.DriverID {
			fail(c, http.StatusForbidden, "chat_forbidden", "You are not assigned to this shipment.")
			return chatDeliveryContext{}, chatParticipant{}, shipmentConversationRow{}, false
		}
		driverID := identity.DriverID
		p = chatParticipant{Role: "driver", DriverID: &driverID, Name: identity.FullName}
	} else {
		user, ok := currentUser(c)
		if !ok {
			user, ok = a.chatRequestUser(c)
		}
		if !ok {
			fail(c, http.StatusUnauthorized, "unauthenticated", "Sign in to continue.")
			return chatDeliveryContext{}, chatParticipant{}, shipmentConversationRow{}, false
		}
		resolved, err := a.resolveUserChatParticipant(c.Request.Context(), user, d)
		if err != nil {
			if errors.Is(err, errChatForbidden) {
				fail(c, http.StatusForbidden, "chat_forbidden", "You do not have access to this shipment chat.")
				return chatDeliveryContext{}, chatParticipant{}, shipmentConversationRow{}, false
			}
			a.handleServiceError(c, err)
			return chatDeliveryContext{}, chatParticipant{}, shipmentConversationRow{}, false
		}
		p = resolved
	}

	conv, err := a.ensureShipmentConversation(c.Request.Context(), d)
	if err != nil {
		if errors.Is(err, errChatUnavailable) || errors.Is(err, errChatNotOpen) {
			a.failChatUnavailable(c, err)
			return chatDeliveryContext{}, chatParticipant{}, shipmentConversationRow{}, false
		}
		a.handleServiceError(c, err)
		return chatDeliveryContext{}, chatParticipant{}, shipmentConversationRow{}, false
	}
	return d, p, conv, true
}

func (a *API) getShipmentChat(c *gin.Context) {
	d, p, conv, ok := a.resolveChatActor(c)
	if !ok {
		return
	}
	messages, unread, err := a.loadShipmentChatMessages(c.Request.Context(), d, conv, p)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	roleLabel := "Shipper"
	switch p.Role {
	case "provider":
		roleLabel = "Provider"
	case "driver":
		roleLabel = "Driver"
	case "support":
		roleLabel = "BOL support"
	}
	canSend := conversationCanSend(conv) && (p.Role != "support" || p.CanIntervene)
	if p.Role == "support" {
		a.logAdminChatEvent(c, adminChatEvent{
			DeliveryID:     d.ID,
			ConversationID: &conv.ID,
			Action:         "viewed",
			Actor:          p,
			ThrottleView:   true,
		})
	}
	c.JSON(http.StatusOK, gin.H{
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
		"me": gin.H{
			"role":          p.Role,
			"role_label":    roleLabel,
			"name":          p.Name,
			"can_intervene": p.CanIntervene,
		},
		"participants": gin.H{
			"provider_name": d.ProviderName,
			"customer_name": d.CustomerName,
			"driver_name":   d.DriverName,
			"has_driver":    d.AssignedDriverID != nil,
		},
		"reference": shipmentChatReference(d),
	})
}

func (a *API) sendShipmentChatMessage(c *gin.Context) {
	d, p, conv, ok := a.resolveChatActor(c)
	if !ok {
		return
	}
	if p.Role == "support" && !p.CanIntervene {
		fail(c, http.StatusForbidden, "chat_intervention_forbidden", "Support accounts have read-only access. Ask an admin to reply in this chat.")
		return
	}
	if !conversationCanSend(conv) {
		msg := "This shipment is closed and the chat is now read-only."
		if conv.ReadOnlyAt != nil {
			msg = "This shipment is closed. You can still read the chat, but it is now read-only."
		}
		fail(c, http.StatusConflict, "chat_read_only", msg)
		return
	}
	var req struct {
		Body                  string `json:"body" binding:"max=4000"`
		AttachmentURL         string `json:"attachment_url" binding:"max=1000"`
		AttachmentName        string `json:"attachment_name" binding:"max=240"`
		AttachmentContentType string `json:"attachment_content_type" binding:"max=120"`
		AttachmentSizeBytes   int64  `json:"attachment_size_bytes"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_message", "Write a message or attach an image.")
		return
	}
	body := strings.TrimSpace(req.Body)
	attachmentURL := strings.TrimSpace(req.AttachmentURL)
	if body == "" && attachmentURL == "" {
		fail(c, http.StatusBadRequest, "invalid_message", "Write a message or attach an image.")
		return
	}
	if attachmentURL != "" {
		if a.svc.Files == nil || !a.svc.Files.AcceptsUploadURL(attachmentURL) {
			fail(c, http.StatusBadRequest, "invalid_attachment", "Upload the image with the chat uploader and try again.")
			return
		}
	}
	msg, err := a.insertShipmentChatMessage(c.Request.Context(), conv, p, chatMessageInput{
		Body:                  body,
		AttachmentURL:         attachmentURL,
		AttachmentName:        strings.TrimSpace(req.AttachmentName),
		AttachmentContentType: strings.TrimSpace(req.AttachmentContentType),
		AttachmentSizeBytes:   req.AttachmentSizeBytes,
	})
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	a.publishShipmentChat(c.Request.Context(), d.ID, "message.created", gin.H{"message": msg})
	a.notifyShipmentChatMessage(c.Request.Context(), d, msg, p)
	if p.Role == "support" {
		a.logAdminChatEvent(c, adminChatEvent{
			DeliveryID:     d.ID,
			ConversationID: &conv.ID,
			MessageID:      &msg.ID,
			Action:         "message_sent",
			Actor:          p,
			Metadata:       map[string]any{"intervention": true},
		})
	}
	c.JSON(http.StatusCreated, gin.H{"message": msg})
}

func (a *API) markShipmentChatRead(c *gin.Context) {
	d, p, conv, ok := a.resolveChatActor(c)
	if !ok {
		return
	}
	marked, err := a.markConversationRead(c.Request.Context(), conv, p)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	if marked > 0 {
		a.publishShipmentChat(c.Request.Context(), d.ID, "message.read", gin.H{
			"user_id":   p.UserID,
			"driver_id": p.DriverID,
			"reader":    p.Name,
			"role":      p.Role,
		})
	}
	c.JSON(http.StatusOK, gin.H{"marked": marked})
}

func (a *API) presignShipmentChatAttachment(c *gin.Context) {
	d, p, _, ok := a.resolveChatActor(c)
	if !ok {
		return
	}
	if a.svc.Files == nil || !a.svc.Files.Enabled() {
		fail(c, http.StatusServiceUnavailable, "uploads_unavailable", "Image uploads are not configured yet.")
		return
	}
	var req struct {
		Filename    string `json:"filename" binding:"required,max=200"`
		ContentType string `json:"content_type" binding:"required,max=120"`
		SizeBytes   int64  `json:"size_bytes" binding:"required,min=1"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_upload", "Choose an image and try again.")
		return
	}
	companyID := d.CompanyID
	result, err := a.svc.Files.PresignUpload(c.Request.Context(), files.PresignRequest{
		CompanyID:   &companyID,
		UserID:      p.UserID,
		Kind:        storage.KindChatImage,
		Filename:    req.Filename,
		ContentType: req.ContentType,
		SizeBytes:   req.SizeBytes,
	})
	if err != nil {
		a.handleUploadError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"file_id":      result.File.ID,
		"upload_url":   result.UploadURL,
		"headers":      result.Headers,
		"expires_in":   result.ExpiresIn,
		"content_type": result.File.ContentType,
		"size_bytes":   result.File.SizeBytes,
		"name":         result.File.OriginalName,
	})
}

func (a *API) completeShipmentChatAttachment(c *gin.Context) {
	d, _, _, ok := a.resolveChatActor(c)
	if !ok {
		return
	}
	if a.svc.Files == nil || !a.svc.Files.Enabled() {
		fail(c, http.StatusServiceUnavailable, "uploads_unavailable", "Image uploads are not configured yet.")
		return
	}
	fileID, err := uuid.Parse(c.Param("fileId"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_upload", "That upload id is invalid.")
		return
	}
	companyID := d.CompanyID
	file, err := a.svc.Files.Complete(c.Request.Context(), fileID, &companyID)
	if err != nil {
		a.handleUploadError(c, err)
		return
	}
	if file.Kind != storage.KindChatImage {
		fail(c, http.StatusBadRequest, "invalid_upload", "That file is not a chat image.")
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"url":          file.PublicURL,
		"name":         file.OriginalName,
		"content_type": file.ContentType,
		"size_bytes":   file.SizeBytes,
	})
}

func (a *API) shipmentChatUnread(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		fail(c, http.StatusUnauthorized, "unauthenticated", "Sign in to continue.")
		return
	}
	rows, err := a.svc.DB.Query(c.Request.Context(), `
		SELECT sc.delivery_id, count(*)::int
		FROM shipment_messages m
		JOIN shipment_conversations sc ON sc.id = m.conversation_id
		JOIN deliveries d ON d.id = sc.delivery_id
		WHERE (
			sc.customer_id = $1
			OR EXISTS (SELECT 1 FROM companies c WHERE c.id = d.company_id AND c.owner_user_id = $1 AND c.deleted_at IS NULL)
			OR EXISTS (
				SELECT 1 FROM company_members cm
				WHERE cm.company_id = d.company_id AND cm.user_id = $1
				  AND cm.status = 'active' AND cm.deleted_at IS NULL
			)
		)
		AND m.sender_user_id IS DISTINCT FROM $1
		AND NOT EXISTS (
			SELECT 1 FROM shipment_message_reads r
			WHERE r.message_id = m.id AND r.user_id = $1
		)
		GROUP BY sc.delivery_id`, user.ID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	defer rows.Close()
	unread := make(map[string]int)
	for rows.Next() {
		var deliveryID uuid.UUID
		var count int
		if err := rows.Scan(&deliveryID, &count); err == nil {
			unread[deliveryID.String()] = count
		}
	}
	if err := rows.Err(); err != nil {
		a.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"unread": unread})
}

var shipmentChatUpgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

func (a *API) shipmentChatWS(c *gin.Context) {
	deliveryID, err := uuid.Parse(chatDeliveryIDParam(c))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_delivery", "That shipment id is invalid.")
		return
	}
	d, err := a.loadDeliveryForChat(c.Request.Context(), deliveryID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			fail(c, http.StatusNotFound, "delivery_not_found", "That shipment could not be found.")
			return
		}
		a.handleServiceError(c, err)
		return
	}

	var p chatParticipant
	if c.Param("token") != "" {
		identity, ok := a.driverIdentityOrFail(c)
		if !ok {
			return
		}
		if d.CompanyID != identity.CompanyID || d.AssignedDriverID == nil || *d.AssignedDriverID != identity.DriverID {
			fail(c, http.StatusForbidden, "chat_forbidden", "You are not assigned to this shipment.")
			return
		}
		driverID := identity.DriverID
		p = chatParticipant{Role: "driver", DriverID: &driverID, Name: identity.FullName}
	} else {
		user, ok := a.chatRequestUser(c)
		if !ok {
			fail(c, http.StatusUnauthorized, "unauthenticated", "Sign in to continue.")
			return
		}
		resolved, err := a.resolveUserChatParticipant(c.Request.Context(), user, d)
		if err != nil {
			if errors.Is(err, errChatForbidden) {
				fail(c, http.StatusForbidden, "chat_forbidden", "You do not have access to this shipment chat.")
				return
			}
			a.handleServiceError(c, err)
			return
		}
		p = resolved
	}
	if _, err := a.ensureShipmentConversation(c.Request.Context(), d); err != nil {
		if errors.Is(err, errChatUnavailable) || errors.Is(err, errChatNotOpen) {
			a.failChatUnavailable(c, err)
			return
		}
		a.handleServiceError(c, err)
		return
	}

	origin := c.GetHeader("Origin")
	shipmentChatUpgrader.CheckOrigin = func(r *http.Request) bool {
		if origin == "" {
			return true
		}
		return a.isAllowedOrigin(origin)
	}
	conn, err := shipmentChatUpgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	client := a.chatHub.Subscribe(d.ID, p.userKey())
	defer a.chatHub.Unsubscribe(client)

	// Reader loop: clients do not send chat frames over the socket, but reading
	// detects disconnects and keeps pong handling alive.
	done := make(chan struct{})
	go func() {
		defer close(done)
		conn.SetReadLimit(4096)
		_ = conn.SetReadDeadline(time.Now().Add(90 * time.Second))
		conn.SetPongHandler(func(string) error {
			return conn.SetReadDeadline(time.Now().Add(90 * time.Second))
		})
		for {
			if _, _, readErr := conn.ReadMessage(); readErr != nil {
				return
			}
		}
	}()

	ticker := time.NewTicker(25 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-done:
			return
		case payload, ok := <-client.Messages():
			if !ok {
				return
			}
			_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := conn.WriteMessage(websocket.TextMessage, payload); err != nil {
				return
			}
		case <-ticker.C:
			_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
