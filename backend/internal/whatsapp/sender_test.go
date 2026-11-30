package whatsapp

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type fakeProvider struct {
	name     string
	failures []error
	calls    int
	message  Message
	receipt  Receipt
}

func (p *fakeProvider) Name() string { return p.name }

func (p *fakeProvider) Send(_ context.Context, message Message) (Receipt, error) {
	p.calls++
	p.message = message
	if len(p.failures) > 0 {
		err := p.failures[0]
		p.failures = p.failures[1:]
		if err != nil {
			return Receipt{}, err
		}
	}
	return p.receipt, nil
}

type fakeStore struct {
	recorded []Receipt
	applied  []string
}

func (s *fakeStore) Record(_ context.Context, receipt Receipt) error {
	s.recorded = append(s.recorded, receipt)
	return nil
}

func (s *fakeStore) Apply(_ context.Context, provider, messageID, status, detail string, at time.Time) error {
	s.applied = append(s.applied, provider+"|"+messageID+"|"+status)
	return nil
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestSenderRetriesTransientFailures(t *testing.T) {
	provider := &fakeProvider{
		name:     ProviderWAHA,
		failures: []error{&APIError{Provider: "waha", Status: 503}, errors.New("connection reset")},
		receipt:  Receipt{Provider: ProviderWAHA, MessageID: "abc", To: "+2348012345678", Template: TemplatePhoneVerification},
	}
	store := &fakeStore{}
	sender := NewSender(SenderOptions{
		Provider:       provider,
		Store:          store,
		Logger:         testLogger(),
		RetryLimit:     2,
		RetryBaseDelay: time.Millisecond,
	})

	require.NoError(t, sender.SendVerificationCode(context.Background(), "+2348012345678", "123456"))
	require.Equal(t, 3, provider.calls)
	require.Equal(t, "123456", provider.message.Values[ValueCode])
	require.Equal(t, "+2348012345678", provider.message.To)
	require.Len(t, store.recorded, 1)
	require.Equal(t, "abc", store.recorded[0].MessageID)
}

func TestSenderStopsRetryingPermanentFailures(t *testing.T) {
	provider := &fakeProvider{
		name:     ProviderMeta,
		failures: []error{ErrTemplateNotConfigured},
	}
	sender := NewSender(SenderOptions{
		Provider:       provider,
		Logger:         testLogger(),
		RetryLimit:     3,
		RetryBaseDelay: time.Millisecond,
	})

	err := sender.SendBookingConfirmation(context.Background(), "+2348012345678", BookingConfirmation{FullName: "Ada"})
	require.Error(t, err)
	require.Equal(t, 1, provider.calls)
}

func TestSenderRejectsInvalidRecipientsWithoutCallingProvider(t *testing.T) {
	provider := &fakeProvider{name: ProviderWAHA}
	sender := NewSender(SenderOptions{Provider: provider, Logger: testLogger()})

	err := sender.SendDeliveryStatus(context.Background(), "08012345678", DeliveryUpdate{Status: "in_transit"})
	require.ErrorIs(t, err, ErrInvalidRecipient)
	require.Zero(t, provider.calls)
}

func TestSenderAppliesDeliveryStatus(t *testing.T) {
	store := &fakeStore{}
	sender := NewSender(SenderOptions{Provider: &fakeProvider{name: ProviderMeta}, Store: store, Logger: testLogger()})

	require.NoError(t, sender.ApplyDeliveryStatus(context.Background(), ProviderMeta, "wamid.1", StatusDelivered, "", time.Now()))
	require.Equal(t, []string{"meta|wamid.1|delivered"}, store.applied)
}

func TestNewSenderWithoutProviderIsNil(t *testing.T) {
	require.Nil(t, NewSender(SenderOptions{}))
}

func TestFactoryRejectsUnknownProvider(t *testing.T) {
	_, err := New(Options{Provider: "twilio"}, nil, testLogger())
	require.ErrorContains(t, err, "unknown provider")
}

func TestFactoryRequiresProviderCredentials(t *testing.T) {
	_, err := New(Options{Provider: ProviderWAHA}, nil, testLogger())
	require.ErrorIs(t, err, ErrNotConfigured)

	_, err = New(Options{Provider: ProviderMeta}, nil, testLogger())
	require.ErrorIs(t, err, ErrNotConfigured)
}

func TestFactoryBuildsWAHAProvider(t *testing.T) {
	sender, err := New(Options{
		Provider:       ProviderWAHA,
		WAHA:           WAHAOptions{BaseURL: "http://waha:3000", Session: "bol"},
		RetryLimit:     1,
		RetryBaseDelay: time.Millisecond,
	}, &fakeStore{}, testLogger())
	require.NoError(t, err)
	require.Equal(t, ProviderWAHA, sender.ProviderName())
}
