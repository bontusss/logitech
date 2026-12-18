package httpapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bol-platform/backend/internal/notifications"
	"github.com/bol-platform/backend/internal/payments"
	"github.com/bol-platform/backend/internal/service"
)

var bankAccountPattern = regexp.MustCompile(`^[0-9]{10}$`)
var bankCodePattern = regexp.MustCompile(`^[0-9]{3,6}$`)

func maskAccountNumber(number string) string {
	if len(number) <= 4 {
		return strings.Repeat("*", len(number))
	}
	return strings.Repeat("*", len(number)-4) + number[len(number)-4:]
}

func (a *API) getPayoutAccount(c *gin.Context) {
	tenant, _ := currentTenant(c)
	var (
		bankCode, bankName, accountNumber, accountName string
		verifiedAt                                     time.Time
	)
	err := a.svc.DB.QueryRow(c.Request.Context(), `
		SELECT bank_code, bank_name, account_number, account_name, verified_at
		FROM provider_payout_accounts WHERE company_id = $1`, tenant.CompanyID).Scan(
		&bankCode, &bankName, &accountNumber, &accountName, &verifiedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusOK, gin.H{"payout_account": nil})
			return
		}
		a.handleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"payout_account": gin.H{
		"bank_code": bankCode, "bank_name": bankName,
		"account_number_masked": maskAccountNumber(accountNumber),
		"account_name":          accountName, "verified": true, "verified_at": verifiedAt,
	}})
}

func (a *API) listPayoutBanks(c *gin.Context) {
	if !a.svc.Payments.Configured() {
		fail(c, http.StatusServiceUnavailable, "payments_unavailable", "Bank lookup is not configured yet.")
		return
	}
	banks, err := a.svc.Payments.ListBanks(c.Request.Context())
	if err != nil {
		a.log.Warn("could not load Paystack banks", "error", err)
		fail(c, http.StatusBadGateway, "banks_unavailable", "Could not load the bank list. Try again.")
		return
	}
	c.JSON(http.StatusOK, gin.H{"banks": banks})
}

