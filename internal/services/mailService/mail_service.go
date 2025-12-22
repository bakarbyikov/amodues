package mailService

import (
	"context"

	"github.com/Domenick1991/students/internal/models"
)

type EventProducer interface {
	PostEvents(
		ctx context.Context,
		events []*models.Event,
	) error
}

type ParserService interface {
	Parse(
		ctx context.Context,
		mails []*models.Mail,
	) ([]*models.Event, error)
}

type MailService struct {
	eventProducer EventProducer
	parserService ParserService
}

func NewMailService(
	ctx context.Context,
	eventProducer EventProducer,
	parserService ParserService,
) *MailService {
	return &MailService{
		eventProducer: eventProducer,
		parserService: parserService,
	}
}
