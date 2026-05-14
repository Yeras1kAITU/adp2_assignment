package event

import (
	"context"
	"encoding/json"
	"log"

	"github.com/nats-io/nats.go"
)

type NATSPublisher struct {
	conn *nats.Conn
}

func NewNATSPublisher(url string) (*NATSPublisher, error) {
	conn, err := nats.Connect(url)
	if err != nil {
		return nil, err
	}
	return &NATSPublisher{conn: conn}, nil
}

func (p *NATSPublisher) Publish(ctx context.Context, subject string, data interface{}) error {
	payload, err := json.Marshal(data)
	if err != nil {
		return err
	}

	if err := p.conn.Publish(subject, payload); err != nil {
		log.Printf("Failed to publish event to %s: %v", subject, err)
		return err
	}

	log.Printf("Event published: subject=%s", subject)
	return nil
}

func (p *NATSPublisher) Close() {
	p.conn.Close()
}
