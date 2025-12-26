package mailService

import (
	"context"

	"github.com/Domenick1991/students/internal/models"
)

type ParserService interface {
	Parse(
		ctx context.Context,
		text string,
	) ([]*models.Event, error)
}

type EventProducer interface {
	Produce(
		ctx context.Context,
		events *models.UserEvents,
	) error
}

type UserService interface {
	GetUsernames(
		ctx context.Context,
		emails ...string,
	) ([]string, error)
}

type MailService struct {
	eventProducer EventProducer
	parserService ParserService
	userService   UserService
}

func NewMailService(
	ctx context.Context,
	eventProducer EventProducer,
	parserService ParserService,
	userService UserService,
) *MailService {
	return &MailService{
		eventProducer: eventProducer,
		parserService: parserService,
		userService:   userService,
	}
}
