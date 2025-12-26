package mailconsumer

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/Domenick1991/students/internal/models"
	"github.com/pkg/errors"
	"github.com/segmentio/kafka-go"
)

func (c *MailConsumer) Consume(ctx context.Context) {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:           c.kafkaBroker,
		GroupID:           "MailService_group",
		Topic:             c.topicName,
		HeartbeatInterval: 3 * time.Second, // TODO: put into config
		SessionTimeout:    30 * time.Second,
	})
	defer r.Close()

	for {
		msg, err := r.ReadMessage(ctx)
		if err != nil {
			slog.Error("MailConsumer.consume error", "error", err.Error())
		}
		slog.Info("Got", "message", msg.Value)
		var mail *models.Mail
		err = json.Unmarshal(msg.Value, &mail)
		if err != nil {
			slog.Error("Parce", "error", err)
			continue
		}
		err = c.mailProcessor.Handle(ctx, mail)
		if err != nil {
			slog.Error(errors.Wrap(err, "handle error").Error())
		}
	}

}
