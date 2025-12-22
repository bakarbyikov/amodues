package bootstrap

import (
	"fmt"

	"github.com/Domenick1991/students/config"
	mailconsumer "github.com/Domenick1991/students/internal/consumer/mail_consumer"
	studentsinfoupsertconsumer "github.com/Domenick1991/students/internal/consumer/students_Info_upsert_consumer"
	mailprocessor "github.com/Domenick1991/students/internal/services/processors/mail_processor"
	studentsinfoprocessor "github.com/Domenick1991/students/internal/services/processors/students_info_processor"
)

func InitStudentInfoUpsertConsumer(
	cfg *config.Config,
	studentsInfoProcessor *studentsinfoprocessor.StudentsInfoProcessor,
) *studentsinfoupsertconsumer.StudentInfoUpsertConsumer {
	kafkaBrockers := []string{fmt.Sprintf(
		"%v:%v", cfg.Kafka.Host, cfg.Kafka.Port,
	)}
	return studentsinfoupsertconsumer.
		NewStudentInfoUpsertConsumer(
			studentsInfoProcessor,
			kafkaBrockers,
			cfg.Kafka.StudentInfoUpsertTopicName,
		)
}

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
