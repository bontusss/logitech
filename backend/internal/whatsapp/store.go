package whatsapp

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// StatusStore persists sent messages so provider webhooks can update delivery
// state. Implementations must be safe for concurrent use.
type StatusStore interface {
	Record(ctx context.Context, receipt Receipt) error
	Apply(ctx context.Context, provider, messageID, status, detail string, at time.Time) error
}

// DBTX is the subset of pgx used by PGStatusStore.
type DBTX interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
}

// PGStatusStore stores message receipts in the whatsapp_messages table.
type PGStatusStore struct {
	DB DBTX
}

func NewPGStatusStore(pool *pgxpool.Pool) *PGStatusStore {
	if pool == nil {
		return nil
	}
	return &PGStatusStore{DB: pool}
}

func (s *PGStatusStore) Record(ctx context.Context, receipt Receipt) error {
	if s == nil || s.DB == nil {
		return nil
	}
	if receipt.MessageID == "" {
		return fmt.Errorf("whatsapp: receipt has no provider message id")
	}
	sentAt := receipt.SentAt
	if sentAt.IsZero() {
		sentAt = time.Now()
	}
	status := receipt.Status
	if status == "" {
		status = StatusSent
	}
	_, err := s.DB.Exec(ctx, `
		INSERT INTO whatsapp_messages
			(provider, provider_message_id, recipient, template, status, sent_at, status_at)
		VALUES ($1, $2, $3, $4, $5, $6, $6)
		ON CONFLICT (provider, provider_message_id) DO NOTHING`,
		receipt.Provider, receipt.MessageID, receipt.To, string(receipt.Template), status, sentAt)
	return err
}

func (s *PGStatusStore) Apply(ctx context.Context, provider, messageID, status, detail string, at time.Time) error {
	if s == nil || s.DB == nil {
		return nil
	}
	if at.IsZero() {
		at = time.Now()
	}
	_, err := s.DB.Exec(ctx, `
		UPDATE whatsapp_messages
		SET status = $3,
		    error_detail = NULLIF($4, ''),
		    status_at = $5,
		    updated_at = now()
		WHERE provider = $1
		  AND provider_message_id = $2
		  AND array_position(ARRAY['pending', 'sent', 'delivered', 'read', 'failed'], status)
		      <= array_position(ARRAY['pending', 'sent', 'delivered', 'read', 'failed'], $3::text)`,
		provider, messageID, status, detail, at)
	return err
}

var _ StatusStore = (*PGStatusStore)(nil)
