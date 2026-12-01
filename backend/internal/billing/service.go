package billing

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Mailer is the billing notification boundary; mailer.Mailer satisfies it.
type Mailer interface {
	SendSubscriptionConfirmed(ctx context.Context, to, fullName, plan, amount, currency, nextBilling string) error
	SendPaymentFailed(ctx context.Context, to, fullName, plan, amount, currency, retryURL string) error
	SendRenewalReminder(ctx context.Context, to, fullName, plan, amount, currency, renewalDate string) error
	SendSubscriptionEnded(ctx context.Context, to, fullName, plan string) error
}

type Service struct {
	DB           *pgxpool.Pool
	Client       *Client
	Mailer       Mailer
	Log          *slog.Logger
	AppURL       string
	GraceDays    int
	ReminderDays int
}

func NewService(db *pgxpool.Pool, client *Client, mailer Mailer, log *slog.Logger, appURL string, graceDays, reminderDays int) *Service {
	if graceDays <= 0 {
		graceDays = 7
	}
	if reminderDays <= 0 {
		reminderDays = 3
	}
	return &Service{
		DB: db, Client: client, Mailer: mailer, Log: log,
		AppURL: strings.TrimRight(appURL, "/"), GraceDays: graceDays, ReminderDays: reminderDays,
	}
}

func (s *Service) BachsEnabled() bool { return s.Client != nil && s.Client.Enabled() }

const planColumns = `id, code, audience, name, description, price_amount::text, currency,
	billing_interval, interval_count, trial_days, features, entitlements,
	bachs_product_id, is_free, is_active, sort_order`

type planScanner interface {
	Scan(dest ...any) error
}

func scanPlan(row planScanner) (*Plan, error) {
	var plan Plan
	var features, entitlements []byte
	if err := row.Scan(
		&plan.ID, &plan.Code, &plan.Audience, &plan.Name, &plan.Description,
		&plan.PriceAmount, &plan.Currency, &plan.BillingInterval, &plan.IntervalCount,
		&plan.TrialDays, &features, &entitlements, &plan.BachsProductID,
		&plan.IsFree, &plan.IsActive, &plan.SortOrder,
	); err != nil {
		return nil, err
	}
	_ = json.Unmarshal(features, &plan.Features)
	if plan.Features == nil {
		plan.Features = []string{}
	}
	_ = json.Unmarshal(entitlements, &plan.Entitlements)
	if plan.Entitlements == nil {
		plan.Entitlements = Entitlements{}
	}
	return &plan, nil
}

func (s *Service) ListPlans(ctx context.Context, audience string, activeOnly bool) ([]Plan, error) {
	query := `SELECT ` + planColumns + ` FROM billing_plans`
	clauses := []string{}
	args := []any{}
	if audience != "" {
		args = append(args, audience)
		clauses = append(clauses, fmt.Sprintf("audience = $%d", len(args)))
	}
	if activeOnly {
		clauses = append(clauses, "is_active = true")
	}
	if len(clauses) > 0 {
		query += " WHERE " + strings.Join(clauses, " AND ")
	}
	query += " ORDER BY audience, sort_order, price_amount"

	rows, err := s.DB.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	plans := []Plan{}
	for rows.Next() {
		plan, err := scanPlan(rows)
		if err != nil {
			return nil, err
		}
		plans = append(plans, *plan)
	}
	return plans, rows.Err()
}

