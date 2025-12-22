package mailService

import (
	"context"

	"github.com/Domenick1991/students/internal/models"
)

func (s *MailService) Process(
	ctx context.Context,
	mails []*models.Mail,
) error {
	// one error for all mails prob bad idea
	events, err := s.parserService.Parse(ctx, mails)
	if err != nil {
		return err
	}
	return s.eventProducer.PostEvents(ctx, events)
}
