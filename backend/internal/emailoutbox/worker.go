package emailoutbox

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/bol-platform/backend/internal/mailer"
)

const (
	claimBatch    = 10
	leaseDuration = 2 * time.Minute
	defaultPoll   = 15 * time.Second
)

// retryDelays is applied after a failed attempt: 30s, 1m, 5m, 15m and 1h.
// Later failures stay at one hour.
var retryDelays = []time.Duration{
	30 * time.Second,
	time.Minute,
	5 * time.Minute,
	15 * time.Minute,
	time.Hour,
}

// RetryDelay returns the backoff before the next attempt (attempt starts at 1).
func RetryDelay(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	if attempt > len(retryDelays) {
		return retryDelays[len(retryDelays)-1]
	}
	return retryDelays[attempt-1]
}

// Sender delivers an outbound message and returns Plunk's email record id.
type Sender interface {
	Deliver(ctx context.Context, message mailer.Outbound, idempotencyKey string) (string, error)
}

// Worker claims due jobs, sends them and records the outcome. A PostgreSQL
// lease keeps workers from double-processing a job; expired leases (crashed
// workers) are picked up again on the next poll.
type Worker struct {
	DB           *pgxpool.Pool
	Sender       Sender
	Log          *slog.Logger
	PollInterval time.Duration
}

func NewWorker(db *pgxpool.Pool, sender Sender, log *slog.Logger) *Worker {
	return &Worker{DB: db, Sender: sender, Log: log, PollInterval: defaultPoll}
}

func (w *Worker) Run(ctx context.Context) {
	interval := w.PollInterval
	if interval <= 0 {
		interval = defaultPoll
	}
	w.Log.Info("email outbox worker started", "poll_interval", interval.String())
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		if err := w.drain(ctx); err != nil && ctx.Err() == nil {
			w.Log.Error("email outbox worker pass failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// drain processes jobs until none are due, so bursts do not wait a full poll.
func (w *Worker) drain(ctx context.Context) error {
	for {
		jobs, err := w.claim(ctx)
		if err != nil {
			return err
		}
		if len(jobs) == 0 {
			return nil
		}
		for _, job := range jobs {
			w.deliver(ctx, job)
		}
	}
}

type job struct {
	ID            uuid.UUID
	Kind          string
	To            string
	Subject       string
	Body          string
	FromEmail     string
	FromName      string
	ReplyTo       string
	Attempts      int
	MaxAttempts   int
	Idempotency   string
	NextAttemptAt time.Time
}

func (w *Worker) claim(ctx context.Context) ([]job, error) {
	rows, err := w.DB.Query(ctx, `
		WITH due AS (
			SELECT id FROM email_jobs
			WHERE (status = 'pending' AND next_attempt_at <= now())
			   OR (status = 'processing' AND lease_expires_at < now())
			ORDER BY next_attempt_at
			LIMIT $1
			FOR UPDATE SKIP LOCKED
		)
		UPDATE email_jobs AS j
		SET status = 'processing',
		    attempts = j.attempts + 1,
		    lease_expires_at = now() + make_interval(secs => $2),
		    updated_at = now()
		FROM due
		WHERE j.id = due.id
		RETURNING j.id, j.kind, j.to_email, j.subject, j.body, j.from_email,
		          j.from_name, COALESCE(j.reply_to, ''), j.attempts, j.max_attempts,
		          j.idempotency_key, j.next_attempt_at`,
		claimBatch, int(leaseDuration.Seconds()),
	)
	if err != nil {
		return nil, fmt.Errorf("claim email jobs: %w", err)
	}
	defer rows.Close()

	jobs := make([]job, 0, claimBatch)
	for rows.Next() {
		var item job
		if err := rows.Scan(
			&item.ID, &item.Kind, &item.To, &item.Subject, &item.Body,
			&item.FromEmail, &item.FromName, &item.ReplyTo, &item.Attempts,
			&item.MaxAttempts, &item.Idempotency, &item.NextAttemptAt,
		); err != nil {
			return nil, fmt.Errorf("scan email job: %w", err)
		}
		jobs = append(jobs, item)
	}
	return jobs, rows.Err()
}

func (w *Worker) deliver(ctx context.Context, item job) {
	// An abandoned final attempt reclaims one last time; do not exceed the cap.
	if item.Attempts > item.MaxAttempts {
		w.fail(ctx, item, "retry limit reached after an abandoned attempt")
		return
	}

	providerID, err := w.Sender.Deliver(ctx, mailer.Outbound{
		Kind:      item.Kind,
		To:        item.To,
		Subject:   item.Subject,
		Body:      item.Body,
		FromName:  item.FromName,
		FromEmail: item.FromEmail,
		ReplyTo:   item.ReplyTo,
	}, item.Idempotency)
	if err == nil || errors.Is(err, mailer.ErrDuplicateSend) {
		w.markSent(ctx, item, providerID)
		return
	}

	if item.Attempts >= item.MaxAttempts {
		w.fail(ctx, item, err.Error())
		return
	}
	delay := RetryDelay(item.Attempts)
	next := time.Now().Add(delay)
	if _, updateErr := w.DB.Exec(ctx, `
		UPDATE email_jobs
		SET status = 'pending',
		    next_attempt_at = $2,
		    lease_expires_at = NULL,
		    last_error = left($3, 1000),
		    updated_at = now()
		WHERE id = $1`, item.ID, next, err.Error()); updateErr != nil {
		w.Log.Error("could not reschedule email job",
			"job_id", item.ID, "kind", item.Kind, "error", updateErr)
		return
	}
	w.Log.Warn("email delivery failed; retrying",
		"job_id", item.ID, "kind", item.Kind, "attempt", item.Attempts,
		"max_attempts", item.MaxAttempts, "next_attempt_at", next, "error", err)
}

func (w *Worker) markSent(ctx context.Context, item job, providerID string) {
	if _, err := w.DB.Exec(ctx, `
		UPDATE email_jobs
		SET status = 'sent',
		    sent_at = now(),
		    lease_expires_at = NULL,
		    provider_message_id = NULLIF($2, ''),
		    last_error = NULL,
		    updated_at = now()
		WHERE id = $1`, item.ID, providerID); err != nil {
		w.Log.Error("could not mark email job sent",
			"job_id", item.ID, "kind", item.Kind, "error", err)
		return
	}
	w.Log.Info("email delivered to Plunk",
		"job_id", item.ID, "kind", item.Kind, "attempt", item.Attempts,
		"provider_message_id", providerID)
}

func (w *Worker) fail(ctx context.Context, item job, reason string) {
	if _, err := w.DB.Exec(ctx, `
		UPDATE email_jobs
		SET status = 'failed',
		    lease_expires_at = NULL,
		    last_error = left($2, 1000),
		    updated_at = now()
		WHERE id = $1`, item.ID, reason); err != nil {
		w.Log.Error("could not mark email job failed",
			"job_id", item.ID, "kind", item.Kind, "error", err)
		return
	}
	w.Log.Error("email delivery failed permanently",
		"job_id", item.ID, "kind", item.Kind, "attempts", item.Attempts, "error", reason)
}
