// Package emailoutbox implements the durable transactional-email outbox. Every
// direct email is rendered by the mailer and stored in PostgreSQL first; a
// background worker delivers it with retries, leases and idempotency keys.
package emailoutbox

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/bol-platform/backend/internal/mailer"
)

const (
	StatusPending    = "pending"
	StatusProcessing = "processing"
	StatusSent       = "sent"
	StatusDelivered  = "delivered"
	StatusFailed     = "failed"

	// DefaultMaxAttempts includes the initial attempt plus five retries.
	DefaultMaxAttempts = 6
)

// Enqueuer stores rendered messages for the background worker.
type Enqueuer struct {
	DB          *pgxpool.Pool
	Log         *slog.Logger
	MaxAttempts int
}

func NewEnqueuer(db *pgxpool.Pool, maxAttempts int, log *slog.Logger) *Enqueuer {
	if maxAttempts <= 0 {
		maxAttempts = DefaultMaxAttempts
	}
	return &Enqueuer{DB: db, Log: log, MaxAttempts: maxAttempts}
}

// Enqueue persists a message. The idempotency key is unique per job and is
// reused by every delivery attempt, so a worker crash after Plunk accepted the
// email cannot produce a duplicate.
func (e *Enqueuer) Enqueue(ctx context.Context, message mailer.Outbound) error {
	_, err := e.DB.Exec(ctx, `
		INSERT INTO email_jobs (
			kind, to_email, subject, body, from_email, from_name, reply_to,
			idempotency_key, max_attempts
		)
		VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, ''), $8, $9)
		ON CONFLICT (idempotency_key) DO NOTHING`,
		message.Kind, message.To, message.Subject, message.Body,
		message.FromEmail, message.FromName, message.ReplyTo,
		uuid.NewString(), e.MaxAttempts,
	)
	if err != nil {
		return fmt.Errorf("enqueue %s email: %w", message.Kind, err)
	}
	return nil
}
