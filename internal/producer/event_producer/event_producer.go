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
	writer := kafka.NewWriter(kafka.WriterConfig{
		Brokers:      kafkaBroker,
		Topic:        topicName,
		RequiredAcks: -1,
	})
	defer writer.Close()
	return &EventProducer{
		writer: writer,
	}
}
