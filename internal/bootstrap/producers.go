package bootstrap

import (
	"fmt"

	"github.com/Domenick1991/students/config"
	eventproducer "github.com/Domenick1991/students/internal/producer/event_producer"
)

func InitEventProducer(
	cfg *config.Config,
) *eventproducer.EventProducer {
	kafkaBrockers := []string{fmt.Sprintf(
		"%v:%v", cfg.Kafka.Host, cfg.Kafka.Port,
	)}

	return eventproducer.NewEventProducer(
		kafkaBrockers,
		cfg.Kafka.StudentInfoUpsertTopicName,
	)
}
