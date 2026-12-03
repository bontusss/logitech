package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type analyticsBucket struct {
	key   string
	label string
	start time.Time
	end   time.Time
}

func analyticsBuckets(rangeKey string, loc *time.Location) (string, []analyticsBucket) {
	now := time.Now().In(loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)

	switch rangeKey {
	case "7d", "30d":
		count := 7
		if rangeKey == "30d" {
			count = 30
		}
		start := today.AddDate(0, 0, -(count - 1))
		buckets := make([]analyticsBucket, 0, count)
		for i := 0; i < count; i++ {
			day := start.AddDate(0, 0, i)
			label := day.Format("2 Jan")
			if count <= 7 {
				label = day.Format("Mon 2")
			}
			buckets = append(buckets, analyticsBucket{
				key: day.Format("2006-01-02"), label: label,
				start: day, end: day.AddDate(0, 0, 1),
			})
		}
		return "day", buckets
	case "90d":
		monday := today.AddDate(0, 0, -((int(today.Weekday()) + 6) % 7))
		start := monday.AddDate(0, 0, -12*7)
		buckets := make([]analyticsBucket, 0, 13)
		for i := 0; i < 13; i++ {
			week := start.AddDate(0, 0, i*7)
			buckets = append(buckets, analyticsBucket{
				key: week.Format("2006-01-02"), label: week.Format("2 Jan"),
				start: week, end: week.AddDate(0, 0, 7),
			})
		}
		return "week", buckets
	default:
		month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
		start := month.AddDate(0, -11, 0)
		buckets := make([]analyticsBucket, 0, 12)
		for i := 0; i < 12; i++ {
			first := start.AddDate(0, i, 0)
			buckets = append(buckets, analyticsBucket{
				key: first.Format("2006-01-02"), label: first.Format("Jan 06"),
				start: first, end: first.AddDate(0, 1, 0),
			})
		}
		return "month", buckets
	}
}

