package activities

import (
	"context"

	"template/shared-kernel/kafka"
)

type ProducerActivity struct {
	Producer *kafka.Producer
}

func (a *ProducerActivity) ProduceEvent(ctx context.Context, msg string) error {
	return a.Producer.Publish(ctx, []byte(msg))
}
