package bootstrap

import (
	"fmt"

	"github.com/Domenick1991/students/config"
	mailconsumer "github.com/Domenick1991/students/internal/consumer/mail_consumer"
	mailprocessor "github.com/Domenick1991/students/internal/services/processors/mail_processor"
)

func InitMailConsumer(
	mailProcessor *mailprocessor.MailProcessor,
	cfg *config.Config,
) *mailconsumer.MailConsumer {
	kafkaBrockers := []string{fmt.Sprintf(
		"%v:%v", cfg.Kafka.Host, cfg.Kafka.Port,
	)}
	return mailconsumer.NewMailConsumer(
		mailProcessor,
		kafkaBrockers,
		cfg.Kafka.MailTopicName,
	)
}
