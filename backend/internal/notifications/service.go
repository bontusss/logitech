// Package notifications stores per-user in-app notifications and delivers
// matching Web Push messages to subscribed browsers.
package notifications

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Notification struct {
	ID        uuid.UUID       `json:"id"`
	UserID    uuid.UUID       `json:"user_id"`
	Kind      string          `json:"kind"`
	Title     string          `json:"title"`
	Body      string          `json:"body"`
	URL       string          `json:"url"`
	Data      json.RawMessage `json:"data"`
	ReadAt    *time.Time      `json:"read_at"`
	CreatedAt time.Time       `json:"created_at"`
}

// Input describes a notification to store for one user.
type Input struct {
	Kind  string
	Title string
	Body  string
	URL   string
	Data  map[string]any
}

// Subscription is a browser Web Push subscription.
type Subscription struct {
	Endpoint string
	P256DH   string
	Auth     string
}

// Preferences controls which categories and channels a user wants notification
// content on.
type Preferences struct {
	InApp      bool `json:"in_app"`
	Push       bool `json:"push"`
	Email      bool `json:"email"`
	WhatsApp   bool `json:"whatsapp"`
	Bookings   bool `json:"bookings"`
	Deliveries bool `json:"deliveries"`
	Support    bool `json:"support"`
	Account    bool `json:"account"`
}

func defaultPreferences() Preferences {
	return Preferences{
		InApp: true, Push: true, Email: true, WhatsApp: true,
		Bookings: true, Deliveries: true, Support: true, Account: true,
	}
}

// categoryForKind maps a notification kind to the user-facing preference
// category it belongs to.
func categoryForKind(kind string) string {
	switch kind {
	case "booking", "booking_request", "booking_claimed":
		return "bookings"
	case "delivery", "delivery_status", "shipment_chat":
		return "deliveries"
	case "support", "support_report":
		return "support"
	default:
		return "account"
	}
}

func categoryEnabled(preferences Preferences, category string) bool {
	switch category {
	case "bookings":
		return preferences.Bookings
	case "deliveries":
		return preferences.Deliveries
	case "support":
		return preferences.Support
	default:
		return preferences.Account
	}
}

type Service struct {
	DB              *pgxpool.Pool
	Log             *slog.Logger
	VAPIDPublicKey  string
	VAPIDPrivateKey string
	Subject         string
}

func NewService(db *pgxpool.Pool, log *slog.Logger, publicKey, privateKey, subject string) *Service {
	if strings.TrimSpace(subject) == "" {
		subject = "mailto:support@bolapp.ng"
	}
	return &Service{
		DB:              db,
		Log:             log,
		VAPIDPublicKey:  strings.TrimSpace(publicKey),
		VAPIDPrivateKey: strings.TrimSpace(privateKey),
		Subject:         strings.TrimSpace(subject),
	}
}

// PushEnabled reports whether VAPID keys are configured.
func (s *Service) PushEnabled() bool {
	return s != nil && s.VAPIDPublicKey != "" && s.VAPIDPrivateKey != ""
}

// Preferences returns the user's channel preferences, defaulting every channel
// to on when the user has not saved any.
func (s *Service) Preferences(ctx context.Context, userID uuid.UUID) (Preferences, error) {
	preferences := defaultPreferences()
	err := s.DB.QueryRow(ctx, `
		SELECT in_app, push, email, whatsapp, bookings, deliveries, support, account
		FROM notification_preferences
		WHERE user_id = $1`, userID).
		Scan(&preferences.InApp, &preferences.Push, &preferences.Email, &preferences.WhatsApp,
			&preferences.Bookings, &preferences.Deliveries, &preferences.Support, &preferences.Account)
	if errors.Is(err, pgx.ErrNoRows) {
		return defaultPreferences(), nil
	}
	if err != nil {
		return preferences, err
	}
	return preferences, nil
}

