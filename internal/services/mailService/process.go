package mailService

import (
	"context"
	"log/slog"

	"github.com/Domenick1991/students/internal/models"
)

func (s *MailService) Process(
	ctx context.Context,
	mails []*models.Mail,
) error {
	slog.Info("Mail service got", "mails", mails)
	// one error for all mails prob bad idea
	events, err := s.parserService.Parse(ctx, mails)
	if err != nil {
		slog.Error("Mail.Process error: can't parse mails", "err", err, "event", events)
		return err
	}
	return s.eventProducer.Produce(ctx, events)
}
