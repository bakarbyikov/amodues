package bootstrap

import (
	"context"

	"github.com/Domenick1991/students/config"
	eventproducer "github.com/Domenick1991/students/internal/producer/event_producer"
	"github.com/Domenick1991/students/internal/services/mailService"
	parserservice "github.com/Domenick1991/students/internal/services/parserService"
	userservice "github.com/Domenick1991/students/internal/services/userService"
)

func InitMailService(
	eventProducer *eventproducer.EventProducer,
	parserService *parserservice.ParserService,
	userService *userservice.UserService,
	cfg *config.Config,
) *mailService.MailService {
	return mailService.NewMailService(
		context.Background(),
		eventProducer,
		parserService,
		userService,
	)
}
