package queue

import (
	"encoding/json"
	"time"

	"github.com/nats-io/nats.go"
)

type Publisher struct {
	Conn *nats.Conn
	JS   nats.JetStreamContext
}

func New(url string) (*Publisher, error) {
	nc, err := nats.Connect(url, nats.RetryOnFailedConnect(true), nats.MaxReconnects(-1), nats.ReconnectWait(2*time.Second), nats.Timeout(15*time.Second))
	if err != nil {
		return nil, err
	}
	js, err := nc.JetStream()
	if err != nil {
		return nil, err
	}
	if _, err = js.StreamInfo("DOCUMENTS"); err != nil {
		if _, err = js.AddStream(&nats.StreamConfig{Name: "DOCUMENTS", Subjects: []string{"document.uploaded"}, Storage: nats.FileStorage}); err != nil {
			return nil, err
		}
	}
	return &Publisher{Conn: nc, JS: js}, nil
}

func (p Publisher) Publish(subject string, value any) error {
	body, err := json.Marshal(value)
	if err != nil {
		return err
	}
	_, err = p.JS.Publish(subject, body)
	return err
}
