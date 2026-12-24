package chat

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

func TestHubLocalPublishReachesSubscribers(t *testing.T) {
	hub := NewHub(nil, nil)
	deliveryID := uuid.New()
	client := hub.Subscribe(deliveryID, "user:one")
	defer hub.Unsubscribe(client)

	other := uuid.New()
	otherClient := hub.Subscribe(other, "user:two")
	defer hub.Unsubscribe(otherClient)

	hub.Publish(context.Background(), deliveryID, Event{Type: "message.created", Data: map[string]string{"body": "hello"}})

	select {
	case raw := <-client.Messages():
		var parsed Event
		if err := json.Unmarshal(raw, &parsed); err != nil {
			t.Fatalf("decode event: %v", err)
		}
		if parsed.Type != "message.created" || parsed.DeliveryID != deliveryID.String() {
			t.Fatalf("unexpected event: %+v", parsed)
		}
	case <-make(chan struct{}):
		t.Fatal("unreachable")
	}

	select {
	case raw := <-otherClient.Messages():
		t.Fatalf("other delivery received event: %s", raw)
	default:
	}
}

func TestHubUnsubscribeStopsDelivery(t *testing.T) {
	hub := NewHub(nil, nil)
	deliveryID := uuid.New()
	client := hub.Subscribe(deliveryID, "user:one")
	hub.Unsubscribe(client)
	hub.Publish(context.Background(), deliveryID, Event{Type: "message.created"})

	select {
	case _, ok := <-client.Messages():
		if ok {
			t.Fatal("unsubscribed client still received an event")
		}
	default:
		t.Fatal("send channel should be closed after unsubscribe")
	}
}
