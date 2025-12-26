package bootstrap

import (
	"github.com/Domenick1991/students/internal/services/mailService"
	mailprocessor "github.com/Domenick1991/students/internal/services/processors/mail_processor"
)

func InitMailProcessor(
	mailService *mailService.MailService,
) *mailprocessor.MailProcessor {
	return mailprocessor.NewStudentsInfoProcessor(mailService)
}
