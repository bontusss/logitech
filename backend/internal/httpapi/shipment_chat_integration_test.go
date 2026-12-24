package httpapi_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/bol-platform/backend/internal/auth"
	"github.com/bol-platform/backend/internal/config"
	"github.com/bol-platform/backend/internal/httpapi"
	"github.com/bol-platform/backend/internal/mailer"
	"github.com/bol-platform/backend/internal/ratelimit"
	"github.com/bol-platform/backend/internal/service"
)

func mustHash(t *testing.T, password string) string {
	t.Helper()
	hash, err := auth.HashPassword(password)
	require.NoError(t, err)
	return hash
}

type chatConversationResponse struct {
	Conversation struct {
		ID      string `json:"id"`
		Status  string `json:"status"`
		CanSend bool   `json:"can_send"`
	} `json:"conversation"`
	Messages []struct {
		ID         string `json:"id"`
		Body       string `json:"body"`
		SenderRole string `json:"sender_role"`
		Mine       bool   `json:"mine"`
		ReadBy     []struct {
			Name string `json:"name"`
		} `json:"read_by"`
	} `json:"messages"`
	Unread int `json:"unread"`
	Me     struct {
		Role         string `json:"role"`
		CanIntervene bool   `json:"can_intervene"`
	} `json:"me"`
}

type adminChatDetailResponse struct {
	Delivery struct {
		ID           string `json:"id"`
		Reference    string `json:"reference"`
		ProviderName string `json:"provider_name"`
	} `json:"delivery"`
	Conversation struct {
		Status  string `json:"status"`
		CanSend bool   `json:"can_send"`
	} `json:"conversation"`
	Messages []struct {
		ID         string `json:"id"`
		Body       string `json:"body"`
		SenderName string `json:"sender_name"`
		SenderRole string `json:"sender_role"`
		Mine       bool   `json:"mine"`
	} `json:"messages"`
	Flags  []adminChatFlag  `json:"flags"`
	Events []adminChatEvent `json:"events"`
	Me     struct {
		Role         string `json:"role"`
		CanIntervene bool   `json:"can_intervene"`
		CanModerate  bool   `json:"can_moderate"`
	} `json:"me"`
}

type adminChatFlag struct {
	ID             string  `json:"id"`
	MessageID      *string `json:"message_id"`
	Status         string  `json:"status"`
	Category       string  `json:"category"`
	Note           string  `json:"note"`
	FlaggedByName  string  `json:"flagged_by_name"`
	ResolvedByName string  `json:"resolved_by_name"`
}

type adminChatEvent struct {
	Action    string  `json:"action"`
	ActorName string  `json:"actor_name"`
	ActorRole string  `json:"actor_role"`
	MessageID *string `json:"message_id"`
	Note      string  `json:"note"`
}

func createPlatformTestUser(t *testing.T, env *testEnv, email, name, role, password string) string {
	t.Helper()
	_, err := env.pool.Exec(t.Context(), `
		INSERT INTO users (email, password_hash, full_name, account_type, platform_role, email_verified_at)
		VALUES ($1, $2, $3, 'platform', $4, now())`,
		email, mustHash(t, password), name, role)
	require.NoError(t, err)
	login := do(t, env.router, http.MethodPost, "/api/v1/auth/login", "", "", map[string]any{
		"email":    email,
		"password": password,
	})
	require.Equal(t, http.StatusOK, login.Code, login.Body.String())
	var session struct {
		AccessToken string `json:"access_token"`
	}
	require.NoError(t, json.Unmarshal(login.Body.Bytes(), &session))
	require.NotEmpty(t, session.AccessToken)
	return session.AccessToken
}

func createChatTestDelivery(t *testing.T, env *testEnv, companyID, customerID string, assignedCustomer bool) string {
	t.Helper()
	var customer *string
	if assignedCustomer {
		customer = &customerID
	}
	var id string
	err := env.pool.QueryRow(t.Context(), `
		INSERT INTO deliveries
			(company_id, customer_id, sender_name, sender_phone, receiver_name, receiver_phone,
			 pickup_address, dropoff_address, item_description, declared_value_minor,
			 delivery_price_minor, payer, status, request_status, created_by)
		VALUES ($1, $2, 'Sender', '+2348011111111', 'Receiver', '+2348022222222',
		        '12 Pickup Street', '34 Dropoff Street', 'document', 100000,
		        250000, 'sender', 'requested', 'pending', $2)
		RETURNING id`, companyID, customer, customerID).Scan(&id)
	require.NoError(t, err)
	return id
}