func (a *API) lookupPayoutAccount(c *gin.Context) {
	if !a.svc.Payments.Configured() {
		fail(c, http.StatusServiceUnavailable, "payments_unavailable", "Bank account verification is not configured yet.")
		return
	}
	var req struct {
		BankCode      string `json:"bank_code" binding:"required"`
		AccountNumber string `json:"account_number" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil ||
		!bankCodePattern.MatchString(strings.TrimSpace(req.BankCode)) ||
		!bankAccountPattern.MatchString(strings.TrimSpace(req.AccountNumber)) {
		fail(c, http.StatusBadRequest, "invalid_bank_account", "Enter a valid bank and 10-digit account number.")
		return
	}
	result, err := a.svc.Payments.LookupAccount(c.Request.Context(), strings.TrimSpace(req.BankCode), strings.TrimSpace(req.AccountNumber))
	if err != nil {
		a.log.Warn("Paystack bank account lookup failed", "error", err)
		fail(c, http.StatusUnprocessableEntity, "account_lookup_failed", "Could not verify that bank account. Check the bank and account number.")
		return
	}
	c.JSON(http.StatusOK, gin.H{"account": gin.H{
		"bank_code":             strings.TrimSpace(req.BankCode),
		"account_number_masked": maskAccountNumber(strings.TrimSpace(req.AccountNumber)),
		"account_name":          result.AccountName,
		"verified":              true,
	}})
}

func (a *API) savePayoutAccount(c *gin.Context) {
	tenant, _ := currentTenant(c)
	user, _ := currentUser(c)
	if !a.svc.Payments.Configured() {
		fail(c, http.StatusServiceUnavailable, "payments_unavailable", "Bank account verification is not configured yet.")
		return
	}
	var req struct {
		BankCode      string `json:"bank_code" binding:"required"`
		AccountNumber string `json:"account_number" binding:"required"`
		AccountName   string `json:"account_name" binding:"required,min=2,max=200"`
	}
	if err := c.ShouldBindJSON(&req); err != nil ||
		!bankCodePattern.MatchString(strings.TrimSpace(req.BankCode)) ||
		!bankAccountPattern.MatchString(strings.TrimSpace(req.AccountNumber)) {
		fail(c, http.StatusBadRequest, "invalid_bank_account", "Enter a valid bank and 10-digit account number.")
		return
	}
	bankCode := strings.TrimSpace(req.BankCode)
	accountNumber := strings.TrimSpace(req.AccountNumber)
	banks, err := a.svc.Payments.ListBanks(c.Request.Context())
	if err != nil {
		fail(c, http.StatusBadGateway, "banks_unavailable", "Could not verify the selected bank. Try again.")
		return
	}
	bankName := ""
	for _, bank := range banks {
		if bank.Code == bankCode {
			bankName = bank.Name
			break
		}
	}
	if bankName == "" {
		fail(c, http.StatusBadRequest, "invalid_bank", "Choose a supported bank.")
		return
	}
	lookup, err := a.svc.Payments.LookupAccount(c.Request.Context(), bankCode, accountNumber)
	if err != nil {
		fail(c, http.StatusUnprocessableEntity, "account_lookup_failed", "Could not verify that bank account. Check the details and try again.")
		return
	}
	if !strings.EqualFold(strings.TrimSpace(lookup.AccountName), strings.TrimSpace(req.AccountName)) {
		c.JSON(http.StatusConflict, gin.H{"error": gin.H{
			"code":                  "account_name_mismatch",
			"message":               "The account name does not match the bank record. Confirm the resolved name below.",
			"resolved_account_name": lookup.AccountName,
		}})
		return
	}

	ctx := c.Request.Context()
	var previousMasked string
	_ = a.svc.DB.QueryRow(ctx, `SELECT right(account_number, 4) FROM provider_payout_accounts WHERE company_id = $1`, tenant.CompanyID).Scan(&previousMasked)
	_, err = a.svc.DB.Exec(ctx, `
		INSERT INTO provider_payout_accounts
			(company_id, bank_code, bank_name, account_number, account_name, verified_at, updated_by)
		VALUES ($1, $2, $3, $4, $5, now(), $6)
		ON CONFLICT (company_id) DO UPDATE SET
			bank_code = EXCLUDED.bank_code,
			bank_name = EXCLUDED.bank_name,
			account_number = EXCLUDED.account_number,
			account_name = EXCLUDED.account_name,
			verified_at = now(),
			verification_source = 'paystack',
			paystack_recipient_code = NULL,
			updated_by = EXCLUDED.updated_by,
			updated_at = now()`,
		tenant.CompanyID, bankCode, bankName, accountNumber, lookup.AccountName, user.ID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	a.svc.Audit(ctx, service.AuditEntry{
		ActorID: &user.ID, CompanyID: &tenant.CompanyID,
		Action: "company.payout_account_updated", EntityType: "provider_payout_account",
		EntityID: &tenant.CompanyID,
		Metadata: map[string]any{
			"bank_code": bankCode, "bank_name": bankName,
			"account_last4":  accountNumber[len(accountNumber)-4:],
			"previous_last4": previousMasked,
		},
		IP: c.ClientIP(), UserAgent: c.Request.UserAgent(),
	})
	c.JSON(http.StatusOK, gin.H{"payout_account": gin.H{
		"bank_code": bankCode, "bank_name": bankName,
		"account_number_masked": maskAccountNumber(accountNumber),
		"account_name":          lookup.AccountName, "verified": true,
	}})
}

type settlementBalance struct {
	Pending         int64 `json:"pending_minor"`
	Available       int64 `json:"available_minor"`
	Processing      int64 `json:"processing_minor"`
	Paid            int64 `json:"paid_minor"`
	Disputed        int64 `json:"disputed_minor"`
	Reversed        int64 `json:"reversed_minor"`
	PendingCount    int64 `json:"pending_count"`
	AvailableCount  int64 `json:"available_count"`
	ProcessingCount int64 `json:"processing_count"`
}

func loadSettlementBalance(ctx context.Context, db interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}, companyID uuid.UUID) (settlementBalance, error) {
	var balance settlementBalance
	rows, err := db.Query(ctx, `
		SELECT status, COALESCE(SUM(net_minor), 0)::bigint, COUNT(*)
		FROM provider_ledger_entries WHERE company_id = $1 GROUP BY status`, companyID)
	if err != nil {
		return balance, err
	}
	defer rows.Close()
	for rows.Next() {
		var status string
		var amount, count int64
		if err := rows.Scan(&status, &amount, &count); err != nil {
			return balance, err
		}
		switch status {
		case "pending":
			balance.Pending, balance.PendingCount = amount, count
		case "available":
			balance.Available, balance.AvailableCount = amount, count
		case "payout_processing":
			balance.Processing, balance.ProcessingCount = amount, count
		case "paid":
			balance.Paid = amount
		case "disputed":
			balance.Disputed = amount
		case "reversed":
			balance.Reversed = amount
		}
	}
	return balance, rows.Err()
}

func (a *API) providerSettlements(c *gin.Context) {
	tenant, _ := currentTenant(c)
	ctx := c.Request.Context()
	balance, err := loadSettlementBalance(ctx, a.svc.DB, tenant.CompanyID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	var payoutAccount any
	var bankCode, bankName, accountNumber, accountName string
	var verifiedAt time.Time
	if err := a.svc.DB.QueryRow(ctx, `
		SELECT bank_code, bank_name, account_number, account_name, verified_at
		FROM provider_payout_accounts WHERE company_id = $1`, tenant.CompanyID).Scan(
		&bankCode, &bankName, &accountNumber, &accountName, &verifiedAt); err == nil {
		payoutAccount = gin.H{
			"bank_code": bankCode, "bank_name": bankName,
			"account_number_masked": maskAccountNumber(accountNumber),
			"account_name":          accountName, "verified": true, "verified_at": verifiedAt,
		}
	}
	ledgerRows, err := a.svc.DB.Query(ctx, `
		SELECT id, booking_reference, payment_reference, gross_minor, commission_minor,
		       net_minor, status, available_at, created_at
		FROM provider_ledger_entries
		WHERE company_id = $1 ORDER BY created_at DESC LIMIT 50`, tenant.CompanyID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	ledger := make([]gin.H, 0)
	for ledgerRows.Next() {
		var (
			id                             uuid.UUID
			bookingRef, paymentRef, status string
			gross, commission, net         int64
			availableAt                    *time.Time
			createdAt                      time.Time
		)
		if err := ledgerRows.Scan(&id, &bookingRef, &paymentRef, &gross, &commission, &net, &status, &availableAt, &createdAt); err == nil {
			ledger = append(ledger, gin.H{
				"id": id, "booking_reference": bookingRef, "payment_reference": paymentRef,
				"gross_minor": gross, "commission_minor": commission, "net_minor": net,
				"status": status, "available_at": availableAt, "created_at": createdAt,
			})
		}
	}
	ledgerRows.Close()

	payoutRows, err := a.svc.DB.Query(ctx, `
		SELECT p.id, p.amount_minor, p.status, p.reference, p.bank_name, p.account_name,
		       p.account_number, p.failure_reason, p.requested_at, p.completed_at, b.business_date
		FROM provider_payouts p JOIN payout_batches b ON b.id = p.batch_id
		WHERE p.company_id = $1 ORDER BY p.created_at DESC LIMIT 50`, tenant.CompanyID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	payouts := make([]gin.H, 0)
	for payoutRows.Next() {
		var (
			id                                uuid.UUID
			amount                            int64
			status, reference, bank, acctName string
			accountNumber                     string
			failure                           *string
			requestedAt, completedAt          *time.Time
			businessDate                      time.Time
		)
		if err := payoutRows.Scan(&id, &amount, &status, &reference, &bank, &acctName,
			&accountNumber, &failure, &requestedAt, &completedAt, &businessDate); err == nil {
			payouts = append(payouts, gin.H{
				"id": id, "amount_minor": amount, "status": status, "reference": reference,
				"bank_name": bank, "account_name": acctName,
				"account_number_masked": maskAccountNumber(accountNumber),
				"failure_reason":        failure, "requested_at": requestedAt,
				"completed_at": completedAt, "business_date": businessDate,
			})
		}
	}
	payoutRows.Close()

	financial, chart, err := a.loadProviderEarnings(ctx, tenant.CompanyID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}

	commissionBPS := a.effectiveCommissionBPS(ctx, tenant.CompanyID, time.Now())
	c.JSON(http.StatusOK, gin.H{
		"balance": balance, "payout_account": payoutAccount,
		"ledger": ledger, "payouts": payouts,
		"financial": financial, "chart": chart,
		"commission_bps": commissionBPS,
	})
}

// loadProviderEarnings reports net provider earnings only. Gross shipment
// revenue and BOL commission are deliberately kept out of these figures.
func (a *API) loadProviderEarnings(ctx context.Context, companyID uuid.UUID) (gin.H, gin.H, error) {
	loc, err := time.LoadLocation(a.cfg.BusinessTimezone)
	if err != nil {
		loc = time.UTC
	}
	tz := a.cfg.BusinessTimezone
	var total, available, pending, paid, today int64
	err = a.svc.DB.QueryRow(ctx, `
		SELECT
		  COALESCE(SUM(net_minor) FILTER (WHERE status IN ('available', 'payout_processing', 'paid')), 0)::bigint,
		  COALESCE(SUM(net_minor) FILTER (WHERE status = 'available'), 0)::bigint,
		  COALESCE(SUM(net_minor) FILTER (WHERE status = 'pending'), 0)::bigint,
		  COALESCE(SUM(net_minor) FILTER (WHERE status = 'paid'), 0)::bigint,
		  COALESCE(SUM(net_minor) FILTER (WHERE status IN ('available', 'payout_processing', 'paid')
		    AND available_at IS NOT NULL
		    AND (available_at AT TIME ZONE $2)::date = (now() AT TIME ZONE $2)::date), 0)::bigint
		FROM provider_ledger_entries WHERE company_id = $1`, companyID, tz).Scan(
		&total, &available, &pending, &paid, &today)
	if err != nil {
		return nil, nil, err
	}

	rows, err := a.svc.DB.Query(ctx, `
		SELECT (available_at AT TIME ZONE $2)::date AS day, COALESCE(SUM(net_minor), 0)::bigint
		FROM provider_ledger_entries
		WHERE company_id = $1 AND status IN ('available', 'payout_processing', 'paid')
		  AND available_at >= now() - interval '370 days'
		GROUP BY day`, companyID, tz)
	if err != nil {
		return nil, nil, err
	}
	byDay := map[string]int64{}
	for rows.Next() {
		var day time.Time
		var amount int64
		if rows.Scan(&day, &amount) == nil {
			byDay[day.In(loc).Format("2006-01-02")] = amount
		}
	}
	rows.Close()

	now := time.Now().In(loc)
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	daily := make([]gin.H, 0, 14)
	for i := 13; i >= 0; i-- {
		day := todayStart.AddDate(0, 0, -i)
		daily = append(daily, gin.H{
			"date": day.Format("2006-01-02"), "label": day.Format("Mon"),
			"net_minor": byDay[day.Format("2006-01-02")],
		})
	}

	weekly := make([]gin.H, 0, 12)
	for i := 11; i >= 0; i-- {
		weekStart := todayStart.AddDate(0, 0, -((int(todayStart.Weekday())+6)%7)-i*7)
		var sum int64
		for d := 0; d < 7; d++ {
			sum += byDay[weekStart.AddDate(0, 0, d).Format("2006-01-02")]
		}
		weekly = append(weekly, gin.H{
			"start": weekStart.Format("2006-01-02"), "label": weekStart.Format("2 Jan"),
			"net_minor": sum,
		})
	}

	monthly := make([]gin.H, 0, 12)
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
	for i := 11; i >= 0; i-- {
		start := monthStart.AddDate(0, -i, 0)
		end := start.AddDate(0, 1, 0)
		var sum int64
		for d := start; d.Before(end); d = d.AddDate(0, 0, 1) {
			sum += byDay[d.Format("2006-01-02")]
		}
		monthly = append(monthly, gin.H{
			"month": start.Format("2006-01"), "label": start.Format("Jan"),
			"net_minor": sum,
		})
	}

	return gin.H{
			"total_earnings_minor": total,
			"available_minor":      available,
			"pending_minor":        pending,
			"total_paid_minor":     paid,
			"today_earnings_minor": today,
			"next_payout_minor":    available,
		}, gin.H{
			"daily": daily, "weekly": weekly, "monthly": monthly,
		}, nil
}

func (a *API) providerSettlementReport(c *gin.Context) {
	tenant, _ := currentTenant(c)
	ctx := c.Request.Context()
	rows, err := a.svc.DB.Query(ctx, `
		SELECT le.booking_reference, le.payment_reference, le.gross_minor, le.commission_minor,
		       le.net_minor, le.status, le.created_at, le.available_at,
		       COALESCE(p.bank_name, ''), COALESCE(p.account_name, ''),
		       COALESCE(p.reference, ''), COALESCE(p.status, ''), COALESCE(p.completed_at, NULL)
		FROM provider_ledger_entries le
		LEFT JOIN provider_payouts p ON p.id = le.payout_id
		WHERE le.company_id = $1
		ORDER BY le.created_at DESC`, tenant.CompanyID)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	defer rows.Close()
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", `attachment; filename="bol-settlements.csv"`)
	_, _ = c.Writer.WriteString("booking_reference,payment_reference,gross,commission,net,ledger_status,created_at,available_at,bank,account_name,payout_reference,payout_status,paid_at\n")
	for rows.Next() {
		var (
			bookingRef, paymentRef, status             string
			gross, commission, net                     int64
			createdAt                                  time.Time
			availableAt                                *time.Time
			bank, accountName, payoutRef, payoutStatus string
			paidAt                                     *time.Time
		)
		if rows.Scan(&bookingRef, &paymentRef, &gross, &commission, &net, &status,
			&createdAt, &availableAt, &bank, &accountName, &payoutRef, &payoutStatus, &paidAt) != nil {
			continue
		}
		_, _ = fmt.Fprintf(c.Writer, "%s,%s,%.2f,%.2f,%.2f,%s,%s,%s,%s,%s,%s,%s,%s\n",
			bookingRef, paymentRef, float64(gross)/100, float64(commission)/100,
			float64(net)/100, status, createdAt.Format(time.RFC3339), timeOrEmpty(availableAt),
			bank, accountName, payoutRef, payoutStatus, timeOrEmpty(paidAt))
	}
}

func timeOrEmpty(value *time.Time) string {
	if value == nil {
		return ""
	}
	return value.Format(time.RFC3339)
}

func (a *API) adminSettlements(c *gin.Context) {
	ctx := c.Request.Context()
	summaryRows, err := a.svc.DB.Query(ctx, `
		SELECT c.id, c.name, COALESCE(pa.bank_name, ''), COALESCE(pa.account_name, ''),
		       COALESCE(pa.account_number, ''), COALESCE(pa.verified_at IS NOT NULL, false),
		       COALESCE(SUM(le.net_minor) FILTER (WHERE le.status = 'pending'), 0)::bigint,
		       COALESCE(SUM(le.net_minor) FILTER (WHERE le.status = 'available'), 0)::bigint,
		       COALESCE(SUM(le.net_minor) FILTER (WHERE le.status = 'payout_processing'), 0)::bigint,
		       COALESCE(SUM(le.net_minor) FILTER (WHERE le.status = 'paid'), 0)::bigint
		FROM companies c
		LEFT JOIN provider_ledger_entries le ON le.company_id = c.id
		LEFT JOIN provider_payout_accounts pa ON pa.company_id = c.id
		WHERE c.deleted_at IS NULL
		GROUP BY c.id, c.name, pa.bank_name, pa.account_name, pa.account_number, pa.verified_at
		ORDER BY c.name`)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	providers := make([]gin.H, 0)
	for summaryRows.Next() {
		var (
			id                                     uuid.UUID
			name, bank, accountName, accountNumber string
			verified                               bool
			pending, available, processing, paid   int64
		)
		if summaryRows.Scan(&id, &name, &bank, &accountName, &accountNumber, &verified,
			&pending, &available, &processing, &paid) == nil {
			providers = append(providers, gin.H{
				"company_id": id, "company_name": name, "bank_name": bank,
				"account_name": accountName, "account_number_masked": maskAccountNumber(accountNumber),
				"bank_verified": verified, "pending_minor": pending, "available_minor": available,
				"processing_minor": processing, "paid_minor": paid,
			})
		}
	}
	summaryRows.Close()

	batchRows, err := a.svc.DB.Query(ctx, `
		SELECT id, business_date, status, provider_count, total_minor, currency,
		       started_at, completed_at, failure_reason, created_at
		FROM payout_batches ORDER BY created_at DESC LIMIT 50`)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	batches := make([]gin.H, 0)
	for batchRows.Next() {
		var (
			id                     uuid.UUID
			businessDate           time.Time
			status, currency       string
			providerCount          int
			total                  int64
			startedAt, completedAt *time.Time
			failure                *string
			createdAt              time.Time
		)
		if batchRows.Scan(&id, &businessDate, &status, &providerCount, &total, &currency,
			&startedAt, &completedAt, &failure, &createdAt) == nil {
			batches = append(batches, gin.H{
				"id": id, "business_date": businessDate, "status": status,
				"provider_count": providerCount, "total_minor": total, "currency": currency,
				"started_at": startedAt, "completed_at": completedAt,
				"failure_reason": failure, "created_at": createdAt,
			})
		}
	}
	batchRows.Close()

	payoutRows, err := a.svc.DB.Query(ctx, `
		SELECT p.id, p.batch_id, c.name, p.amount_minor, p.status, p.reference,
		       p.bank_name, p.account_name, p.account_number, p.failure_reason,
		       p.requested_at, p.completed_at, p.created_at
		FROM provider_payouts p JOIN companies c ON c.id = p.company_id
		ORDER BY p.created_at DESC LIMIT 100`)
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	payouts := make([]gin.H, 0)
	for payoutRows.Next() {
		var (
			id, batchID                         uuid.UUID
			companyName, status, reference      string
			bank, accountName, accountNumber    string
			failure                             *string
			amount                              int64
			requestedAt, completedAt, createdAt *time.Time
		)
		if payoutRows.Scan(&id, &batchID, &companyName, &amount, &status, &reference,
			&bank, &accountName, &accountNumber, &failure, &requestedAt, &completedAt, &createdAt) == nil {
			payouts = append(payouts, gin.H{
				"id": id, "batch_id": batchID, "company_name": companyName,
				"amount_minor": amount, "status": status, "reference": reference,
				"bank_name": bank, "account_name": accountName,
				"account_number_masked": maskAccountNumber(accountNumber),
				"failure_reason":        failure, "requested_at": requestedAt,
				"completed_at": completedAt, "created_at": createdAt,
			})
		}
	}
	payoutRows.Close()

	c.JSON(http.StatusOK, gin.H{"providers": providers, "batches": batches, "payouts": payouts})
}

func (a *API) runPayoutsNow(c *gin.Context) {
	user, _ := currentUser(c)
	if user.PlatformRole != nil && *user.PlatformRole == "support" {
		fail(c, http.StatusForbidden, "permission_denied", "Support accounts cannot run payouts.")
		return
	}
	if !a.svc.Payments.Configured() {
		fail(c, http.StatusServiceUnavailable, "payments_unavailable", "Paystack transfers are not configured yet.")
		return
	}
	loc, err := time.LoadLocation(a.cfg.BusinessTimezone)
	if err != nil {
		loc = time.UTC
	}
	businessDate := time.Now().In(loc)
	batchID, err := a.createPayoutBatch(c.Request.Context(), businessDate, actorID(c))
	if err != nil {
		a.log.Error("could not create payout batch", "error", err)
		fail(c, http.StatusInternalServerError, "payout_failed", "Could not create the payout batch.")
		return
	}
	if err := a.executePayoutBatch(c.Request.Context(), batchID); err != nil {
		a.log.Warn("payout batch completed with errors", "batch_id", batchID, "error", err)
	}
	c.JSON(http.StatusOK, gin.H{"batch_id": batchID, "started": true})
}

func (a *API) retryProviderPayout(c *gin.Context) {
	user, _ := currentUser(c)
	if user.PlatformRole != nil && *user.PlatformRole == "support" {
		fail(c, http.StatusForbidden, "permission_denied", "Support accounts cannot retry payouts.")
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_payout", "That payout id is invalid.")
		return
	}
	if !a.svc.Payments.Configured() {
		fail(c, http.StatusServiceUnavailable, "payments_unavailable", "Paystack transfers are not configured yet.")
		return
	}
	ctx := c.Request.Context()
	var status string
	if err := a.svc.DB.QueryRow(ctx, `SELECT status FROM provider_payouts WHERE id = $1`, id).Scan(&status); err != nil {
		fail(c, http.StatusNotFound, "payout_not_found", "That payout was not found.")
		return
	}
	if status == "successful" || status == "processing" {
		fail(c, http.StatusConflict, "payout_not_retryable", "This payout is not in a safely retryable state.")
		return
	}
	if err := a.rearmFailedPayout(ctx, id); err != nil {
		a.handleServiceError(c, err)
		return
	}
	if err := a.executeProviderPayout(ctx, id); err != nil {
		a.log.Warn("payout retry failed", "payout_id", id, "error", err)
	}
	a.svc.Audit(ctx, service.AuditEntry{
		ActorID: actorID(c), Action: "admin.payout_retried", EntityType: "provider_payout",
		EntityID: &id, IP: c.ClientIP(), UserAgent: c.Request.UserAgent(),
	})
	c.JSON(http.StatusOK, gin.H{"retried": true})
}

func (a *API) adminRefundBooking(c *gin.Context) {
	user, _ := currentUser(c)
	if user.PlatformRole != nil && *user.PlatformRole == "support" {
		fail(c, http.StatusForbidden, "permission_denied", "Support accounts cannot issue refunds.")
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_booking", "That booking reference is invalid.")
		return
	}
	var req struct {
		Reason string `json:"reason" binding:"required,min=5,max=500"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "reason_required", "Add a reason for the refund.")
		return
	}
	ctx := c.Request.Context()
	if err := a.requestBookingRefund(ctx, id, req.Reason, &user.ID); err != nil {
		if errors.Is(err, errAlreadyRefunding) {
			fail(c, http.StatusConflict, "refund_in_progress", "A refund for this booking is already in progress.")
			return
		}
		a.handleServiceError(c, err)
		return
	}
	a.svc.Audit(ctx, service.AuditEntry{
		ActorID: &user.ID, Action: "admin.booking_refunded", EntityType: "delivery",
		EntityID: &id, Metadata: map[string]any{"reason": req.Reason},
		IP: c.ClientIP(), UserAgent: c.Request.UserAgent(),
	})
	c.JSON(http.StatusOK, gin.H{"refund_started": true})
}