// providerAnalytics is a read-only rollup for a provider's own deliveries. It
// reports gross booking value separately from net provider earnings so revenue
// is never confused with money owed to the provider.
func (a *API) providerAnalytics(c *gin.Context) {
	tenant, _ := currentTenant(c)
	ctx := c.Request.Context()

	rangeKey := c.DefaultQuery("range", "30d")
	switch rangeKey {
	case "7d", "30d", "90d", "12m":
	default:
		rangeKey = "30d"
	}
	loc, err := time.LoadLocation(a.cfg.BusinessTimezone)
	if err != nil {
		loc = time.UTC
	}
	bucket, buckets := analyticsBuckets(rangeKey, loc)
	tz := a.cfg.BusinessTimezone
	from := buckets[0].start

	var (
		bookings, delivered, cancelled, pending, uniqueCustomers int64
		gross, commission, net, averageHours                     int64
	)
	err = a.svc.DB.QueryRow(ctx, `
		SELECT
		  (SELECT count(*) FROM deliveries WHERE company_id = $1 AND created_at >= $2),
		  (SELECT count(*) FROM deliveries WHERE company_id = $1
		     AND COALESCE(delivery_verified_at, delivered_at) >= $2),
		  (SELECT count(*) FROM deliveries WHERE company_id = $1
		     AND (status = 'cancelled' OR request_status IN ('cancelled', 'declined', 'expired'))
		     AND updated_at >= $2),
		  (SELECT count(*) FROM deliveries WHERE company_id = $1
		     AND request_status = 'pending' AND status NOT IN ('delivered', 'cancelled')),
		  (SELECT count(DISTINCT customer_id) FROM deliveries
		     WHERE company_id = $1 AND customer_id IS NOT NULL AND created_at >= $2),
		  (SELECT COALESCE(SUM(gross_minor), 0)::bigint FROM provider_ledger_entries
		     WHERE company_id = $1 AND status IN ('available', 'payout_processing', 'paid')
		       AND available_at >= $2),
		  (SELECT COALESCE(SUM(commission_minor), 0)::bigint FROM provider_ledger_entries
		     WHERE company_id = $1 AND status IN ('available', 'payout_processing', 'paid')
		       AND available_at >= $2),
		  (SELECT COALESCE(SUM(net_minor), 0)::bigint FROM provider_ledger_entries
		     WHERE company_id = $1 AND status IN ('available', 'payout_processing', 'paid')
		       AND available_at >= $2),
		  (SELECT COALESCE(ROUND(AVG(EXTRACT(EPOCH FROM (COALESCE(delivery_verified_at, delivered_at) - accepted_at)) / 3600.0)), 0)::bigint
		     FROM deliveries WHERE company_id = $1 AND accepted_at IS NOT NULL
		       AND COALESCE(delivery_verified_at, delivered_at) >= $2)
	`, tenant.CompanyID, from).Scan(&bookings, &delivered, &cancelled, &pending,
		&uniqueCustomers, &gross, &commission, &net, &averageHours)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}

	completionRate := 0.0
	if delivered+cancelled > 0 {
		completionRate = float64(delivered) / float64(delivered+cancelled) * 100
	}

	type point struct {
		bookings  int64
		delivered int64
		gross     int64
		net       int64
	}
	points := make(map[string]*point, len(buckets))
	series := make([]gin.H, 0, len(buckets))
	for _, item := range buckets {
		points[item.key] = &point{}
	}

	bookingsRows, err := a.svc.DB.Query(ctx, `
		SELECT to_char(date_trunc($3, created_at AT TIME ZONE $4), 'YYYY-MM-DD'),
		       count(*), count(*) FILTER (WHERE COALESCE(delivery_verified_at, delivered_at) IS NOT NULL)
		FROM deliveries
		WHERE company_id = $1 AND created_at >= $2
		GROUP BY 1`, tenant.CompanyID, from, bucket, tz)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	for bookingsRows.Next() {
		var key string
		var total, done int64
		if bookingsRows.Scan(&key, &total, &done) == nil {
			if item, ok := points[key]; ok {
				item.bookings = total
				item.delivered = done
			}
		}
	}
	bookingsRows.Close()

	deliveredRows, err := a.svc.DB.Query(ctx, `
		SELECT to_char(date_trunc($3, COALESCE(delivery_verified_at, delivered_at) AT TIME ZONE $4), 'YYYY-MM-DD'),
		       count(*)
		FROM deliveries
		WHERE company_id = $1 AND COALESCE(delivery_verified_at, delivered_at) >= $2
		GROUP BY 1`, tenant.CompanyID, from, bucket, tz)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	completedByBucket := map[string]int64{}
	for deliveredRows.Next() {
		var key string
		var count int64
		if deliveredRows.Scan(&key, &count) == nil {
			completedByBucket[key] = count
		}
	}
	deliveredRows.Close()

	earningsRows, err := a.svc.DB.Query(ctx, `
		SELECT to_char(date_trunc($3, available_at AT TIME ZONE $4), 'YYYY-MM-DD'),
		       COALESCE(SUM(gross_minor), 0)::bigint, COALESCE(SUM(net_minor), 0)::bigint
		FROM provider_ledger_entries
		WHERE company_id = $1 AND status IN ('available', 'payout_processing', 'paid')
		  AND available_at >= $2
		GROUP BY 1`, tenant.CompanyID, from, bucket, tz)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	earningsByBucket := map[string][2]int64{}
	for earningsRows.Next() {
		var key string
		var grossAmount, netAmount int64
		if earningsRows.Scan(&key, &grossAmount, &netAmount) == nil {
			earningsByBucket[key] = [2]int64{grossAmount, netAmount}
		}
	}
	earningsRows.Close()

	for _, item := range buckets {
		values := points[item.key]
		earnings := earningsByBucket[item.key]
		series = append(series, gin.H{
			"key": item.key, "label": item.label,
			"bookings": values.bookings, "delivered": completedByBucket[item.key],
			"gross_minor": earnings[0], "net_minor": earnings[1],
		})
	}

	statusBreakdown, err := a.analyticsKeyCounts(ctx,
		`SELECT status, count(*) FROM deliveries WHERE company_id = $1 AND created_at >= $2
		 GROUP BY status ORDER BY count(*) DESC`, tenant.CompanyID, from)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	paymentMix, err := a.analyticsKeyCountAmounts(ctx, `
		SELECT CASE
		         WHEN NOT is_paid THEN 'unpaid'
		         WHEN payment_method IS NULL OR payment_method = '' THEN 'other'
		         ELSE payment_method
		       END AS method,
		       count(*), COALESCE(SUM(delivery_price_minor) FILTER (WHERE is_paid), 0)::bigint
		FROM deliveries WHERE company_id = $1 AND created_at >= $2
		GROUP BY 1 ORDER BY count(*) DESC`, tenant.CompanyID, from)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	destinations, err := a.analyticsKeyCountAmounts(ctx, `
		SELECT dropoff_address,
		       count(*),
		       COALESCE(SUM(delivery_price_minor) FILTER (
		         WHERE COALESCE(delivery_verified_at, delivered_at) IS NOT NULL), 0)::bigint
		FROM deliveries WHERE company_id = $1 AND created_at >= $2
		GROUP BY dropoff_address ORDER BY count(*) DESC LIMIT 8`, tenant.CompanyID, from)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	speedMix, err := a.analyticsKeyCounts(ctx, `
		SELECT delivery_speed, count(*) FROM deliveries
		WHERE company_id = $1 AND created_at >= $2
		GROUP BY delivery_speed ORDER BY count(*) DESC`, tenant.CompanyID, from)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"period": gin.H{
			"range": rangeKey, "bucket": bucket,
			"from": from.Format("2006-01-02"), "to": time.Now().In(loc).Format("2006-01-02"),
			"timezone": tz,
		},
		"summary": gin.H{
			"bookings": bookings, "delivered": delivered, "cancelled": cancelled,
			"pending_requests": pending, "unique_customers": uniqueCustomers,
			"completion_rate":        completionRate,
			"average_delivery_hours": averageHours,
			"gross_minor":            gross, "commission_minor": commission, "net_minor": net,
		},
		"series":           series,
		"status_breakdown": statusBreakdown,
		"payment_mix":      paymentMix,
		"destinations":     destinations,
		"speed_mix":        speedMix,
	})
}

func (a *API) analyticsKeyCounts(ctx context.Context, query string, args ...any) ([]gin.H, error) {
	rows, err := a.svc.DB.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]gin.H, 0)
	for rows.Next() {
		var key string
		var count int64
		if rows.Scan(&key, &count) == nil {
			result = append(result, gin.H{"key": key, "count": count})
		}
	}
	return result, rows.Err()
}

func (a *API) analyticsKeyCountAmounts(ctx context.Context, query string, args ...any) ([]gin.H, error) {
	rows, err := a.svc.DB.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]gin.H, 0)
	for rows.Next() {
		var key string
		var count, amount int64
		if rows.Scan(&key, &count, &amount) == nil {
			result = append(result, gin.H{"key": key, "count": count, "amount_minor": amount})
		}
	}
	return result, rows.Err()
}
