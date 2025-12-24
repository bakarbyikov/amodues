package eventproducer

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/Domenick1991/students/internal/models"
	"github.com/segmentio/kafka-go"
)

func (c *EventProducer) Produce(
	ctx context.Context,
	events []*models.Event,
) error {
	slog.Info("Producing", "events", events)
	messages := make([]kafka.Message, len(events))
	for i, event := range events {
		value, err := json.Marshal(event)
		if err != nil {
			slog.Error("EventProducer.produce error", "error", err.Error())
			return err
		}
		messages[i] = kafka.Message{
			Value: value,
		}
	}
	err := c.writer.WriteMessages(ctx, messages...)
	if err != nil {
		slog.Error("EventProducer.produce write error", "error", err.Error())
	}
	return err
}