// AdminAnalytics returns platform-wide marketplace, revenue, growth and
// operational statistics for the admin dashboard. from is inclusive and to is
// exclusive, so callers can pass a date range without end-of-day ambiguity.
// Counts come from the live tables rather than cached figures so the dashboard
// can be trusted after an approval, booking or payment.
func (s *Service) AdminAnalytics(ctx context.Context, from, to time.Time) (*AdminAnalytics, error) {
	var analytics AdminAnalytics

	// Short ranges get daily points, medium ranges weekly points, and longer
	// ranges monthly points. This keeps the growth panel readable at any span.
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
			(SELECT COALESCE(sum(amount_paid), 0)::float8 FROM billing_invoices
				WHERE status = 'paid' AND paid_at >= $1 AND paid_at < $2),
			(SELECT count(*) FROM billing_subscriptions WHERE status = 'active'),
			(SELECT count(*) FROM billing_subscriptions WHERE status IN ('past_due', 'unpaid')),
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
		&analytics.Summary.RevenueInPeriod,
		&analytics.Summary.ActiveSubscriptionCount,
		&analytics.Summary.PastDueSubscriptionCount,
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
					AND e.created_at < bucket_end),
			(SELECT COALESCE(sum(bi.amount_paid), 0)::float8 FROM billing_invoices bi
				WHERE bi.status = 'paid'
					AND bi.paid_at >= bucket_start
					AND bi.paid_at < bucket_end)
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
			&point.Revenue,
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

// AdminAnalytics is the platform-wide dashboard payload.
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
	BusinessCount            int     `json:"business_count"`
	UserCount                int     `json:"user_count"`
	ActiveProviderCount      int     `json:"active_provider_count"`
	ShipperCount             int     `json:"shipper_count"`
	BookingCount             int     `json:"booking_count"`
	RevenueInPeriod          float64 `json:"revenue_in_period"`
	ActiveSubscriptionCount  int     `json:"active_subscription_count"`
	PastDueSubscriptionCount int     `json:"past_due_subscription_count"`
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
	Start          string  `json:"start"`
	Label          string  `json:"label"`
	BusinessCount  int     `json:"business_count"`
	ShipperCount   int     `json:"shipper_count"`
	BookingCount   int     `json:"booking_count"`
	DeliveredCount int     `json:"delivered_count"`
	Revenue        float64 `json:"revenue"`
}

// PlanByCode returns an active or inactive plan by its stable code.
func (s *Service) PlanByCode(ctx context.Context, code string) (*Plan, error) {
	return s.planByCode(ctx, code)
}

// SyncProduct creates the matching Bachs product for a plan and stores its id.
func (s *Service) SyncProduct(ctx context.Context, planCode string) (*Plan, error) {
	plan, err := s.planByCode(ctx, planCode)
	if err != nil {
		return nil, err
	}
	if plan.IsFree {
		return plan, nil
	}
	if !s.BachsEnabled() {
		return nil, ErrProviderDisabled
	}
	productID, err := s.Client.CreateProduct(ctx, "BOL "+plan.Name, plan.PriceAmount, plan.Currency,
		plan.BillingInterval, plan.IntervalCount, plan.TrialDays,
		"bol-product-"+plan.Code+"-"+plan.PriceAmount)
	if err != nil {
		return nil, err
	}
	if _, err := s.DB.Exec(ctx, `UPDATE billing_plans SET bachs_product_id = $2 WHERE id = $1`, plan.ID, productID); err != nil {
		return nil, err
	}
	plan.BachsProductID = &productID
	return plan, nil
}

// AssignPlan sets a plan manually from the platform admin console.
func (s *Service) AssignPlan(ctx context.Context, owner Owner, planCode string) error {
	plan, err := s.planByCode(ctx, planCode)
	if err != nil {
		return err
	}
	if plan.Audience != owner.Audience() {
		return ErrPlanUnavailable
	}
	if err := s.EnsureOwner(ctx, owner); err != nil {
		return err
	}
	_, err = s.DB.Exec(ctx, `
		UPDATE billing_subscriptions
		SET plan_id = $2, status = 'active', provider = 'manual',
		    provider_subscription_id = NULL, amount = $3::numeric, currency = $4,
		    current_period_start = NULL, current_period_end = NULL, next_billed_at = NULL,
		    cancel_at_period_end = false, canceled_at = NULL, grace_until = NULL,
		    pending_plan_id = NULL, updated_at = now()
		WHERE (company_id = $1 OR user_id = $1)`, owner.ID(), plan.ID, plan.PriceAmount, plan.Currency)
	return err
}

