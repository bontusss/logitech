package billing

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestOwnerHelpers(t *testing.T) {
	// CompanyOwner
	co := CompanyOwner(uuid.MustParse("11111111-1111-1111-1111-111111111111"))
	require.True(t, co.Valid())
	require.True(t, co.Audience() == AudienceProvider)
	require.Equal(t, uuid.MustParse("11111111-1111-1111-1111-111111111111"), co.ID())

	// CustomerOwner
	cu := CustomerOwner(uuid.MustParse("22222222-2222-2222-2222-222222222222"))
	require.True(t, cu.Valid())
	require.True(t, cu.Audience() == AudienceCustomer)
	require.Equal(t, uuid.MustParse("22222222-2222-2222-2222-222222222222"), cu.ID())

	// Invalid owner (both nil)
	inv := Owner{}
	require.False(t, inv.Valid())

	// Invalid owner (both set)
	both := Owner{CompanyID: &uuid.UUID{}, UserID: &uuid.UUID{}}
	require.False(t, both.Valid())
}

func TestEntitlements(t *testing.T) {
	e := Entitlements{
		"max_branches": 3,
		"confirmed_pricing": true,
	}

	// Bool returns false for missing keys
	require.False(t, e.Bool("nonexistent"))

	// Bool returns the value when present
	require.True(t, e.Bool("confirmed_pricing"))

	// Limit with numeric value returns the value and unlimited=false
	max, unltd := e.Limit("max_branches")
	require.Equal(t, 3, max)
	require.False(t, unltd)

	// Limit with nil/missing returns 0 and unlimited=true
	max2, unltd2 := e.Limit("nonexistent")
	require.Equal(t, 0, max2)
	require.True(t, unltd2)

	// Limit with float64
	e2 := Entitlements{"max_staff": float64(5)}
	max3, unltd3 := e2.Limit("max_staff")
	require.Equal(t, 5, max3)
	require.False(t, unltd3)
}

func TestSubscriptionHasAccess(t *testing.T) {
	now := time.Now()

	// Active - has access
	active := &Subscription{Status: StatusActive}
	require.True(t, active.HasAccess(now))

	// Trialing - has access
	trialling := &Subscription{Status: StatusTrialing}
	require.True(t, trialling.HasAccess(now))

	// Past due within grace - has access
	pastDueGrace := &Subscription{
		Status:    StatusPastDue,
		GraceUntil: func() *time.Time { deadline := now.Add(2 * 24 * time.Hour); return &deadline }(),
	}
	require.True(t, pastDueGrace.HasAccess(now))

	// Past due outside grace - no access
	pastDueExp := &Subscription{
		Status:    StatusPastDue,
		GraceUntil: func() *time.Time { deadline := now.Add(-2 * 24 * time.Hour); return &deadline }(),
	}
	require.False(t, pastDueExp.HasAccess(now))

	// Unpaid within grace - has access
	unpaidGrace := &Subscription{
		Status:    StatusUnpaid,
		GraceUntil: func() *time.Time { deadline := now.Add(5 * 24 * time.Hour); return &deadline }(),
	}
	require.True(t, unpaidGrace.HasAccess(now))

	// Unpaid outside grace - no access
	unpaidExp := &Subscription{
		Status:    StatusUnpaid,
		GraceUntil: func() *time.Time { deadline := now.Add(-5 * 24 * time.Hour); return &deadline }(),
	}
	require.False(t, unpaidExp.HasAccess(now))

	// Canceled within period end - has access
	canceled := &Subscription{
		Status:               StatusCanceled,
		CurrentPeriodEnd:     func() *time.Time { deadline := now.Add(10 * 24 * time.Hour); return &deadline }(),
	}
	require.True(t, canceled.HasAccess(now))

	// Canceled outside period end - no access
	canceledExp := &Subscription{
		Status:               StatusCanceled,
		CurrentPeriodEnd:     func() *time.Time { deadline := now.Add(-10 * 24 * time.Hour); return &deadline }(),
	}
	require.False(t, canceledExp.HasAccess(now))

	// Expired - no access
	expired := &Subscription{Status: StatusExpired}
	require.False(t, expired.HasAccess(now))
}

func TestPlanIsFree(t *testing.T) {
	// Free plan
	free := &Plan{IsFree: true}
	require.True(t, free.IsFree)

	// Paid plan
	paid := &Plan{IsFree: false}
	require.False(t, paid.IsFree)
}

func TestCheckoutResult(t *testing.T) {
	// Free checkout
	freeResult := CheckoutResult{Free: true, Message: "Free plan activated"}
	require.True(t, freeResult.Free)

	// Paid checkout
	paidResult := CheckoutResult{Free: false, Message: "Redirect to payment"}
	require.False(t, paidResult.Free)

	// Scheduled
	scheduled := CheckoutResult{Scheduled: true, Message: "Plan change scheduled"}
	require.True(t, scheduled.Scheduled)
}

func TestSummaryDefaultValues(t *testing.T) {
	s := Summary{
		Plan:        nil,
		Subscription: nil,
		GraceDays:   7,
		BachsEnabled: false,
	}
	require.False(t, s.BachsEnabled)
	require.Equal(t, 7, s.GraceDays)
	require.Nil(t, s.Plan)
	require.Nil(t, s.Subscription)
	require.Nil(t, s.Invoices)
	require.Nil(t, s.PendingPlan)
}

func TestSchemaValidation(t *testing.T) {
	// Verify error constants exist and are properly defined
	require.NotNil(t, ErrPlanLimit)
	require.NotNil(t, ErrNotFound)
	require.NotNil(t, ErrPlanUnavailable)
	require.NotNil(t, ErrProviderDisabled)
	require.NotNil(t, ErrAlreadySubscribed)
	require.NotNil(t, ErrNotSubscribed)
}