package kafka

import (
	"context"
)

type Handler func(ctx context.Context, msg []byte) error

func Consume(ctx context.Context, brokers []string, topic string, h Handler) error {
	// pseudo code
	return nil
}
