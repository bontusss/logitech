package billing

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Run keeps billing state honest between webhooks: it expires grace periods
// and sends renewal reminders once per cycle. Bachs performs the actual
// renewals, so nothing here charges a card.
func (s *Service) Run(ctx context.Context) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	initial := time.NewTimer(time.Minute)
	defer initial.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-initial.C:
			s.runOnce(ctx)
		case <-ticker.C:
			s.runOnce(ctx)
		}
	}
}

func (s *Service) runOnce(ctx context.Context) {
	s.expireGracePeriods(ctx)
	s.sendRenewalReminders(ctx)
}

func (s *Service) expireGracePeriods(ctx context.Context) {
	rows, err := s.DB.Query(ctx, `
		SELECT company_id, user_id FROM billing_subscriptions
		WHERE status IN ('past_due', 'unpaid')
		  AND grace_until IS NOT NULL AND grace_until < now()`)
	if err != nil {
		s.Log.Error("could not load expired grace periods", "error", err)
		return
	}
	owners := []Owner{}
	for rows.Next() {
		var owner Owner
		if err := rows.Scan(&owner.CompanyID, &owner.UserID); err != nil {
			rows.Close()
			s.Log.Error("could not scan expired subscription", "error", err)
			return
		}
		owners = append(owners, owner)
	}
	rows.Close()

	for _, owner := range owners {
		sub, err := s.loadSubscription(ctx, owner)
		if err != nil {
			continue
		}
		if _, err := s.DB.Exec(ctx, `UPDATE billing_subscriptions
			SET status = 'expired', cancel_at_period_end = false, updated_at = now()
			WHERE id = $1 AND status IN ('past_due', 'unpaid')`, sub.ID); err != nil {
			s.Log.Error("could not expire subscription", "error", err, "subscription_id", sub.ID)
			continue
		}
		if sent, err := s.markNotification(ctx, sub.ID, "expired", sub.CurrentPeriodEnd); err != nil {
			s.Log.Error("could not record expiration notification", "error", err)
		} else if sent {
			s.sendEnded(ctx, owner, sub.Plan)
		}
		s.Log.Warn("subscription grace period expired", "subscription_id", sub.ID)
	}
}

func (s *Service) sendRenewalReminders(ctx context.Context) {
	rows, err := s.DB.Query(ctx, `
		SELECT company_id, user_id FROM billing_subscriptions
		WHERE status = 'active' AND provider = 'bachs'
		  AND next_billed_at IS NOT NULL
		  AND next_billed_at BETWEEN now() AND now() + make_interval(days => $1)`, s.ReminderDays)
	if err != nil {
		s.Log.Error("could not load upcoming renewals", "error", err)
		return
	}
	owners := []Owner{}
	for rows.Next() {
		var owner Owner
		if err := rows.Scan(&owner.CompanyID, &owner.UserID); err != nil {
			rows.Close()
			s.Log.Error("could not scan upcoming renewal", "error", err)
			return
		}
		owners = append(owners, owner)
	}
	rows.Close()

	for _, owner := range owners {
		sub, err := s.loadSubscription(ctx, owner)
		if err != nil || sub.NextBilledAt == nil {
			continue
		}
		sent, err := s.markNotification(ctx, sub.ID, "renewal_reminder", sub.NextBilledAt)
		if err != nil {
			s.Log.Error("could not record renewal reminder", "error", err)
			continue
		}
		if !sent || s.Mailer == nil {
			continue
		}
		name, email, err := s.ownerContact(ctx, owner)
		if err != nil {
			continue
		}
		planName := "your plan"
		amount := sub.Amount
		if sub.Plan != nil {
			planName = sub.Plan.Name
		}
		if err := s.Mailer.SendRenewalReminder(ctx, email, name, planName, amount, sub.Currency,
			sub.NextBilledAt.Format("2 Jan 2006")); err != nil {
			s.Log.Warn("could not queue renewal reminder", "error", err)
		}
	}
}

// markNotification returns true when this cycle's notification is new.
func (s *Service) markNotification(ctx context.Context, subscriptionID uuid.UUID, kind string, periodEnd *time.Time) (bool, error) {
	var end any
	if periodEnd != nil {
		end = *periodEnd
	}
	tag, err := s.DB.Exec(ctx, `
		INSERT INTO billing_notifications (subscription_id, kind, period_end)
		VALUES ($1, $2, $3)
		ON CONFLICT DO NOTHING`, subscriptionID, kind, end)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}
