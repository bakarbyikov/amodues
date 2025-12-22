package studentsinfoprocessor

import (
	"context"

	"github.com/Domenick1991/students/internal/models"
)

type mailService interface {
	Process(ctx context.Context, mails []*models.Mail) error
}

type MailProcessor struct {
	mailService mailService
}

func NewStudentsInfoProcessor(
	mailService mailService,
) *MailProcessor {
	return &MailProcessor{
		mailService: mailService,
	}
}
