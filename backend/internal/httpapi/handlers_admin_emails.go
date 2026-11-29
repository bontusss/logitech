package httpapi

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bol-platform/backend/internal/emailoutbox"
	"github.com/bol-platform/backend/internal/service"
)

type emailJobDTO struct {
	ID                uuid.UUID  `json:"id"`
	Kind              string     `json:"kind"`
	To                string     `json:"to"`
	Subject           string     `json:"subject"`
	Status            string     `json:"status"`
	Attempts          int        `json:"attempts"`
	MaxAttempts       int        `json:"max_attempts"`
	LastError         *string    `json:"last_error"`
	ProviderMessageID *string    `json:"provider_message_id"`
	CreatedAt         time.Time  `json:"created_at"`
	SentAt            *time.Time `json:"sent_at"`
	DeliveredAt       *time.Time `json:"delivered_at"`
	LeaseExpiresAt    *time.Time `json:"lease_expires_at"`
	Retryable         bool       `json:"retryable"`
}

// emailJobRetryable reports whether an admin may requeue a job. Terminal
// states can be resent; a processing job is retryable only once its worker
// lease has expired, so an in-flight send is never raced.
func emailJobRetryable(status string, lease *time.Time, now time.Time) bool {
	switch status {
	case emailoutbox.StatusFailed, emailoutbox.StatusSent, emailoutbox.StatusDelivered:
		return true
	case emailoutbox.StatusProcessing:
		return lease == nil || lease.Before(now)
	default:
		return false
	}
}

// listEmailJobs returns outbox rows for the admin email dashboard.
func (a *API) listEmailJobs(c *gin.Context) {
	status := strings.TrimSpace(c.Query("status"))
	search := strings.TrimSpace(c.Query("search"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if offset < 0 {
		offset = 0
	}

	where := "WHERE 1=1"
	args := []any{}
	switch status {
	case "", "all":
	case emailoutbox.StatusPending, emailoutbox.StatusProcessing, emailoutbox.StatusSent,
		emailoutbox.StatusDelivered, emailoutbox.StatusFailed:
		args = append(args, status)
		where += fmt.Sprintf(" AND status = $%d", len(args))
	default:
		fail(c, http.StatusBadRequest, "invalid_status", "Choose a valid email status.")
		return
	}
	if search != "" {
		args = append(args, "%"+search+"%")
		position := len(args)
		where += fmt.Sprintf(" AND (to_email ILIKE $%d OR subject ILIKE $%d OR kind ILIKE $%d)", position, position, position)
	}

	var total int64
	if err := a.svc.DB.QueryRow(c.Request.Context(), "SELECT count(*) FROM email_jobs "+where, args...).Scan(&total); err != nil {
		a.handleServiceError(c, err)
		return
	}

	queryArgs := append(append([]any{}, args...), limit, offset)
	rows, err := a.svc.DB.Query(c.Request.Context(), `
		SELECT id, kind, to_email, subject, status, attempts, max_attempts,
		       last_error, provider_message_id, created_at, sent_at, delivered_at,
		       lease_expires_at
		FROM email_jobs `+where+`
		ORDER BY created_at DESC
		LIMIT $`+strconv.Itoa(len(args)+1)+` OFFSET $`+strconv.Itoa(len(args)+2), queryArgs...)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	defer rows.Close()

	jobs := make([]emailJobDTO, 0, limit)
	for rows.Next() {
		var job emailJobDTO
		if err := rows.Scan(
			&job.ID, &job.Kind, &job.To, &job.Subject, &job.Status, &job.Attempts,
			&job.MaxAttempts, &job.LastError, &job.ProviderMessageID, &job.CreatedAt,
			&job.SentAt, &job.DeliveredAt, &job.LeaseExpiresAt,
		); err != nil {
			a.handleServiceError(c, err)
			return
		}
		job.Retryable = emailJobRetryable(job.Status, job.LeaseExpiresAt, time.Now())
		jobs = append(jobs, job)
	}
	if err := rows.Err(); err != nil {
		a.handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"jobs": jobs, "total": total, "limit": limit, "offset": offset})
}

// adminEmailStats summarises the outbox for the admin dashboard.
func (a *API) adminEmailStats(c *gin.Context) {
	ctx := c.Request.Context()
	statuses := map[string]int64{
		emailoutbox.StatusPending:    0,
		emailoutbox.StatusProcessing: 0,
		emailoutbox.StatusSent:       0,
		emailoutbox.StatusDelivered:  0,
		emailoutbox.StatusFailed:     0,
	}
	rows, err := a.svc.DB.Query(ctx, `SELECT status, count(*) FROM email_jobs GROUP BY status`)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	var total int64
	for rows.Next() {
		var name string
		var count int64
		if err := rows.Scan(&name, &count); err != nil {
			rows.Close()
			a.handleServiceError(c, err)
			return
		}
		statuses[name] = count
		total += count
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		a.handleServiceError(c, err)
		return
	}

	var today, sentDay, deliveredDay, failedHour, failedDay, failedWeek, pending, processing int64
	err = a.svc.DB.QueryRow(ctx, `
		SELECT
		  count(*) FILTER (WHERE created_at >= date_trunc('day', now())),
		  count(*) FILTER (WHERE status = 'sent' AND updated_at >= now() - interval '24 hours'),
		  count(*) FILTER (WHERE status = 'delivered' AND delivered_at >= now() - interval '24 hours'),
		  count(*) FILTER (WHERE status = 'failed' AND updated_at >= now() - interval '1 hour'),
		  count(*) FILTER (WHERE status = 'failed' AND updated_at >= now() - interval '24 hours'),
		  count(*) FILTER (WHERE status = 'failed' AND updated_at >= now() - interval '7 days'),
		  count(*) FILTER (WHERE status = 'pending'),
		  count(*) FILTER (WHERE status = 'processing')
		FROM email_jobs`).
		Scan(&today, &sentDay, &deliveredDay, &failedHour, &failedDay, &failedWeek, &pending, &processing)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"statuses":           statuses,
		"total":              total,
		"today":              today,
		"sent_last_24h":      sentDay,
		"delivered_last_24h": deliveredDay,
		"failed_last_hour":   failedHour,
		"failed_last_24h":    failedDay,
		"failed_last_7d":     failedWeek,
		"pending":            pending + processing,
	})
}

