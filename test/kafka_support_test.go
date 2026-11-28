package dontforget_test

import (
	"context"
	"time"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/onsi/gomega"
)

// ginkgoT is the part of testing.TB the helpers use. Ginkgo's GinkgoT provides it.
type ginkgoT interface {
	Fatal(args ...any)
	Helper()
	Errorf(format string, args ...any)
	Fatalf(format string, args ...any)
	Cleanup(func())
}

// createTopic creates a topic of its own for one spec.
func createTopic(t ginkgoT, topic string) {
	t.Helper()
	admin, err := kafka.NewAdminClient(&kafka.ConfigMap{"bootstrap.servers": kafkaBrokers()[0]})
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	results, err := admin.CreateTopics(ctx, []kafka.TopicSpecification{{Topic: topic, NumPartitions: 1, ReplicationFactor: 1}})
	if err != nil {
		t.Fatal(err)
	}
	if results[0].Error.Code() != kafka.ErrNoError {
		t.Fatal(results[0].Error)
	}
}

// produce writes one message, with value as its bytes, and waits for the broker to acknowledge it.
func produce(topic string, value []byte) {
	producer, err := kafka.NewProducer(&kafka.ConfigMap{"bootstrap.servers": kafkaBrokers()[0], "acks": "all"})
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
	defer producer.Close()
	delivery := make(chan kafka.Event, 1)
	gomega.Expect(producer.Produce(&kafka.Message{TopicPartition: kafka.TopicPartition{Topic: &topic, Partition: kafka.PartitionAny}, Value: value}, delivery)).To(gomega.Succeed())
	sent := (<-delivery).(*kafka.Message)
	gomega.Expect(sent.TopicPartition.Error).NotTo(gomega.HaveOccurred())
}