func (s *Service) SavePreferences(ctx context.Context, userID uuid.UUID, preferences Preferences) error {
	_, err := s.DB.Exec(ctx, `
		INSERT INTO notification_preferences
			(user_id, in_app, push, email, whatsapp, bookings, deliveries, support, account)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (user_id) DO UPDATE SET
			in_app = EXCLUDED.in_app,
			push = EXCLUDED.push,
			email = EXCLUDED.email,
			whatsapp = EXCLUDED.whatsapp,
			bookings = EXCLUDED.bookings,
			deliveries = EXCLUDED.deliveries,
			support = EXCLUDED.support,
			account = EXCLUDED.account,
			updated_at = now()`,
		userID, preferences.InApp, preferences.Push, preferences.Email, preferences.WhatsApp,
		preferences.Bookings, preferences.Deliveries, preferences.Support, preferences.Account)
	return err
}

// Allows reports whether a user wants a category delivered on a channel. It
// fails open so a preference lookup problem never drops a message.
func (s *Service) Allows(ctx context.Context, userID uuid.UUID, category, channel string) bool {
	if userID == uuid.Nil {
		return true
	}
	preferences, err := s.Preferences(ctx, userID)
	if err != nil {
		return true
	}
	if !categoryEnabled(preferences, category) {
		return false
	}
	switch channel {
	case "in_app":
		return preferences.InApp
	case "push":
		return preferences.Push
	case "email":
		return preferences.Email
	case "whatsapp":
		return preferences.WhatsApp
	default:
		return true
	}
}

// Create honours the user's channel preferences: it stores the in-app row only
// when in-app is enabled and sends Web Push only when push is enabled.
func (s *Service) Create(ctx context.Context, userID uuid.UUID, input Input) (*Notification, error) {
	if userID == uuid.Nil {
		return nil, errors.New("notifications: missing user")
	}
	title := strings.TrimSpace(input.Title)
	if title == "" {
		return nil, errors.New("notifications: missing title")
	}
	kind := strings.TrimSpace(input.Kind)
	if kind == "" {
		kind = "general"
	}
	data := []byte("{}")
	if len(input.Data) > 0 {
		if encoded, err := json.Marshal(input.Data); err == nil {
			data = encoded
		}
	}

	preferences, err := s.Preferences(ctx, userID)
	if err != nil {
		preferences = defaultPreferences()
	}
	if !categoryEnabled(preferences, categoryForKind(kind)) {
		return nil, nil
	}
	if !preferences.InApp && !preferences.Push {
		return nil, nil
	}

	notification := Notification{
		ID:     uuid.New(),
		UserID: userID,
		Kind:   kind,
		Title:  title,
		Body:   strings.TrimSpace(input.Body),
		URL:    strings.TrimSpace(input.URL),
		Data:   data,
	}

	if preferences.InApp {
		err = s.DB.QueryRow(ctx, `
			INSERT INTO notifications (user_id, kind, title, body, url, data)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING id, created_at`,
			notification.UserID, notification.Kind, notification.Title,
			notification.Body, notification.URL, notification.Data,
		).Scan(&notification.ID, &notification.CreatedAt)
		if err != nil {
			return nil, err
		}
	} else {
		notification.CreatedAt = time.Now()
	}

	if preferences.Push && s.PushEnabled() {
		go s.push(context.WithoutCancel(ctx), &notification)
	}
	return &notification, nil
}

