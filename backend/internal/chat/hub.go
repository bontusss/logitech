// Package chat fans out shipment chat events to connected WebSocket clients.
// One process broadcasts locally; when Redis is configured, events also travel
// through a pub/sub channel so every API instance reaches its own clients.
package chat

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const redisChannel = "bol:shipment-chat"

// Event is one JSON frame sent to chat clients.
type Event struct {
	Type       string `json:"type"`
	DeliveryID string `json:"delivery_id"`
	Data       any    `json:"data,omitempty"`
}

type envelope struct {
	DeliveryID string          `json:"delivery_id"`
	Payload    json.RawMessage `json:"payload"`
}

// Client is one WebSocket connection subscribed to a shipment conversation.
type Client struct {
	DeliveryID uuid.UUID
	UserKey    string
	send       chan []byte
	hub        *Hub
}

// Messages returns the channel that carries encoded Event frames to the client.
func (c *Client) Messages() <-chan []byte {
	return c.send
}

// Hub tracks local subscribers and relays events across instances.
type Hub struct {
	mu     sync.RWMutex
	rooms  map[uuid.UUID]map[*Client]struct{}
	redis  *redis.Client
	log    *slog.Logger
	closed bool
}

func NewHub(redisClient *redis.Client, log *slog.Logger) *Hub {
	if log == nil {
		log = slog.Default()
	}
	return &Hub{
		rooms: make(map[uuid.UUID]map[*Client]struct{}),
		redis: redisClient,
		log:   log,
	}
}

// Start subscribes to the Redis channel when Redis is configured. It returns
// immediately; the subscription runs until ctx is cancelled.
func (h *Hub) Start(ctx context.Context) {
	if h == nil || h.redis == nil {
		return
	}
	pubsub := h.redis.Subscribe(ctx, redisChannel)
	if _, err := pubsub.Receive(ctx); err != nil {
		h.log.Warn("shipment chat redis subscribe failed; using in-process fan-out", "error", err)
		_ = pubsub.Close()
		return
	}
	go func() {
		defer pubsub.Close()
		ch := pubsub.Channel()
		for {
			select {
			case <-ctx.Done():
				return
			case message, ok := <-ch:
				if !ok {
					return
				}
				var env envelope
				if err := json.Unmarshal([]byte(message.Payload), &env); err != nil {
					continue
				}
				id, err := uuid.Parse(env.DeliveryID)
				if err != nil {
					continue
				}
				h.broadcastLocal(id, env.Payload)
			}
		}
	}()
}

// Subscribe registers a client for one delivery's conversation.
func (h *Hub) Subscribe(deliveryID uuid.UUID, userKey string) *Client {
	client := &Client{
		DeliveryID: deliveryID,
		UserKey:    userKey,
		send:       make(chan []byte, 32),
		hub:        h,
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.rooms[deliveryID] == nil {
		h.rooms[deliveryID] = make(map[*Client]struct{})
	}
	h.rooms[deliveryID][client] = struct{}{}
	return client
}

// Unsubscribe removes a client and closes its send channel.
func (h *Hub) Unsubscribe(client *Client) {
	if client == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if room, ok := h.rooms[client.DeliveryID]; ok {
		if _, exists := room[client]; exists {
			delete(room, client)
			close(client.send)
		}
		if len(room) == 0 {
			delete(h.rooms, client.DeliveryID)
		}
	}
}

// Publish encodes an event and sends it to every instance. Without Redis it
// only reaches clients connected to this process.
func (h *Hub) Publish(ctx context.Context, deliveryID uuid.UUID, event Event) {
	if h == nil {
		return
	}
	event.DeliveryID = deliveryID.String()
	payload, err := json.Marshal(event)
	if err != nil {
		return
	}
	if h.redis != nil {
		env, envErr := json.Marshal(envelope{DeliveryID: deliveryID.String(), Payload: payload})
		if envErr == nil {
			if pubErr := h.redis.Publish(ctx, redisChannel, env).Err(); pubErr == nil {
				return
			} else {
				h.log.Warn("shipment chat redis publish failed; falling back to local fan-out", "error", pubErr)
			}
		}
	}
	h.broadcastLocal(deliveryID, payload)
}

func (h *Hub) broadcastLocal(deliveryID uuid.UUID, payload []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for client := range h.rooms[deliveryID] {
		select {
		case client.send <- payload:
		default:
			// Slow client: drop the frame instead of blocking the publisher.
		}
	}
}
