package event

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type FakePublisher struct {
	Published []Event
}

func (p *FakePublisher) Publish(ctx context.Context, topic string, payload any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	p.Published = append(p.Published, Event{
		ID:        uuid.NewString(),
		Timestamp: time.Now(),
		Topic:     topic,
		Payload:   data,
	})
	return nil
}

func NewFakePublisher() EventPublisher {
	return &FakePublisher{
		Published: make([]Event, 0),
	}
}

type FakeConsumer struct {
	handlers map[string]EventHandler
}

func (c *FakeConsumer) Start(ctx context.Context) {}

func (c *FakeConsumer) Subscribe(topic string, handler EventHandler) {
	c.handlers[topic] = handler
}

func (c *FakeConsumer) Stop(ctx context.Context) {}

func (c *FakeConsumer) Emit(topic string, payload any) error {
	data, _ := json.Marshal(payload)

	if h, ok := c.handlers[topic]; ok {
		return h(context.Background(), Event{
			Topic:     topic,
			Payload:   data,
			Timestamp: time.Now(),
		})
	}
	return nil
}

func NewFakeConsumer() *FakeConsumer {
	return &FakeConsumer{
		handlers: make(map[string]EventHandler),
	}
}
