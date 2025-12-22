package eventproducer

import (
	"context"
	"encoding/json"

	"github.com/Domenick1991/students/internal/models"
	"github.com/segmentio/kafka-go"
)

func (c *EventProducer) Produce(
	ctx context.Context,
	events []*models.Event,
) error {
	messages := make([]kafka.Message, len(events))
	for i, event := range events {
		value, err := json.Marshal(event)
		if err != nil {
			return err
		}
		messages[i] = kafka.Message{
			Value: value,
		}
	}
	return c.writer.WriteMessages(ctx, messages...)
}