func TestShipmentChatLifecycleAndAccess(t *testing.T) {
	env := newTestEnv(t)
	provider := registerCompany(t, env, "Chat Carrier", "chat-provider@example.com")
	companyID := provider.Companies[0].CompanyID
	customer := registerCustomer(t, env, "chat-customer@example.com")
	other := registerCustomer(t, env, "chat-stranger@example.com")

	deliveryID := createChatTestDelivery(t, env, companyID, customer.User.ID, true)

	// Confirming the shipment creates the conversation automatically.
	_, err := env.pool.Exec(t.Context(), `UPDATE deliveries SET request_status = 'awaiting_payment' WHERE id = $1`, deliveryID)
	require.NoError(t, err)
	var count int
	require.NoError(t, env.pool.QueryRow(t.Context(),
		`SELECT count(*) FROM shipment_conversations WHERE delivery_id = $1`, deliveryID).Scan(&count))
	require.Equal(t, 1, count)

	// A stranger cannot read the conversation.
	rec := do(t, env.router, http.MethodGet, "/api/v1/shipments/"+deliveryID+"/chat", other.AccessToken, "", nil)
	require.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())

	// The shipper opens the chat.
	rec = do(t, env.router, http.MethodGet, "/api/v1/shipments/"+deliveryID+"/chat", customer.AccessToken, "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var chat chatConversationResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &chat))
	require.Equal(t, "open", chat.Conversation.Status)
	require.True(t, chat.Conversation.CanSend)
	require.Equal(t, "customer", chat.Me.Role)

	// The shipper sends a message.
	rec = do(t, env.router, http.MethodPost, "/api/v1/shipments/"+deliveryID+"/chat/messages", customer.AccessToken, "", map[string]any{
		"body": "Please call the receiver before pickup.",
	})
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())

	// The provider sees the message as unread.
	rec = do(t, env.router, http.MethodGet, "/api/v1/shipments/"+deliveryID+"/chat", provider.AccessToken, companyID, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &chat))
	require.Len(t, chat.Messages, 1)
	require.Equal(t, "provider", chat.Me.Role)
	require.Equal(t, 1, chat.Unread)

	// Unread badge endpoint reports the shipment for the provider.
	rec = do(t, env.router, http.MethodGet, "/api/v1/shipments/chat/unread", provider.AccessToken, companyID, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var unread struct {
		Unread map[string]int `json:"unread"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &unread))
	require.Equal(t, 1, unread.Unread[deliveryID])

	// The provider replies and marks the shipper's message read.
	rec = do(t, env.router, http.MethodPost, "/api/v1/shipments/"+deliveryID+"/chat/read", provider.AccessToken, companyID, map[string]any{})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	rec = do(t, env.router, http.MethodPost, "/api/v1/shipments/"+deliveryID+"/chat/messages", provider.AccessToken, companyID, map[string]any{
		"body": "Noted, we will call before arrival.",
	})
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())

	// The shipper sees the reply, the read receipt and no unread messages.
	rec = do(t, env.router, http.MethodGet, "/api/v1/shipments/"+deliveryID+"/chat", customer.AccessToken, "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &chat))
	require.Len(t, chat.Messages, 2)
	require.Equal(t, 0, chat.Unread)
	require.NotEmpty(t, chat.Messages[0].ReadBy)

	// Validation: empty messages are rejected.
	rec = do(t, env.router, http.MethodPost, "/api/v1/shipments/"+deliveryID+"/chat/messages", customer.AccessToken, "", map[string]any{
		"body": "   ",
	})
	require.Equal(t, http.StatusBadRequest, rec.Code)

	// Delivered shipments enter the grace period, then become read-only.
	_, err = env.pool.Exec(t.Context(), `UPDATE platform_settings SET shipment_chat_grace_hours = 24 WHERE id = true`)
	require.NoError(t, err)
	_, err = env.pool.Exec(t.Context(), `UPDATE deliveries SET status = 'delivered' WHERE id = $1`, deliveryID)
	require.NoError(t, err)
	rec = do(t, env.router, http.MethodGet, "/api/v1/shipments/"+deliveryID+"/chat", customer.AccessToken, "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &chat))
	require.Equal(t, "grace", chat.Conversation.Status)
	require.True(t, chat.Conversation.CanSend)
	// Messages can still be sent during the grace window.
	rec = do(t, env.router, http.MethodPost, "/api/v1/shipments/"+deliveryID+"/chat/messages", customer.AccessToken, "", map[string]any{
		"body": "Thanks for the delivery.",
	})
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())

	// Force the grace window to end: the conversation is read-only but history stays.
	_, err = env.pool.Exec(t.Context(), `UPDATE shipment_conversations SET read_only_at = now() - interval '1 hour' WHERE delivery_id = $1`, deliveryID)
	require.NoError(t, err)
	rec = do(t, env.router, http.MethodPost, "/api/v1/shipments/"+deliveryID+"/chat/messages", customer.AccessToken, "", map[string]any{
		"body": "One more thing.",
	})
	require.Equal(t, http.StatusConflict, rec.Code, rec.Body.String())
	rec = do(t, env.router, http.MethodGet, "/api/v1/shipments/"+deliveryID+"/chat", customer.AccessToken, "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &chat))
	require.Equal(t, "read_only", chat.Conversation.Status)
	require.False(t, chat.Conversation.CanSend)
	require.Len(t, chat.Messages, 3)
}

func TestShipmentChatRequiresRegisteredCustomer(t *testing.T) {
	env := newTestEnv(t)
	provider := registerCompany(t, env, "Guest Carrier", "guest-provider@example.com")
	companyID := provider.Companies[0].CompanyID

	deliveryID := createChatTestDelivery(t, env, companyID, uuid.NewString(), false)

	// Guest bookings have no customer account, so shipment chat is unavailable.
	rec := do(t, env.router, http.MethodGet, "/api/v1/shipments/"+deliveryID+"/chat", provider.AccessToken, companyID, nil)
	require.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())
}

func TestShipmentChatSupportReadOnlyAndAdminIntervention(t *testing.T) {
	env := newTestEnv(t)
	provider := registerCompany(t, env, "Support Carrier", "support-provider@example.com")
	companyID := provider.Companies[0].CompanyID
	customer := registerCustomer(t, env, "support-customer@example.com")
	deliveryID := createChatTestDelivery(t, env, companyID, customer.User.ID, true)
	_, err := env.pool.Exec(t.Context(), `UPDATE deliveries SET request_status = 'awaiting_payment' WHERE id = $1`, deliveryID)
	require.NoError(t, err)

	supportToken := createPlatformTestUser(t, env, "support-staff@example.com", "Support Staff", "support", "superpass123")
	adminToken := createPlatformTestUser(t, env, "platform-admin@example.com", "Platform Admin", "admin", "superpass123")

	// Support staff can read the conversation.
	rec := do(t, env.router, http.MethodGet, "/api/v1/shipments/"+deliveryID+"/chat", supportToken, "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var chat chatConversationResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &chat))
	require.Equal(t, "support", chat.Me.Role)
	require.False(t, chat.Me.CanIntervene)
	require.False(t, chat.Conversation.CanSend)

	// Support staff cannot send a participant-visible message.
	rec = do(t, env.router, http.MethodPost, "/api/v1/shipments/"+deliveryID+"/chat/messages", supportToken, "", map[string]any{
		"body": "Support should not be able to send this.",
	})
	require.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), "chat_intervention_forbidden")

	// An admin can open the admin view and intervene with a message.
	rec = do(t, env.router, http.MethodGet, "/api/v1/admin/shipment-chats/"+deliveryID, adminToken, "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var detail adminChatDetailResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &detail))
	require.True(t, detail.Me.CanIntervene)
	require.True(t, detail.Conversation.CanSend)
	require.Equal(t, "support", detail.Me.Role)

	rec = do(t, env.router, http.MethodPost, "/api/v1/shipments/"+deliveryID+"/chat/messages", adminToken, "", map[string]any{
		"body": "BOL support is reviewing this delivery.",
	})
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())

	// The admin view shows the intervention message with sender identity.
	rec = do(t, env.router, http.MethodGet, "/api/v1/admin/shipment-chats/"+deliveryID, adminToken, "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &detail))
	require.Len(t, detail.Messages, 1)
	require.Equal(t, "support", detail.Messages[0].SenderRole)
	require.Equal(t, "Platform Admin", detail.Messages[0].SenderName)
	require.NotEmpty(t, detail.Delivery.Reference)
	var sawViewed, sawSent bool
	for _, event := range detail.Events {
		if event.Action == "viewed" && event.ActorName == "Platform Admin" {
			sawViewed = true
		}
		if event.Action == "message_sent" && event.ActorName == "Platform Admin" {
			sawSent = true
		}
	}
	require.True(t, sawViewed, "admin view should be audited")
	require.True(t, sawSent, "admin intervention message should be audited")

	// The audit trail also records support access.
	var supportViews int
	require.NoError(t, env.pool.QueryRow(t.Context(), `
		SELECT count(*)::int FROM shipment_chat_admin_events
		WHERE delivery_id = $1 AND action = 'viewed' AND actor_name = 'Support Staff'`, deliveryID).Scan(&supportViews))
	require.GreaterOrEqual(t, supportViews, 1)

	// Global audit log also has the intervention entry.
	var auditCount int
	require.NoError(t, env.pool.QueryRow(t.Context(), `
		SELECT count(*)::int FROM audit_logs
		WHERE action = 'admin.shipment_chat_message_sent' AND entity_id = $1`, deliveryID).Scan(&auditCount))
	require.Equal(t, 1, auditCount)

	// Non-platform users cannot use the admin endpoints.
	rec = do(t, env.router, http.MethodGet, "/api/v1/admin/shipment-chats", customer.AccessToken, "", nil)
	require.Equal(t, http.StatusForbidden, rec.Code)
}

func TestShipmentChatFlagsAuditAndEvidenceProtection(t *testing.T) {
	env := newTestEnv(t)
	provider := registerCompany(t, env, "Flag Carrier", "flag-provider@example.com")
	companyID := provider.Companies[0].CompanyID
	customer := registerCustomer(t, env, "flag-customer@example.com")
	deliveryID := createChatTestDelivery(t, env, companyID, customer.User.ID, true)
	_, err := env.pool.Exec(t.Context(), `UPDATE deliveries SET request_status = 'awaiting_payment' WHERE id = $1`, deliveryID)
	require.NoError(t, err)

	rec := do(t, env.router, http.MethodPost, "/api/v1/shipments/"+deliveryID+"/chat/messages", customer.AccessToken, "", map[string]any{
		"body": "The parcel arrived damaged.",
	})
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	var sent struct {
		Message struct {
			ID string `json:"id"`
		} `json:"message"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &sent))
	messageID := sent.Message.ID
	require.NotEmpty(t, messageID)

	supportToken := createPlatformTestUser(t, env, "flag-support@example.com", "Flag Support", "support", "superpass123")

	// Flag one message.
	rec = do(t, env.router, http.MethodPost, "/api/v1/admin/shipment-chats/"+deliveryID+"/flags", supportToken, "", map[string]any{
		"message_id": messageID,
		"category":   "delivery_issue",
		"note":       "Customer reports damage. Review photos.",
	})
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	var created struct {
		Flag adminChatFlag `json:"flag"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &created))
	messageFlagID := created.Flag.ID
	require.NotEmpty(t, messageFlagID)
	require.Equal(t, "open", created.Flag.Status)

	// The same message cannot be flagged twice while the flag is open.
	rec = do(t, env.router, http.MethodPost, "/api/v1/admin/shipment-chats/"+deliveryID+"/flags", supportToken, "", map[string]any{
		"message_id": messageID,
		"category":   "complaint",
	})
	require.Equal(t, http.StatusConflict, rec.Code, rec.Body.String())

	// Flag the whole conversation.
	rec = do(t, env.router, http.MethodPost, "/api/v1/admin/shipment-chats/"+deliveryID+"/flags", supportToken, "", map[string]any{
		"category": "cancellation",
		"note":     "Possible cancellation dispute.",
	})
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &created))
	conversationFlagID := created.Flag.ID
	require.Nil(t, created.Flag.MessageID)

	// Invalid message ids are rejected.
	rec = do(t, env.router, http.MethodPost, "/api/v1/admin/shipment-chats/"+deliveryID+"/flags", supportToken, "", map[string]any{
		"message_id": uuid.NewString(),
		"category":   "other",
	})
	require.Equal(t, http.StatusBadRequest, rec.Code)

	// Admin detail shows messages with sender identity and the flags.
	rec = do(t, env.router, http.MethodGet, "/api/v1/admin/shipment-chats/"+deliveryID, supportToken, "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var detail adminChatDetailResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &detail))
	require.Len(t, detail.Messages, 1)
	rec = do(t, env.router, http.MethodGet, "/api/v1/admin/shipment-chats/"+deliveryID, supportToken, "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &detail))
	require.Len(t, detail.Flags, 2)
	require.Equal(t, "customer", detail.Messages[0].SenderRole)
	require.NotEmpty(t, detail.Messages[0].SenderName)
	var sawFlagMsg, sawFlagConv bool
	for _, event := range detail.Events {
		if event.Action == "flagged_message" && event.MessageID != nil && *event.MessageID == messageID {
			sawFlagMsg = true
		}
		if event.Action == "flagged_conversation" {
			sawFlagConv = true
		}
	}
	require.True(t, sawFlagMsg)
	require.True(t, sawFlagConv)

	// Resolving a flag needs a note.
	rec = do(t, env.router, http.MethodPatch, "/api/v1/admin/shipment-chats/flags/"+messageFlagID, supportToken, "", map[string]any{
		"status": "resolved",
	})
	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	rec = do(t, env.router, http.MethodPatch, "/api/v1/admin/shipment-chats/flags/"+messageFlagID, supportToken, "", map[string]any{
		"status":          "resolved",
		"resolution_note": "Provider shared photos. Packing was damaged before pickup.",
	})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	rec = do(t, env.router, http.MethodPatch, "/api/v1/admin/shipment-chats/flags/"+conversationFlagID, supportToken, "", map[string]any{
		"status":          "dismissed",
		"resolution_note": "Shipment was not cancelled.",
	})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	// The flagged list and filter return the shipment.
	rec = do(t, env.router, http.MethodGet, "/api/v1/admin/shipment-chats?flagged=1", supportToken, "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var list struct {
		Conversations []struct {
			DeliveryID  uuid.UUID `json:"delivery_id"`
			OpenFlags   int       `json:"open_flags"`
			TotalFlags  int       `json:"total_flags"`
			LastMessage *string   `json:"last_message"`
		} `json:"conversations"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &list))
	require.NotEmpty(t, list.Conversations)
	found := false
	for _, item := range list.Conversations {
		if item.DeliveryID.String() == deliveryID {
			found = true
			require.Equal(t, 0, item.OpenFlags)
			require.Equal(t, 2, item.TotalFlags)
			require.NotNil(t, item.LastMessage)
		}
	}
	require.True(t, found)

	// Resolution events are recorded.
	var countOfEvents int
	require.NoError(t, env.pool.QueryRow(t.Context(), `
		SELECT count(*)::int FROM shipment_chat_admin_events
		WHERE delivery_id = $1 AND action IN ('flag_resolved', 'flag_dismissed')`, deliveryID).Scan(&countOfEvents))
	require.Equal(t, 2, countOfEvents)

	// Evidence cannot be edited or deleted while the conversation exists.
	_, err = env.pool.Exec(t.Context(), `UPDATE shipment_messages SET body = 'changed' WHERE id = $1`, messageID)
	require.Error(t, err, "messages must be immutable")
	_, err = env.pool.Exec(t.Context(), `DELETE FROM shipment_messages WHERE id = $1`, messageID)
	require.Error(t, err, "messages must not be deletable while the conversation exists")
	_, err = env.pool.Exec(t.Context(), `DELETE FROM shipment_conversations WHERE delivery_id = $1`, deliveryID)
	require.Error(t, err, "conversations must not be deletable while the shipment exists")
	_, err = env.pool.Exec(t.Context(), `UPDATE shipment_chat_admin_events SET note = 'changed' WHERE delivery_id = $1`, deliveryID)
	require.Error(t, err, "admin events must be immutable")
}

