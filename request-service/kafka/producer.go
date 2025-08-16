package kafka

import (
	"encoding/json"
	"log"

	"github.com/IBM/sarama"
	"github.com/ultimate-listener/request-service/models"
)

type Producer struct {
	producer sarama.SyncProducer
}

func NewProducer(brokers []string) (*Producer, error) {
	config := sarama.NewConfig()
	config.Producer.RequiredAcks = sarama.WaitForAll
	config.Producer.Retry.Max = 5
	config.Producer.Return.Successes = true

	producer, err := sarama.NewSyncProducer(brokers, config)
	if err != nil {
		return nil, err
	}

	return &Producer{
		producer: producer,
	}, nil
}

func (p *Producer) PublishWithKey(key string, value interface{}) error {
	jsonData, err := json.Marshal(value)
	if err != nil {
		return err
	}

	msg := &sarama.ProducerMessage{
		Topic: "requests",
		Key:   sarama.StringEncoder(key),
		Value: sarama.StringEncoder(jsonData),
	}

	partition, offset, err := p.producer.SendMessage(msg)
	if err != nil {
		return err
	}

	log.Printf("Message published to topic %s, partition %d, offset %d with key %s\n",
		msg.Topic, partition, offset, key)
	return nil
}

func (p *Producer) Close() error {
	return p.producer.Close()
}

func (p *Producer) PublishRequestEvent(req *models.Request) error {
	// Use the request ID as the key for the Kafka message
	key := req.ID.String()

	// Publish the request using the existing PublishWithKey method
	return p.PublishWithKey(key, req)
}

func (p *Producer) PublishMedicalRequestEvent(req *models.MedicalRequest) error {
	// Use the request ID as the key for the Kafka message
	key := req.RequestID.String()

	// Publish the medical request using the existing PublishWithKey method
	return p.PublishWithKey(key, req)
}
