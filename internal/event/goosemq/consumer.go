package goosemq

import (
	"context"

	"github.com/Meplos/goosemq/pkg/client"
	"github.com/Meplos/goosemq/pkg/config"
	"github.com/Meplos/goosemq/pkg/data"
	"github.com/Meplos/zenyth2/pkg/event"
)

type GooseMQConsumer struct {
	consumer client.Consumer
	ctx      context.Context
}

func NewConsumer(host string, port string) *GooseMQConsumer {
	return &GooseMQConsumer{
		consumer: client.NewConsumer(config.ConnexionInfo{
			Host: host,
			Port: port,
		}),
	}
}

func (c *GooseMQConsumer) Subscribe(topic string, handler event.EventHandler) {
	c.consumer.Subscribe(topic, func(body data.Content) error {
		return handler(c.ctx, body)
	})
}
func (c *GooseMQConsumer) Start(ctx context.Context) {
	c.ctx = ctx
	go c.consumer.Start()
	go func() {
		<-ctx.Done()
		c.Stop(ctx)
	}()
}
func (c *GooseMQConsumer) Stop(ctx context.Context) {
	c.consumer.Stop()
}
