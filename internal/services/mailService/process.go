package mailService

import (
	"context"
	"log/slog"

	"github.com/Domenick1991/students/internal/models"
	"github.com/pkg/errors"
)

func (s *MailService) Process(
	ctx context.Context,
	mails []*models.Mail,
) error {
	slog.Info("Mail service got", "mails", mails)
	// one error for all mails prob bad idea

	for _, mail := range mails {
		events, err := s.parserService.Parse(ctx, mail.Text)
		if err != nil {
			return errors.Wrap(err, "Parser error")
		}
		username, err := s.userService.GetUsernames(ctx, mail.Reciever)
		if err != nil {
			return errors.Wrap(err, "User error")
		}

		err = s.eventProducer.Produce(
			ctx,
			&models.UserEvents{
				Username: username[0],
				Events:   events,
			},
		)
		if err != nil {
			return errors.Wrap(err, "Producer error")
		}
	}
	return nil
}
