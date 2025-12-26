package eventproducer

import (
	"context"
	"encoding/json"

	"github.com/Domenick1991/students/internal/models"
	"github.com/pkg/errors"
	"github.com/segmentio/kafka-go"
)

func (c *EventProducer) Produce(
	ctx context.Context,
	events *models.UserEvents,
) error {
	value, err := json.Marshal(events)
	if err != nil {
		return errors.Wrap(err, "Serialising error")
	}
	message := kafka.Message{
		Value: value,
	}

	err = c.writer.WriteMessages(ctx, message)
	if err != nil {
		return errors.Wrap(err, "Writer error")
	}

	return nil
}