func (s *Service) planByCode(ctx context.Context, code string) (*Plan, error) {
	row := s.DB.QueryRow(ctx, `SELECT `+planColumns+` FROM billing_plans WHERE code = $1`, code)
	plan, err := scanPlan(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return plan, err
}

func (s *Service) planByID(ctx context.Context, id uuid.UUID) (*Plan, error) {
	row := s.DB.QueryRow(ctx, `SELECT `+planColumns+` FROM billing_plans WHERE id = $1`, id)
	plan, err := scanPlan(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return plan, err
}

func (s *Service) freePlan(ctx context.Context, audience string) (*Plan, error) {
	row := s.DB.QueryRow(ctx, `SELECT `+planColumns+` FROM billing_plans
		WHERE audience = $1 AND is_free = true AND is_active = true
		ORDER BY sort_order LIMIT 1`, audience)
	plan, err := scanPlan(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return plan, err
}

func (s *Service) EnsureOwner(ctx context.Context, owner Owner) error {
	if !owner.Valid() {
		return errors.New("billing: invalid owner")
	}
	var exists bool
	if owner.CompanyID != nil {
		err := s.DB.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM billing_subscriptions WHERE company_id = $1)`, *owner.CompanyID).Scan(&exists)
		if err != nil {
			return err
		}
	} else {
		err := s.DB.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM billing_subscriptions WHERE user_id = $1)`, *owner.UserID).Scan(&exists)
		if err != nil {
			return err
		}
	}
	if exists {
		return nil
	}
	free, err := s.freePlan(ctx, owner.Audience())
	if err != nil {
		return err
	}
	_, err = s.DB.Exec(ctx, `
		INSERT INTO billing_subscriptions (company_id, user_id, plan_id, status, provider, currency, amount)
		VALUES ($1, $2, $3, 'active', 'none', $4, 0)
		ON CONFLICT DO NOTHING`, owner.CompanyID, owner.UserID, free.ID, free.Currency)
	return err
}

const subscriptionColumns = `id, company_id, user_id, plan_id, pending_plan_id, status,
	provider, provider_customer_id, provider_subscription_id, currency, amount::text,
	current_period_start, current_period_end, next_billed_at, cancel_at_period_end,
	canceled_at, trial_end, grace_until, provider_event_at, created_at, updated_at`

func scanSubscription(row planScanner) (*Subscription, error) {
	var sub Subscription
	err := row.Scan(
		&sub.ID, &sub.CompanyID, &sub.UserID, &sub.PlanID, &sub.PendingPlanID,
		&sub.Status, &sub.Provider, &sub.ProviderCustomerID, &sub.ProviderSubscriptionID,
		&sub.Currency, &sub.Amount, &sub.CurrentPeriodStart, &sub.CurrentPeriodEnd,
		&sub.NextBilledAt, &sub.CancelAtPeriodEnd, &sub.CanceledAt, &sub.TrialEnd,
		&sub.GraceUntil, &sub.ProviderEventAt, &sub.CreatedAt, &sub.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

func (s *Service) loadSubscription(ctx context.Context, owner Owner) (*Subscription, error) {
	var row pgx.Row
	if owner.CompanyID != nil {
		row = s.DB.QueryRow(ctx, `SELECT `+subscriptionColumns+` FROM billing_subscriptions WHERE company_id = $1`, *owner.CompanyID)
	} else {
		row = s.DB.QueryRow(ctx, `SELECT `+subscriptionColumns+` FROM billing_subscriptions WHERE user_id = $1`, *owner.UserID)
	}
	sub, err := scanSubscription(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if sub.Plan, err = s.planByID(ctx, sub.PlanID); err != nil {
		return nil, err
	}
	if sub.PendingPlanID != nil {
		sub.PendingPlan, _ = s.planByID(ctx, *sub.PendingPlanID)
	}
	return sub, nil
}

func (s *Service) Subscription(ctx context.Context, owner Owner) (*Subscription, error) {
	if err := s.EnsureOwner(ctx, owner); err != nil {
		return nil, err
	}
	return s.loadSubscription(ctx, owner)
}

// EffectivePlan returns the plan whose entitlements currently apply. Expired
// or ended subscriptions fall back to the free plan without deleting history.
func (s *Service) EffectivePlan(ctx context.Context, owner Owner, sub *Subscription) (*Plan, error) {
	if sub == nil || !sub.HasAccess(time.Now()) {
		return s.freePlan(ctx, owner.Audience())
	}
	if sub.Plan != nil {
		return sub.Plan, nil
	}
	return s.planByID(ctx, sub.PlanID)
}

func (s *Service) Entitlements(ctx context.Context, owner Owner) (Entitlements, error) {
	sub, err := s.Subscription(ctx, owner)
	if err != nil {
		return nil, err
	}
	plan, err := s.EffectivePlan(ctx, owner, sub)
	if err != nil {
		return nil, err
	}
	return plan.Entitlements, nil
}

// CheckFeature returns ErrPlanLimit when the current plan does not include a
// boolean feature.
func (s *Service) CheckFeature(ctx context.Context, owner Owner, key string) error {
	entitlements, err := s.Entitlements(ctx, owner)
	if err != nil {
		return err
	}
	if !entitlements.Bool(key) {
		return fmt.Errorf("%w: %s", ErrPlanLimit, key)
	}
	return nil
}

// EnforceCompanyLimit counts the resource and compares it with the plan limit.
func (s *Service) EnforceCompanyLimit(ctx context.Context, companyID uuid.UUID, key string) error {
	entitlements, err := s.Entitlements(ctx, CompanyOwner(companyID))
	if err != nil {
		return err
	}
	max, unlimited := entitlements.Limit(key)
	if unlimited {
		return nil
	}
	var count int
	switch key {
	case "max_branches":
		err = s.DB.QueryRow(ctx, `SELECT count(*) FROM branches WHERE company_id = $1 AND deleted_at IS NULL`, companyID).Scan(&count)
	case "max_staff":
		err = s.DB.QueryRow(ctx, `SELECT GREATEST(count(*) - 1, 0) FROM company_members
			WHERE company_id = $1 AND deleted_at IS NULL AND status IN ('active', 'invited')`, companyID).Scan(&count)
	case "max_drivers":
		err = s.DB.QueryRow(ctx, `SELECT count(*) FROM driver_profiles WHERE company_id = $1 AND status = 'active'`, companyID).Scan(&count)
	case "max_routes":
		err = s.DB.QueryRow(ctx, `SELECT count(*) FROM company_booking_routes WHERE company_id = $1`, companyID).Scan(&count)
	default:
		return nil
	}
	if err != nil {
		return err
	}
	if count >= max {
		return fmt.Errorf("%w: %s", ErrPlanLimit, key)
	}
	return nil
}

func (s *Service) ownerContact(ctx context.Context, owner Owner) (name, email string, err error) {
	if owner.CompanyID != nil {
		err = s.DB.QueryRow(ctx, `SELECT name, business_email::text FROM companies WHERE id = $1 AND deleted_at IS NULL`, *owner.CompanyID).Scan(&name, &email)
	} else {
		err = s.DB.QueryRow(ctx, `SELECT full_name, email::text FROM users WHERE id = $1 AND deleted_at IS NULL`, *owner.UserID).Scan(&name, &email)
	}
	return name, email, err
}

func (s *Service) Checkout(ctx context.Context, owner Owner, planCode, discountCode string, createdBy uuid.UUID) (*CheckoutResult, error) {
	plan, err := s.planByCode(ctx, planCode)
	if err != nil {
		return nil, err
	}
	if !plan.IsActive || plan.Audience != owner.Audience() {
		return nil, ErrPlanUnavailable
	}
	sub, err := s.Subscription(ctx, owner)
	if err != nil {
		return nil, err
	}
	if sub.ProviderSubscriptionID != nil && sub.Status != StatusCanceled && sub.Status != StatusExpired {
		return nil, ErrAlreadySubscribed
	}

	if plan.IsFree {
		if _, err := s.DB.Exec(ctx, `
			UPDATE billing_subscriptions
			SET plan_id = $2, pending_plan_id = NULL, status = 'active', provider = 'none',
			    provider_subscription_id = NULL, amount = 0, currency = $3,
			    cancel_at_period_end = false, canceled_at = NULL, next_billed_at = NULL,
			    grace_until = NULL, updated_at = now()
			WHERE id = $1`, sub.ID, plan.ID, plan.Currency); err != nil {
			return nil, err
		}
		return &CheckoutResult{Free: true, Message: "You are now on the " + plan.Name + " plan."}, nil
	}
	if !s.BachsEnabled() {
		return nil, ErrProviderDisabled
	}
	if plan.BachsProductID == nil || *plan.BachsProductID == "" {
		return nil, fmt.Errorf("%w: plan is not linked to a Bachs product", ErrPlanUnavailable)
	}

	amount := plan.PriceAmount
	discount, err := s.resolveDiscount(ctx, discountCode, owner.Audience(), plan)
	if err != nil {
		return nil, err
	}
	if discount != nil {
		amount = discountedAmount(plan.PriceAmount, discount)
	}

	name, email, err := s.ownerContact(ctx, owner)
	if err != nil {
		return nil, err
	}

	checkoutID := uuid.New()
	successURL := s.AppURL + "/dashboard/billing"
	cancelURL := s.AppURL + "/dashboard/billing?checkout=cancelled"
	metadata := map[string]string{
		"owner_type":        owner.Audience(),
		"owner_id":          owner.ID().String(),
		"plan_code":         plan.Code,
		"local_checkout_id": checkoutID.String(),
	}
	if discount != nil {
		metadata["discount_code"] = discount.Code
	}
	if _, err := s.DB.Exec(ctx, `
		INSERT INTO billing_checkout_sessions
			(id, company_id, user_id, plan_id, status, amount, currency, created_by, metadata)
		VALUES ($1, $2, $3, $4, 'pending', $5::numeric, $6, NULLIF($7, '00000000-0000-0000-0000-000000000000'::uuid), $8)`,
		checkoutID, owner.CompanyID, owner.UserID, plan.ID, amount, plan.Currency,
		createdBy, metadata); err != nil {
		return nil, err
	}

	response, err := s.Client.CreateCheckout(ctx, *plan.BachsProductID, email, name, successURL, cancelURL,
		"bol-"+checkoutID.String(), metadata, amountIfDiscounted(plan.PriceAmount, amount), uuid.NewString())
	if err != nil {
		_, _ = s.DB.Exec(ctx, `UPDATE billing_checkout_sessions SET status = 'failed' WHERE id = $1`, checkoutID)
		return nil, err
	}
	if _, err := s.DB.Exec(ctx, `
		UPDATE billing_checkout_sessions
		SET provider_checkout_id = $2, checkout_url = $3
		WHERE id = $1`, checkoutID, response.CheckoutID, response.CheckoutURL); err != nil {
		return nil, err
	}
	if discount != nil {
		_, _ = s.DB.Exec(ctx, `UPDATE billing_discounts SET redemption_count = redemption_count + 1 WHERE id = $1`, discount.ID)
	}
	return &CheckoutResult{CheckoutURL: response.CheckoutURL, CheckoutID: response.CheckoutID}, nil
}

func amountIfDiscounted(original, charged string) string {
	if original == charged {
		return ""
	}
	return charged
}

func (s *Service) resolveDiscount(ctx context.Context, code, audience string, plan *Plan) (*Discount, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, nil
	}
	var discount Discount
	var percent, amount *string
	err := s.DB.QueryRow(ctx, `
		SELECT id, code, description, percent_off::text, amount_off::text, currency,
		       audience, max_redemptions, redemption_count, expires_at, is_active
		FROM billing_discounts WHERE lower(code) = lower($1)`, code).Scan(
		&discount.ID, &discount.Code, &discount.Description, &percent, &amount,
		&discount.Currency, &discount.Audience, &discount.MaxRedemptions,
		&discount.RedemptionCount, &discount.ExpiresAt, &discount.IsActive,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("%w: unknown discount code", ErrPlanUnavailable)
	}
	if err != nil {
		return nil, err
	}
	if !discount.IsActive || (discount.ExpiresAt != nil && discount.ExpiresAt.Before(time.Now())) {
		return nil, fmt.Errorf("%w: discount has expired", ErrPlanUnavailable)
	}
	if discount.Audience != nil && *discount.Audience != audience {
		return nil, fmt.Errorf("%w: discount is not valid for this plan", ErrPlanUnavailable)
	}
	if discount.MaxRedemptions != nil && discount.RedemptionCount >= *discount.MaxRedemptions {
		return nil, fmt.Errorf("%w: discount has been fully redeemed", ErrPlanUnavailable)
	}
	if discount.Currency != plan.Currency {
		return nil, fmt.Errorf("%w: discount currency does not match the plan", ErrPlanUnavailable)
	}
	discount.PercentOff = percent
	discount.AmountOff = amount
	return &discount, nil
}

func discountedAmount(price string, discount *Discount) string {
	value, err := strconv.ParseFloat(price, 64)
	if err != nil {
		return price
	}
	if discount.PercentOff != nil {
		if percent, err := strconv.ParseFloat(*discount.PercentOff, 64); err == nil {
			value -= value * percent / 100
		}
	}
	if discount.AmountOff != nil {
		if off, err := strconv.ParseFloat(*discount.AmountOff, 64); err == nil {
			value -= off
		}
	}
	if value < 0 {
		value = 0
	}
	return strconv.FormatFloat(value, 'f', 2, 64)
}

func (s *Service) ChangePlan(ctx context.Context, owner Owner, planCode, proration string) (*CheckoutResult, error) {
	plan, err := s.planByCode(ctx, planCode)
	if err != nil {
		return nil, err
	}
	if !plan.IsActive || plan.Audience != owner.Audience() {
		return nil, ErrPlanUnavailable
	}
	sub, err := s.Subscription(ctx, owner)
	if err != nil {
		return nil, err
	}
	if sub.PlanID == plan.ID {
		return &CheckoutResult{Message: "You are already on this plan."}, nil
	}
	if sub.ProviderSubscriptionID == nil {
		return s.Checkout(ctx, owner, planCode, "", uuid.Nil)
	}
	if !s.BachsEnabled() {
		return nil, ErrProviderDisabled
	}

	if plan.IsFree {
		if err := s.Client.CancelSubscription(ctx, *sub.ProviderSubscriptionID, true, "Downgrade to "+plan.Name); err != nil {
			return nil, err
		}
		if _, err := s.DB.Exec(ctx, `
			UPDATE billing_subscriptions
			SET cancel_at_period_end = true, pending_plan_id = $2, updated_at = now()
			WHERE id = $1`, sub.ID, plan.ID); err != nil {
			return nil, err
		}
		return &CheckoutResult{Scheduled: true, Message: "Your plan moves to " + plan.Name + " at the end of the current period."}, nil
	}
	if plan.BachsProductID == nil || *plan.BachsProductID == "" {
		return nil, fmt.Errorf("%w: plan is not linked to a Bachs product", ErrPlanUnavailable)
	}
	if proration == "" {
		proration = "invoice_now"
	}
	if err := s.Client.UpdateSubscriptionPlan(ctx, *sub.ProviderSubscriptionID, *plan.BachsProductID, proration); err != nil {
		return nil, err
	}
	if _, err := s.DB.Exec(ctx, `
		UPDATE billing_subscriptions
		SET plan_id = $2, pending_plan_id = NULL, amount = $3::numeric,
		    cancel_at_period_end = false, updated_at = now()
		WHERE id = $1`, sub.ID, plan.ID, plan.PriceAmount); err != nil {
		return nil, err
	}
	return &CheckoutResult{Message: "Your plan is now " + plan.Name + "."}, nil
}

func (s *Service) Cancel(ctx context.Context, owner Owner, atPeriodEnd bool, reason string) error {
	sub, err := s.Subscription(ctx, owner)
	if err != nil {
		return err
	}
	if sub.ProviderSubscriptionID == nil {
		return ErrNotSubscribed
	}
	if !s.BachsEnabled() {
		return ErrProviderDisabled
	}
	if err := s.Client.CancelSubscription(ctx, *sub.ProviderSubscriptionID, atPeriodEnd, reason); err != nil {
		return err
	}
	if atPeriodEnd {
		_, err = s.DB.Exec(ctx, `UPDATE billing_subscriptions
			SET cancel_at_period_end = true, updated_at = now() WHERE id = $1`, sub.ID)
	} else {
		_, err = s.DB.Exec(ctx, `UPDATE billing_subscriptions
			SET cancel_at_period_end = false, status = 'canceled', canceled_at = now(),
			    next_billed_at = NULL, updated_at = now() WHERE id = $1`, sub.ID)
	}
	return err
}

func (s *Service) Resume(ctx context.Context, owner Owner) error {
	sub, err := s.Subscription(ctx, owner)
	if err != nil {
		return err
	}
	if sub.ProviderSubscriptionID == nil || !sub.CancelAtPeriodEnd {
		return ErrNotSubscribed
	}
	if !s.BachsEnabled() {
		return ErrProviderDisabled
	}
	if err := s.Client.ResumeSubscription(ctx, *sub.ProviderSubscriptionID); err != nil {
		return err
	}
	_, err = s.DB.Exec(ctx, `UPDATE billing_subscriptions
		SET cancel_at_period_end = false, updated_at = now() WHERE id = $1`, sub.ID)
	return err
}

func (s *Service) PortalURL(ctx context.Context, owner Owner) (string, error) {
	sub, err := s.Subscription(ctx, owner)
	if err != nil {
		return "", err
	}
	if sub.ProviderCustomerID == nil || *sub.ProviderCustomerID == "" {
		return "", ErrNotSubscribed
	}
	if !s.BachsEnabled() {
		return "", ErrProviderDisabled
	}
	return s.Client.CreatePortalSession(ctx, *sub.ProviderCustomerID)
}

func (s *Service) Summary(ctx context.Context, owner Owner) (*Summary, error) {
	sub, err := s.Subscription(ctx, owner)
	if err != nil {
		return nil, err
	}
	effective, err := s.EffectivePlan(ctx, owner, sub)
	if err != nil {
		return nil, err
	}
	plans, err := s.ListPlans(ctx, owner.Audience(), true)
	if err != nil {
		return nil, err
	}
	summary := &Summary{
		Plan: sub.Plan, Subscription: sub, PendingPlan: sub.PendingPlan,
		Entitlements: effective.Entitlements, Plans: plans,
		BachsEnabled: s.BachsEnabled(), GraceDays: s.GraceDays,
	}
	var rows pgx.Rows
	if owner.CompanyID != nil {
		rows, err = s.DB.Query(ctx, `SELECT id, provider_invoice_id, amount::text, amount_paid::text,
			currency, status, period_start, period_end, next_payment_attempt, attempt_count,
			paid_at, created_at FROM billing_invoices WHERE company_id = $1
			ORDER BY created_at DESC LIMIT 24`, *owner.CompanyID)
	} else {
		rows, err = s.DB.Query(ctx, `SELECT id, provider_invoice_id, amount::text, amount_paid::text,
			currency, status, period_start, period_end, next_payment_attempt, attempt_count,
			paid_at, created_at FROM billing_invoices WHERE user_id = $1
			ORDER BY created_at DESC LIMIT 24`, *owner.UserID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	summary.Invoices = []Invoice{}
	for rows.Next() {
		var invoice Invoice
		if err := rows.Scan(&invoice.ID, &invoice.ProviderInvoiceID, &invoice.Amount,
			&invoice.AmountPaid, &invoice.Currency, &invoice.Status, &invoice.PeriodStart,
			&invoice.PeriodEnd, &invoice.NextPaymentAttempt, &invoice.AttemptCount,
			&invoice.PaidAt, &invoice.CreatedAt); err != nil {
			return nil, err
		}
		summary.Invoices = append(summary.Invoices, invoice)
	}
	return summary, rows.Err()
}