func TestShipmentChatAdminRequiresConversation(t *testing.T) {
	env := newTestEnv(t)
	provider := registerCompany(t, env, "NoChat Carrier", "nochat-provider@example.com")
	companyID := provider.Companies[0].CompanyID
	customer := registerCustomer(t, env, "nochat-customer@example.com")
	deliveryID := createChatTestDelivery(t, env, companyID, customer.User.ID, true)
	supportToken := createPlatformTestUser(t, env, "nochat-support@example.com", "NoChat Support", "support", "superpass123")

	// The shipment is not confirmed yet, so no conversation exists.
	rec := do(t, env.router, http.MethodGet, "/api/v1/admin/shipment-chats/"+deliveryID, supportToken, "", nil)
	require.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), "chat_not_started")
}

func TestShipmentChatRoutesRegister(t *testing.T) {
	cfg := &config.Config{Env: "test", JWTSecret: "route-registration-test-secret-32-chars", AccessTTL: time.Minute, RefreshTTL: time.Hour}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	manager := auth.NewManager(cfg.JWTSecret, cfg.AccessTTL)
	svc := service.New(nil, manager, nil, cfg, &mailer.LogMailer{Logger: logger, AppURL: cfg.AppURL}, logger)
	require.NotPanics(t, func() {
		_ = httpapi.New(cfg, svc, manager, ratelimit.New(nil), logger)
	})
}
