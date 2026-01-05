package kafka

import (
	"context"

	"github.com/segmentio/kafka-go"
)

type Producer struct {
	writer *kafka.Writer
}

func NewProducer(brokers []string, topic string) *Producer {
	return &Producer{
		writer: kafka.NewWriter(kafka.WriterConfig{
            Brokers: brokers,
            Topic:   topic,
		},
	}
}

func (p *Producer) Publish(ctx context.Context, msg []byte) error {
	return p.writer.WriteMessages(ctx, kafka.Message{
		Value: msg,
	})
}
