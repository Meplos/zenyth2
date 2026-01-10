package goosemq

import (
	"context"

	"github.com/Meplos/goosemq/pkg/client"
	"github.com/Meplos/goosemq/pkg/config"
	"github.com/Meplos/goosemq/pkg/data"
)

type GooseMqProducer struct {
	producer client.Producer
}

func New(ctx context.Context, host string, port string) *GooseMqProducer {
	p := client.NewProducer(config.ConnexionInfo{
		Host: host,
		Port: port,
	})
	go p.Start()

	go func() {
		<-ctx.Done()
		p.Stop()
	}()

	return &GooseMqProducer{
		producer: p,
	}
}

func (p *GooseMqProducer) Publish(ctx context.Context, topic string, payload any) error {
	err := p.producer.Publish(topic, payload.(data.Content))
	return err
}