// adminEmailSettings reports the delivery policy and sender configuration.
func (a *API) adminEmailSettings(c *gin.Context) {
	schedule := make([]int, 0, 5)
	for attempt := 1; attempt <= 5; attempt++ {
		schedule = append(schedule, int(emailoutbox.RetryDelay(attempt).Seconds()))
	}
	c.JSON(http.StatusOK, gin.H{
		"retry_limit":            a.cfg.EmailRetryLimit,
		"max_attempts":           a.cfg.EmailRetryLimit + 1,
		"retry_schedule_seconds": schedule,
		"auth_from":              a.cfg.PlunkFromEmail,
		"support_from":           a.cfg.PlunkSupportFromEmail,
		"welcome_from":           a.cfg.PlunkWelcomeFromEmail,
		"plunk_configured":       a.cfg.PlunkSecretKey != "",
		"webhook_configured":     a.cfg.PlunkWebhookSecret != "",
		"worker": gin.H{
			"poll_seconds":  15,
			"lease_seconds": 120,
		},
		"failure_alerts": gin.H{
			"enabled":          a.cfg.EmailFailureAlertThreshold > 0,
			"threshold":        a.cfg.EmailFailureAlertThreshold,
			"window_minutes":   60,
			"cooldown_minutes": 60,
		},
	})
}

// retryEmailJob requeues a failed, sent, delivered or abandoned job. The job
// gets a fresh idempotency key and provider id so a resend is not deduplicated
// against the original delivery.
func (a *API) retryEmailJob(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_email_job", "That email job id is invalid.")
		return
	}

	ctx := c.Request.Context()
	var status string
	var lease *time.Time
	err = a.svc.DB.QueryRow(ctx, `SELECT status, lease_expires_at FROM email_jobs WHERE id = $1`, id).
		Scan(&status, &lease)
	if errors.Is(err, pgx.ErrNoRows) {
		fail(c, http.StatusNotFound, "email_not_found", "That email job no longer exists.")
		return
	}
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	if !emailJobRetryable(status, lease, time.Now()) {
		fail(c, http.StatusConflict, "email_not_retryable", "This email is still being delivered or is already queued.")
		return
	}

	tag, err := a.svc.DB.Exec(ctx, `
		UPDATE email_jobs
		SET status = 'pending', attempts = 0, next_attempt_at = now(),
		    lease_expires_at = NULL, last_error = NULL,
		    provider_message_id = NULL, sent_at = NULL, delivered_at = NULL,
		    idempotency_key = $2, updated_at = now()
		WHERE id = $1
		  AND (status IN ('failed', 'sent', 'delivered')
		       OR (status = 'processing' AND (lease_expires_at IS NULL OR lease_expires_at < now())))`,
		id, uuid.NewString())
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	if tag.RowsAffected() == 0 {
		fail(c, http.StatusConflict, "email_not_retryable", "This email started delivering again; refresh and check its status.")
		return
	}

	a.svc.Audit(ctx, service.AuditEntry{
		ActorID:    actorID(c),
		Action:     "admin.email_retried",
		EntityType: "email_job",
		EntityID:   &id,
		Metadata:   map[string]any{"previous_status": status},
		IP:         c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
	})
	c.JSON(http.StatusOK, gin.H{"retried": true, "previous_status": status})
}