func (s *Service) List(ctx context.Context, userID uuid.UUID, limit int) ([]Notification, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	rows, err := s.DB.Query(ctx, `
		SELECT id, user_id, kind, title, body, url, data, read_at, created_at
		FROM notifications
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []Notification{}
	for rows.Next() {
		var notification Notification
		if err := rows.Scan(&notification.ID, &notification.UserID, &notification.Kind,
			&notification.Title, &notification.Body, &notification.URL, &notification.Data,
			&notification.ReadAt, &notification.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, notification)
	}
	return result, rows.Err()
}

func (s *Service) UnreadCount(ctx context.Context, userID uuid.UUID) (int, error) {
	var count int
	err := s.DB.QueryRow(ctx,
		`SELECT count(*) FROM notifications WHERE user_id = $1 AND read_at IS NULL`,
		userID).Scan(&count)
	return count, err
}

// MarkRead marks one notification as read. It reports whether a row matched.
func (s *Service) MarkRead(ctx context.Context, userID, notificationID uuid.UUID) (bool, error) {
	tag, err := s.DB.Exec(ctx, `
		UPDATE notifications SET read_at = COALESCE(read_at, now())
		WHERE id = $1 AND user_id = $2`, notificationID, userID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (s *Service) MarkAllRead(ctx context.Context, userID uuid.UUID) error {
	_, err := s.DB.Exec(ctx, `
		UPDATE notifications SET read_at = now()
		WHERE user_id = $1 AND read_at IS NULL`, userID)
	return err
}

// SaveSubscription upserts a browser push subscription for a user.
func (s *Service) SaveSubscription(ctx context.Context, userID uuid.UUID, subscription Subscription, userAgent string) error {
	if strings.TrimSpace(subscription.Endpoint) == "" || strings.TrimSpace(subscription.P256DH) == "" ||
		strings.TrimSpace(subscription.Auth) == "" {
		return errors.New("notifications: incomplete push subscription")
	}
	_, err := s.DB.Exec(ctx, `
		INSERT INTO push_subscriptions (user_id, endpoint, p256dh, auth, user_agent)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (endpoint) DO UPDATE SET
			user_id = EXCLUDED.user_id,
			p256dh = EXCLUDED.p256dh,
			auth = EXCLUDED.auth,
			user_agent = EXCLUDED.user_agent,
			updated_at = now()`,
		userID, subscription.Endpoint, subscription.P256DH, subscription.Auth, userAgent)
	return err
}

func (s *Service) DeleteSubscription(ctx context.Context, userID uuid.UUID, endpoint string) error {
	_, err := s.DB.Exec(ctx,
		`DELETE FROM push_subscriptions WHERE user_id = $1 AND endpoint = $2`,
		userID, strings.TrimSpace(endpoint))
	return err
}

type payload struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	URL   string `json:"url"`
	Tag   string `json:"tag"`
}

func (s *Service) push(ctx context.Context, notification *Notification) {
	payloadBytes, err := json.Marshal(payload{
		Title: notification.Title,
		Body:  notification.Body,
		URL:   notification.URL,
		Tag:   notification.ID.String(),
	})
	if err != nil {
		return
	}

	rows, err := s.DB.Query(ctx, `
		SELECT endpoint, p256dh, auth FROM push_subscriptions WHERE user_id = $1`,
		notification.UserID)
	if err != nil {
		s.Log.Error("could not load push subscriptions", "error", err, "user_id", notification.UserID)
		return
	}
	subscriptions := []Subscription{}
	for rows.Next() {
		var subscription Subscription
		if err := rows.Scan(&subscription.Endpoint, &subscription.P256DH, &subscription.Auth); err != nil {
			rows.Close()
			s.Log.Error("could not scan push subscription", "error", err)
			return
		}
		subscriptions = append(subscriptions, subscription)
	}
	rows.Close()

	for _, subscription := range subscriptions {
		response, sendErr := webpush.SendNotification(payloadBytes, &webpush.Subscription{
			Endpoint: subscription.Endpoint,
			Keys:     webpush.Keys{P256dh: subscription.P256DH, Auth: subscription.Auth},
		}, &webpush.Options{
			Subscriber:      s.Subject,
			VAPIDPublicKey:  s.VAPIDPublicKey,
			VAPIDPrivateKey: s.VAPIDPrivateKey,
			TTL:             24 * 60 * 60,
		})
		if sendErr != nil {
			s.Log.Warn("could not send push notification", "error", sendErr, "user_id", notification.UserID)
			continue
		}
		if response != nil {
			response.Body.Close()
			// The subscription is gone; remove it so future sends stay cheap.
			if response.StatusCode == http.StatusNotFound || response.StatusCode == http.StatusGone {
				_, _ = s.DB.Exec(ctx, `DELETE FROM push_subscriptions WHERE endpoint = $1`, subscription.Endpoint)
			}
		}
	}
}
