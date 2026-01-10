package event

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/Meplos/zenyth2/pkg/event"
	"github.com/google/uuid"
)

type FakePublisher struct {
	Published []event.Event
}

func (p *FakePublisher) Publish(ctx context.Context, topic string, payload any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	p.Published = append(p.Published, event.Event{
		ID:        uuid.NewString(),
		Timestamp: time.Now(),
		Topic:     topic,
		Payload:   data,
	})
	return nil
}

func NewFakePublisher() event.EventPublisher {
	return &FakePublisher{
		Published: make([]event.Event, 0),
	}
}

type FakeConsumer struct {
	handlers map[string]event.EventHandler
}

func (c *FakeConsumer) Start(ctx context.Context) {}

func (c *FakeConsumer) Subscribe(topic string, handler event.EventHandler) {
	c.handlers[topic] = handler
}

func (c *FakeConsumer) Stop(ctx context.Context) {}

func (c *FakeConsumer) Emit(topic string, payload any) error {

	if h, ok := c.handlers[topic]; ok {
		return h(context.Background(), payload)
	}
	return errors.New("handler_not_found")
}

func NewFakeConsumer() *FakeConsumer {
	return &FakeConsumer{
		handlers: make(map[string]event.EventHandler),
	}
}
