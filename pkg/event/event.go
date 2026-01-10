package event

import (
	"context"
	"encoding/json"
	"time"
)

type Event struct {
	ID        string
	Topic     string
	Timestamp time.Time
	Payload   json.RawMessage
}

type EventHandler func(ctx context.Context, body any) error

type EventConsumer interface {
	Subscribe(topic string, handler EventHandler)
	Start(ctx context.Context)
	Stop(ctx context.Context)
}

type EventPublisher interface {
	Publish(ctx context.Context, topic string, payload any) error
}
