package service

import (
	"context"
	"fmt"
	"time"
)

// AdminAnalytics returns platform-wide marketplace, growth and operational
// statistics for the admin dashboard. from is inclusive and to is exclusive.
type AdminAnalytics struct {
	Period     AdminAnalyticsPeriod     `json:"period"`
	Summary    AdminAnalyticsSummary    `json:"summary"`
	Operations AdminAnalyticsOperations `json:"operations"`
	Growth     []AdminGrowthPoint       `json:"growth"`
}

type AdminAnalyticsPeriod struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Bucket string `json:"bucket"`
}

type AdminAnalyticsSummary struct {
	BusinessCount       int `json:"business_count"`
	UserCount           int `json:"user_count"`
	ActiveProviderCount int `json:"active_provider_count"`
	ShipperCount        int `json:"shipper_count"`
	BookingCount        int `json:"booking_count"`
}

type AdminAnalyticsOperations struct {
	PendingRequests       int     `json:"pending_requests"`
	ActiveDeliveries      int     `json:"active_deliveries"`
	DeliveredInPeriod     int     `json:"delivered_in_period"`
	CancelledInPeriod     int     `json:"cancelled_in_period"`
	OpenIssues            int     `json:"open_issues"`
	CompletionRate        float64 `json:"completion_rate"`
	DeliveryValueInPeriod float64 `json:"delivery_value_in_period"`
	AverageDeliveryPrice  float64 `json:"average_delivery_price"`
}

type AdminGrowthPoint struct {
	Start          string `json:"start"`
	Label          string `json:"label"`
	BusinessCount  int    `json:"business_count"`
	ShipperCount   int    `json:"shipper_count"`
	BookingCount   int    `json:"booking_count"`
	DeliveredCount int    `json:"delivered_count"`
}

