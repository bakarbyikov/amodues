package mailconsumer

import (
	"context"

	"github.com/Domenick1991/students/internal/models"
)

type mailProcessor interface {
	Handle(ctx context.Context, mail *models.Mail) error
}

type MailConsumer struct {
	mailProcessor mailProcessor
	kafkaBroker   []string
	topicName     string
}

func NewMailConsumer(
	mailProcessor mailProcessor,
	kafkaBroker []string,
	topicName string,
) *MailConsumer {
	return &MailConsumer{
		mailProcessor: mailProcessor,
		kafkaBroker:   kafkaBroker,
		topicName:     topicName,
	}
}