func (a *API) adminSetBookingDispute(c *gin.Context) {
	user, _ := currentUser(c)
	if user.PlatformRole != nil && *user.PlatformRole == "support" {
		fail(c, http.StatusForbidden, "permission_denied", "Support accounts cannot change disputes.")
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_booking", "That booking reference is invalid.")
		return
	}
	var req struct {
		Disputed bool   `json:"disputed"`
		Note     string `json:"note" binding:"max=500"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_dispute", "Choose whether to freeze or release this booking.")
		return
	}
	ctx := c.Request.Context()
	err = pgx.BeginFunc(ctx, a.svc.DB, func(tx pgx.Tx) error {
		var companyID uuid.UUID
		if err := tx.QueryRow(ctx,
			`SELECT company_id FROM deliveries WHERE id = $1 FOR UPDATE`, id).Scan(&companyID); err != nil {
			return err
		}
		if req.Disputed {
			if _, err := tx.Exec(ctx, `UPDATE deliveries SET disputed_at = now(), updated_at = now() WHERE id = $1`, id); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `
				UPDATE provider_ledger_entries SET status = 'disputed', updated_at = now()
				WHERE delivery_id = $1 AND status IN ('pending', 'available')`, id)
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE deliveries SET disputed_at = NULL, updated_at = now() WHERE id = $1`, id); err != nil {
			return err
		}
		var delivered bool
		_ = tx.QueryRow(ctx, `SELECT status = 'delivered' FROM deliveries WHERE id = $1`, id).Scan(&delivered)
		status := "pending"
		if delivered {
			status = "available"
		}
		_, err := tx.Exec(ctx, `
			UPDATE provider_ledger_entries SET status = $2, updated_at = now()
			WHERE delivery_id = $1 AND status = 'disputed'`, id, status)
		return err
	})
	if err != nil {
		a.handleServiceError(c, err)
		return
	}
	a.svc.Audit(ctx, service.AuditEntry{
		ActorID: &user.ID, Action: "admin.booking_dispute_updated", EntityType: "delivery",
		EntityID: &id, Metadata: map[string]any{"disputed": req.Disputed, "note": req.Note},
		IP: c.ClientIP(), UserAgent: c.Request.UserAgent(),
	})
	c.JSON(http.StatusOK, gin.H{"disputed": req.Disputed})
}

