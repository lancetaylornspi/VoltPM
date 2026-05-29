package subscriber

import (
	"context"
	"encoding/json"

	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
	"github.com/voltpm/realtime-svc/internal/hub"
)

// RedisSubscriber listens to Redis pub/sub channels and forwards events to the hub.
type RedisSubscriber struct {
	rdb    *redis.Client
	hub    *hub.Hub
	logger zerolog.Logger
}

// New creates a RedisSubscriber.
func New(rdb *redis.Client, h *hub.Hub, logger zerolog.Logger) *RedisSubscriber {
	return &RedisSubscriber{rdb: rdb, hub: h, logger: logger}
}

// Run subscribes to voltpm:* channels and fans out to WebSocket clients.
// Blocking — run in a goroutine.
func (s *RedisSubscriber) Run(ctx context.Context) {
	pubsub := s.rdb.PSubscribe(ctx, "voltpm:*")
	defer pubsub.Close()

	s.logger.Info().Msg("Redis subscriber started — listening on voltpm:*")

	ch := pubsub.Channel()
	for {
		select {
		case msg, ok := <-ch:
			if !ok {
				s.logger.Warn().Msg("Redis pub/sub channel closed")
				return
			}
			s.dispatch(msg)
		case <-ctx.Done():
			return
		}
	}
}

// dispatch routes a Redis message to the correct hub rooms.
func (s *RedisSubscriber) dispatch(msg *redis.Message) {
	// Parse the event to determine which rooms to broadcast to
	var event map[string]any
	if err := json.Unmarshal([]byte(msg.Payload), &event); err != nil {
		s.logger.Warn().Err(err).Str("channel", msg.Channel).Msg("unmarshal event")
		return
	}

	// Determine target rooms based on event type
	rooms := s.resolveRooms(msg.Channel, event)
	if len(rooms) == 0 {
		// Broadcast to all if no room mapping
		s.hub.BroadcastAll([]byte(msg.Payload))
		return
	}

	total := 0
	for _, room := range rooms {
		total += s.hub.Broadcast(room, []byte(msg.Payload))
	}
	s.logger.Debug().
		Str("channel", msg.Channel).
		Strs("rooms", rooms).
		Int("recipients", total).
		Msg("event dispatched")
}

// resolveRooms maps a Redis channel + event to WebSocket room names.
// Room naming convention: "portfolio:{id}", "project:{id}", "global"
func (s *RedisSubscriber) resolveRooms(channel string, event map[string]any) []string {
	switch channel {
	case "voltpm:project:updated":
		if pid, ok := event["project_id"]; ok {
			return []string{
				"global",
				formatRoom("project", pid),
			}
		}
	case "voltpm:portfolio:updated":
		if pfid, ok := event["portfolio_id"]; ok {
			return []string{
				"global",
				formatRoom("portfolio", pfid),
			}
		}
	}
	return []string{"global"}
}

func formatRoom(prefix string, id any) string {
	switch v := id.(type) {
	case float64:
		return formatRoom(prefix, int64(v))
	case int64:
		return prefix + ":" + json.Number(string(rune(v))).String()
	case string:
		return prefix + ":" + v
	}
	return prefix
}
