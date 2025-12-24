package eventproducer

import (
	"github.com/segmentio/kafka-go"
)

type EventProducer struct {
	writer *kafka.Writer
}

func NewEventProducer(
	kafkaBroker []string,
	topicName string,
) *EventProducer {
	// unclosed writer but whatever
	writer := &kafka.Writer{
		Addr:                   kafka.TCP(kafkaBroker...),
		Topic:                  topicName,
		RequiredAcks:           -1,
		AllowAutoTopicCreation: true,
	}
	return &EventProducer{
		writer: writer,
	}
}