// createPayoutBatch reserves eligible earnings exactly once per business day.
func (a *API) createPayoutBatch(ctx context.Context, businessDate time.Time, actor *uuid.UUID) (uuid.UUID, error) {
	date := businessDate.Format("2006-01-02")
	var batchID uuid.UUID
	err := a.svc.DB.QueryRow(ctx, `
		INSERT INTO payout_batches (business_date, status, currency, started_at)
		VALUES ($1, 'pending', 'NGN', now())
		ON CONFLICT (business_date) DO NOTHING
		RETURNING id`, date).Scan(&batchID)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil, err
		}
		if err := a.svc.DB.QueryRow(ctx,
			`SELECT id FROM payout_batches WHERE business_date = $1`, date).Scan(&batchID); err != nil {
			return uuid.Nil, err
		}
		return batchID, nil
	}

	rows, err := a.svc.DB.Query(ctx, `
		SELECT le.company_id, SUM(le.net_minor)::bigint
		FROM provider_ledger_entries le
		JOIN provider_payout_accounts pa ON pa.company_id = le.company_id
		WHERE le.status = 'available'
		GROUP BY le.company_id
		HAVING SUM(le.net_minor) > 0`)
	if err != nil {
		return uuid.Nil, err
	}
	type eligible struct {
		companyID uuid.UUID
		amount    int64
	}
	companies := make([]eligible, 0)
	for rows.Next() {
		var item eligible
		if err := rows.Scan(&item.companyID, &item.amount); err == nil {
			companies = append(companies, item)
		}
	}
	rows.Close()

	var total int64
	var created int
	for _, item := range companies {
		var payoutID uuid.UUID
		err := pgx.BeginFunc(ctx, a.svc.DB, func(tx pgx.Tx) error {
			var bankCode, bankName, accountNumber, accountName string
			if err := tx.QueryRow(ctx, `
				SELECT bank_code, bank_name, account_number, account_name
				FROM provider_payout_accounts WHERE company_id = $1`, item.companyID).Scan(
				&bankCode, &bankName, &accountNumber, &accountName); err != nil {
				return err
			}
			reference := fmt.Sprintf("BOLPAYOUT-%s-%s", date, strings.ToUpper(item.companyID.String()[:8]))
			err := tx.QueryRow(ctx, `
				INSERT INTO provider_payouts
					(batch_id, company_id, amount_minor, currency, status, reference,
					 bank_code, bank_name, account_number, account_name, requested_at)
				VALUES ($1, $2, $3, 'NGN', 'pending', $4, $5, $6, $7, $8, now())
				ON CONFLICT (batch_id, company_id) DO NOTHING
				RETURNING id`,
				batchID, item.companyID, item.amount, reference, bankCode, bankName, accountNumber, accountName).Scan(&payoutID)
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return nil
				}
				return err
			}
			_, err = tx.Exec(ctx, `
				UPDATE provider_ledger_entries
				SET status = 'payout_processing', payout_id = $2, updated_at = now()
				WHERE company_id = $1 AND status = 'available'`, item.companyID, payoutID)
			return err
		})
		if err != nil {
			a.log.Error("could not reserve provider earnings", "company_id", item.companyID, "error", err)
			continue
		}
		if payoutID != uuid.Nil {
			total += item.amount
			created++
		}
	}
	_, err = a.svc.DB.Exec(ctx, `
		UPDATE payout_batches
		SET provider_count = $2, total_minor = $3, status = CASE WHEN $2 = 0 THEN 'completed' ELSE 'processing' END,
		    completed_at = CASE WHEN $2 = 0 THEN now() ELSE NULL END, updated_at = now()
		WHERE id = $1`, batchID, created, total)
	if err != nil {
		return uuid.Nil, err
	}
	if actor != nil {
		a.svc.Audit(ctx, service.AuditEntry{
			ActorID: actor, Action: "payouts.batch_created", EntityType: "payout_batch",
			EntityID: &batchID, Metadata: map[string]any{"providers": created, "total_minor": total},
		})
	}
	return batchID, nil
}

