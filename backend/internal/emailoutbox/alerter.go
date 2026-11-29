package emailoutbox

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/bol-platform/backend/internal/mailer"
)

const (
	defaultAlertInterval = 5 * time.Minute
	defaultAlertCooldown = time.Hour
)

// AlertMailer queues the platform-admin failure notification.
type AlertMailer interface {
	SendDeliveryAlert(ctx context.Context, to, fullName string, alert mailer.DeliveryAlert) error
}

// Alerter watches for a spike in failed emails over the last hour and emails
// platform admins, at most once per cooldown. The notification goes through the
// same durable outbox, so an alert is not lost if Plunk is briefly unavailable.
type Alerter struct {
	DB        *pgxpool.Pool
	Mailer    AlertMailer
	Log       *slog.Logger
	Threshold int
	Interval  time.Duration
	Cooldown  time.Duration

	lastSent time.Time
}

func NewAlerter(db *pgxpool.Pool, m AlertMailer, log *slog.Logger, threshold int) *Alerter {
	return &Alerter{DB: db, Mailer: m, Log: log, Threshold: threshold}
}

func (a *Alerter) Run(ctx context.Context) {
	if a.Threshold <= 0 {
		return
	}
	interval := a.Interval
	if interval <= 0 {
		interval = defaultAlertInterval
	}
	a.Log.Info("email failure alerter started",
		"threshold", a.Threshold, "window", "1h", "cooldown", a.cooldown().String())

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			a.check(ctx)
		}
	}
}

func (a *Alerter) check(ctx context.Context) {
	var failures, pending int
	err := a.DB.QueryRow(ctx, `
		SELECT count(*) FILTER (WHERE status = 'failed' AND updated_at >= now() - interval '1 hour'),
		       count(*) FILTER (WHERE status IN ('pending', 'processing'))
		FROM email_jobs`).Scan(&failures, &pending)
	if err != nil {
		if ctx.Err() != nil {
			return
		}
		a.Log.Error("could not count email failures for alerting", "error", err)
		return
	}

	now := time.Now()
	if !shouldAlert(failures, a.Threshold, a.lastSent, now, a.cooldown()) {
		return
	}

	rows, err := a.DB.Query(ctx, `
		SELECT email, full_name FROM users
		WHERE platform_role IN ('super_admin', 'admin') AND email <> ''
		ORDER BY created_at`)
	if err != nil {
		if ctx.Err() != nil {
			return
		}
		a.Log.Error("could not load email alert recipients", "error", err)
		return
	}
	type recipient struct {
		email string
		name  string
	}
	recipients := make([]recipient, 0, 4)
	for rows.Next() {
		var person recipient
		if err := rows.Scan(&person.email, &person.name); err != nil {
			rows.Close()
			a.Log.Error("could not scan email alert recipient", "error", err)
			return
		}
		recipients = append(recipients, person)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		a.Log.Error("could not load email alert recipients", "error", err)
		return
	}
	if len(recipients) == 0 {
		a.Log.Warn("email failure threshold crossed but no platform admins exist",
			"failures", failures, "threshold", a.Threshold)
		return
	}

	alert := mailer.DeliveryAlert{
		Failures:  failures,
		Threshold: a.Threshold,
		Pending:   pending,
		Window:    "hour",
	}
	queued := 0
	for _, person := range recipients {
		if err := a.Mailer.SendDeliveryAlert(ctx, person.email, person.name, alert); err != nil {
			a.Log.Error("could not queue email failure alert",
				"to", person.email, "error", err)
			continue
		}
		queued++
	}
	if queued == 0 {
		return
	}
	a.lastSent = now
	a.Log.Warn("email failure spike alert queued",
		"failures", failures, "threshold", a.Threshold, "pending", pending,
		"recipients", queued)
}

func (a *Alerter) cooldown() time.Duration {
	if a.Cooldown <= 0 {
		return defaultAlertCooldown
	}
	return a.Cooldown
}

func shouldAlert(failures, threshold int, lastSent, now time.Time, cooldown time.Duration) bool {
	if threshold <= 0 || failures < threshold {
		return false
	}
	if lastSent.IsZero() {
		return true
	}
	return now.Sub(lastSent) >= cooldown
}
