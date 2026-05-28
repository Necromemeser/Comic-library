package nats

import (
	"context"

	"github.com/nats-io/nats.go"
)

type NATSPublisher struct {
	nc *nats.Conn
}

func NewPublisher(nc *nats.Conn) *NATSPublisher {
	return &NATSPublisher{nc: nc}
}

func (p *NATSPublisher) PublishDBUpdated(ctx context.Context) error {
	return p.nc.Publish("xkcd.db.updated", []byte("updated"))
}