func (a *API) executePayoutBatch(ctx context.Context, batchID uuid.UUID) error {
	rows, err := a.svc.DB.Query(ctx,
		`SELECT id FROM provider_payouts WHERE batch_id = $1 AND status IN ('pending', 'processing') ORDER BY created_at`, batchID)
	if err != nil {
		return err
	}
	ids := make([]uuid.UUID, 0)
	for rows.Next() {
		var id uuid.UUID
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	rows.Close()
	var firstErr error
	for _, id := range ids {
		if err := a.executeProviderPayout(ctx, id); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	a.refreshPayoutBatch(ctx, batchID)
	return firstErr
}

func (a *API) executeProviderPayout(ctx context.Context, payoutID uuid.UUID) error {
	var (
		companyID                  uuid.UUID
		amount                     int64
		status, reference          string
		bankCode, bankName         string
		accountNumber, accountName string
		transferID                 *string
	)
	err := a.svc.DB.QueryRow(ctx, `
		SELECT company_id, amount_minor, status, reference, bank_code, bank_name,
		       account_number, account_name, provider_transfer_id
		FROM provider_payouts WHERE id = $1`, payoutID).Scan(
		&companyID, &amount, &status, &reference, &bankCode, &bankName,
		&accountNumber, &accountName, &transferID)
	if err != nil {
		return err
	}
	if status == "successful" || status == "failed" || status == "reversed" {
		return nil
	}
	if status == "processing" {
		a.reconcileProviderPayout(ctx, payoutID)
		return nil
	}
	var recipientCode string
	_ = a.svc.DB.QueryRow(ctx, `
		SELECT COALESCE(paystack_recipient_code, '')
		FROM provider_payout_accounts WHERE company_id = $1`, companyID).Scan(&recipientCode)
	result, err := a.svc.Payments.Transfer(ctx, payments.TransferRequest{
		AmountMinor: amount, AccountNumber: accountNumber, AccountName: accountName,
		BankCode: bankCode, Reference: reference, SenderName: "BOL",
		Narration: "BOL provider earnings payout", RecipientCode: recipientCode,
	})
	if err != nil {
		if errors.Is(err, payments.ErrRejected) {
			// A stale recipient is rebuilt on the next attempt; invalid bank
			// details simply fail again with a clear reason.
			if recipientCode != "" {
				_, _ = a.svc.DB.Exec(ctx,
					`UPDATE provider_payout_accounts SET paystack_recipient_code = NULL, updated_at = now() WHERE company_id = $1`,
					companyID)
			}
			return a.failPayout(ctx, payoutID, err.Error())
		}
		// Ambiguous transport or server failure: keep the funds reserved, mark
		// the payout processing and reconcile later by merchant reference.
		// Never retry with a new reference blindly.
		a.log.Warn("payout transfer outcome is unknown", "payout_id", payoutID, "error", err)
		_, _ = a.svc.DB.Exec(ctx,
			`UPDATE provider_payouts SET status = 'processing', last_checked_at = now(), updated_at = now() WHERE id = $1`, payoutID)
		return err
	}
	if result.RecipientCode != "" && result.RecipientCode != recipientCode {
		_, _ = a.svc.DB.Exec(ctx,
			`UPDATE provider_payout_accounts SET paystack_recipient_code = $2, updated_at = now() WHERE company_id = $1`,
			companyID, result.RecipientCode)
	}
	if strings.EqualFold(result.Status, "SUCCESS") {
		return a.completePayoutSuccess(ctx, payoutID, result.ID, companyID)
	}
	switch result.Status {
	case "PAYMENT_FAILED", "REVERSED_BY_VENDOR", "CANCELLED", "REFUND":
		return a.failPayout(ctx, payoutID, "Paystack reported "+result.Status)
	}
	_, err = a.svc.DB.Exec(ctx, `
		UPDATE provider_payouts
		SET status = 'processing', provider_transfer_id = NULLIF($2, ''),
		    last_checked_at = now(), updated_at = now()
		WHERE id = $1`, payoutID, result.ID)
	if err == nil {
		a.notifyProviderPayout(ctx, companyID, "payout_processing", amount)
	}
	return err
}

func (a *API) completePayoutSuccess(ctx context.Context, payoutID uuid.UUID, transferID string, companyID uuid.UUID) error {
	err := pgx.BeginFunc(ctx, a.svc.DB, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			UPDATE provider_payouts
			SET status = 'successful', provider_transfer_id = NULLIF($2, ''),
			    completed_at = now(), failure_reason = NULL, updated_at = now()
			WHERE id = $1 AND status <> 'successful'`, payoutID, transferID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			UPDATE provider_ledger_entries
			SET status = 'paid', updated_at = now()
			WHERE payout_id = $1 AND status = 'payout_processing'`, payoutID)
		return err
	})
	if err != nil {
		return err
	}
	var amount int64
	_ = a.svc.DB.QueryRow(ctx, `SELECT amount_minor FROM provider_payouts WHERE id = $1`, payoutID).Scan(&amount)
	a.notifyProviderPayout(ctx, companyID, "payout_success", amount)
	return nil
}