func (s *Service) AdminAnalytics(ctx context.Context, from, to time.Time) (*AdminAnalytics, error) {
	var analytics AdminAnalytics

	days := int(to.Sub(from).Hours() / 24)
	bucket := "month"
	interval := "1 month"
	switch {
	case days <= 14:
		bucket = "day"
		interval = "1 day"
	case days <= 120:
		bucket = "week"
		interval = "1 week"
	}

	analytics.Period = AdminAnalyticsPeriod{
		From:   from.Format("2006-01-02"),
		To:     to.AddDate(0, 0, -1).Format("2006-01-02"),
		Bucket: bucket,
	}

	var deliveredInPeriod int
	var cancelledInPeriod int
	err := s.DB.QueryRow(ctx, `
		SELECT
			(SELECT count(*) FROM companies WHERE deleted_at IS NULL),
			(SELECT count(*) FROM users
				WHERE deleted_at IS NULL AND status = 'active' AND account_type <> 'platform'),
			(SELECT count(*) FROM companies
				WHERE deleted_at IS NULL AND status = 'verified'),
			(SELECT count(*) FROM users
				WHERE deleted_at IS NULL AND status = 'active' AND account_type = 'customer'),
			(SELECT count(*) FROM deliveries
				WHERE created_at >= $1 AND created_at < $2),
			(SELECT count(*) FROM deliveries
				WHERE request_status = 'pending' AND status NOT IN ('delivered', 'cancelled')),
			(SELECT count(*) FROM deliveries
				WHERE status IN ('assigned', 'picked_up', 'in_transit')),
			(SELECT count(DISTINCT e.delivery_id) FROM delivery_timeline_events e
				WHERE e.status = 'delivered' AND e.created_at >= $1 AND e.created_at < $2),
			(SELECT count(DISTINCT e.delivery_id) FROM delivery_timeline_events e
				WHERE e.status = 'cancelled' AND e.created_at >= $1 AND e.created_at < $2),
			(SELECT count(*) FROM delivery_issues WHERE status = 'open'),
			(SELECT COALESCE(sum(d.delivery_price_minor), 0)::float8 / 100.0 FROM deliveries d
				WHERE d.status = 'delivered' AND EXISTS (
					SELECT 1 FROM delivery_timeline_events e
					WHERE e.delivery_id = d.id AND e.status = 'delivered'
						AND e.created_at >= $1 AND e.created_at < $2
				)),
			(SELECT COALESCE(avg(d.delivery_price_minor), 0)::float8 / 100.0 FROM deliveries d
				WHERE d.status = 'delivered' AND EXISTS (
					SELECT 1 FROM delivery_timeline_events e
					WHERE e.delivery_id = d.id AND e.status = 'delivered'
						AND e.created_at >= $1 AND e.created_at < $2
				))
	`, from, to).Scan(
		&analytics.Summary.BusinessCount,
		&analytics.Summary.UserCount,
		&analytics.Summary.ActiveProviderCount,
		&analytics.Summary.ShipperCount,
		&analytics.Summary.BookingCount,
		&analytics.Operations.PendingRequests,
		&analytics.Operations.ActiveDeliveries,
		&deliveredInPeriod,
		&cancelledInPeriod,
		&analytics.Operations.OpenIssues,
		&analytics.Operations.DeliveryValueInPeriod,
		&analytics.Operations.AverageDeliveryPrice,
	)
	if err != nil {
		return nil, fmt.Errorf("load admin analytics: %w", err)
	}

	analytics.Operations.DeliveredInPeriod = deliveredInPeriod
	analytics.Operations.CancelledInPeriod = cancelledInPeriod
	if deliveredInPeriod+cancelledInPeriod > 0 {
		analytics.Operations.CompletionRate = float64(deliveredInPeriod) /
			float64(deliveredInPeriod+cancelledInPeriod) * 100
	}

	rows, err := s.DB.Query(ctx, `
		WITH bounds AS (
			SELECT $1::timestamptz AS from_ts, $2::timestamptz AS to_ts
		),
		buckets AS (
			SELECT
				GREATEST(gs, b.from_ts) AS bucket_start,
				LEAST(gs + $3::interval, b.to_ts) AS bucket_end
			FROM bounds b
			CROSS JOIN LATERAL generate_series(
				CASE WHEN $4::text = 'month' THEN date_trunc('month', b.from_ts) ELSE b.from_ts END,
				b.to_ts - interval '1 second',
				$3::interval
			) gs
		)
		SELECT
			to_char(bucket_start, 'YYYY-MM-DD'),
			(SELECT count(*) FROM companies c
				WHERE c.deleted_at IS NULL
					AND c.created_at >= bucket_start
					AND c.created_at < bucket_end),
			(SELECT count(*) FROM users u
				WHERE u.deleted_at IS NULL AND u.account_type = 'customer'
					AND u.created_at >= bucket_start
					AND u.created_at < bucket_end),
			(SELECT count(*) FROM deliveries d
				WHERE d.created_at >= bucket_start
					AND d.created_at < bucket_end),
			(SELECT count(DISTINCT e.delivery_id) FROM delivery_timeline_events e
				WHERE e.status = 'delivered'
					AND e.created_at >= bucket_start
					AND e.created_at < bucket_end)
		FROM buckets
		ORDER BY bucket_start
	`, from, to, interval, bucket)
	if err != nil {
		return nil, fmt.Errorf("load admin growth: %w", err)
	}
	defer rows.Close()

	analytics.Growth = make([]AdminGrowthPoint, 0, 12)
	for rows.Next() {
		var point AdminGrowthPoint
		if err := rows.Scan(
			&point.Start,
			&point.BusinessCount,
			&point.ShipperCount,
			&point.BookingCount,
			&point.DeliveredCount,
		); err != nil {
			return nil, fmt.Errorf("scan admin growth: %w", err)
		}
		if start, err := time.Parse("2006-01-02", point.Start); err == nil {
			switch bucket {
			case "day":
				point.Label = start.Format("2 Jan 2006")
			case "week":
				point.Label = "Wk of " + start.Format("2 Jan 2006")
			default:
				point.Label = start.Format("Jan 2006")
			}
		}
		analytics.Growth = append(analytics.Growth, point)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read admin growth: %w", err)
	}

	return &analytics, nil
}