func (a *API) failPayout(ctx context.Context, payoutID uuid.UUID, reason string) error {
	var companyID uuid.UUID
	var amount int64
	err := pgx.BeginFunc(ctx, a.svc.DB, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT company_id, amount_minor FROM provider_payouts WHERE id = $1 FOR UPDATE`, payoutID).Scan(&companyID, &amount); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE provider_payouts SET status = 'failed', failure_reason = $2,
			       completed_at = now(), updated_at = now()
			WHERE id = $1 AND status <> 'successful'`, payoutID, reason); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			UPDATE provider_ledger_entries
			SET status = 'available', payout_id = NULL, updated_at = now()
			WHERE payout_id = $1 AND status = 'payout_processing'`, payoutID)
		return err
	})
	if err != nil {
		return err
	}
	a.notifyProviderPayout(ctx, companyID, "payout_failed", amount)
	return nil
}

func (a *API) rearmFailedPayout(ctx context.Context, payoutID uuid.UUID) error {
	return pgx.BeginFunc(ctx, a.svc.DB, func(tx pgx.Tx) error {
		var (
			companyID uuid.UUID
			amount    int64
			status    string
			reference string
		)
		if err := tx.QueryRow(ctx, `
			SELECT company_id, amount_minor, status, reference
			FROM provider_payouts WHERE id = $1 FOR UPDATE`, payoutID).Scan(
			&companyID, &amount, &status, &reference); err != nil {
			return err
		}
		if status == "successful" || status == "processing" {
			return fmt.Errorf("payout is not retryable")
		}
		var available int64
		if err := tx.QueryRow(ctx, `
			SELECT COALESCE(SUM(net_minor), 0)::bigint FROM provider_ledger_entries
			WHERE company_id = $1 AND status = 'available'`, companyID).Scan(&available); err != nil {
			return err
		}
		if available < amount {
			return fmt.Errorf("provider has %d available, payout needs %d", available, amount)
		}
		var reserved int64
		rows, err := tx.Query(ctx, `
			SELECT id, net_minor FROM provider_ledger_entries
			WHERE company_id = $1 AND status = 'available'
			ORDER BY available_at, created_at
			FOR UPDATE SKIP LOCKED`, companyID)
		if err != nil {
			return err
		}
		ids := make([]uuid.UUID, 0)
		for rows.Next() {
			var id uuid.UUID
			var net int64
			if rows.Scan(&id, &net) == nil && reserved < amount {
				ids = append(ids, id)
				reserved += net
			}
		}
		rows.Close()
		if reserved < amount {
			return fmt.Errorf("not enough eligible ledger rows")
		}
		for _, id := range ids {
			if _, err := tx.Exec(ctx, `
				UPDATE provider_ledger_entries
				SET status = 'payout_processing', payout_id = $2, updated_at = now()
				WHERE id = $1 AND status = 'available'`, id, payoutID); err != nil {
				return err
			}
		}
		_, err = tx.Exec(ctx, `
			UPDATE provider_payouts
			SET status = 'pending', reference = $2, failure_reason = NULL,
			    provider_transfer_id = NULL, completed_at = NULL, updated_at = now()
			WHERE id = $1`, payoutID, reference+"-R"+strconv.FormatInt(time.Now().Unix()%100000, 10))
		return err
	})
}

func (a *API) reconcileProviderPayout(ctx context.Context, payoutID uuid.UUID) {
	var (
		companyID  uuid.UUID
		reference  string
		status     string
		transferID *string
	)
	err := a.svc.DB.QueryRow(ctx, `
		SELECT company_id, reference, status, provider_transfer_id
		FROM provider_payouts WHERE id = $1`, payoutID).Scan(&companyID, &reference, &status, &transferID)
	if err != nil || status != "processing" {
		return
	}
	transaction, err := a.svc.Payments.RequeryTransfer(ctx, reference)
	if err != nil {
		_, _ = a.svc.DB.Exec(ctx, `UPDATE provider_payouts SET last_checked_at = now() WHERE id = $1`, payoutID)
		return
	}
	switch transaction.Status {
	case "SUCCESS":
		_ = a.completePayoutSuccess(ctx, payoutID, transaction.ID, companyID)
	case "REFUND", "CANCELLED", "PAYMENT_FAILED", "REVERSED_BY_VENDOR":
		_ = a.failPayout(ctx, payoutID, "Paystack reported "+transaction.Status)
	}
}

// reconcilePayoutFromWebhook verifies a Paystack transfer event against the API
// before updating the payout. The scheduled reconciliation job still covers
// missed webhooks.
func (a *API) reconcilePayoutFromWebhook(ctx context.Context, reference string) {
	if strings.TrimSpace(reference) == "" || !a.svc.Payments.Configured() {
		return
	}
	var (
		payoutID  uuid.UUID
		companyID uuid.UUID
		status    string
	)
	if err := a.svc.DB.QueryRow(ctx, `
		SELECT id, company_id, status FROM provider_payouts WHERE reference = $1`,
		reference).Scan(&payoutID, &companyID, &status); err != nil {
		a.log.Warn("Paystack transfer webhook for an unknown reference", "reference", reference)
		return
	}
	if status == "successful" || status == "failed" || status == "reversed" {
		return
	}
	transaction, err := a.svc.Payments.RequeryTransfer(ctx, reference)
	if err != nil {
		a.log.Warn("could not verify a Paystack transfer webhook", "reference", reference, "error", err)
		return
	}
	switch transaction.Status {
	case "SUCCESS":
		_ = a.completePayoutSuccess(ctx, payoutID, transaction.ID, companyID)
	case "REFUND", "CANCELLED", "PAYMENT_FAILED", "REVERSED_BY_VENDOR":
		_ = a.failPayout(ctx, payoutID, "Paystack reported "+transaction.Status)
	default:
		_, _ = a.svc.DB.Exec(ctx,
			`UPDATE provider_payouts SET last_checked_at = now(), updated_at = now() WHERE id = $1`, payoutID)
	}
}

func (a *API) refreshPayoutBatch(ctx context.Context, batchID uuid.UUID) {
	_, _ = a.svc.DB.Exec(ctx, `
		UPDATE payout_batches b
		SET status = CASE
			WHEN NOT EXISTS (SELECT 1 FROM provider_payouts p WHERE p.batch_id = b.id AND p.status IN ('pending', 'processing')) THEN 'completed'
			ELSE 'processing' END,
		    completed_at = CASE
			WHEN NOT EXISTS (SELECT 1 FROM provider_payouts p WHERE p.batch_id = b.id AND p.status IN ('pending', 'processing')) THEN now()
			ELSE NULL END,
		    updated_at = now()
		WHERE b.id = $1`, batchID)
}

func (a *API) notifyProviderPayout(ctx context.Context, companyID uuid.UUID, event string, amount int64) {
	title, body := bookingProviderEventCopy(event, nil, "", "")
	if title == "" {
		return
	}
	if amount > 0 {
		body += " · " + formatMinorAmount(amount, "NGN")
	}
	for _, memberID := range a.companyMemberIDs(ctx, companyID) {
		a.createNotification(ctx, memberID, notifications.Input{
			Kind: "booking", Title: title, Body: body, URL: "/dashboard/company/settlements",
			Data: map[string]any{"event": event, "amount_minor": amount},
		})
	}
}
