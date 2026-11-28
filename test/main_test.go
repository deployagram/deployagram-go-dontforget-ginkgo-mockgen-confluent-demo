package dontforget_test

import (
	"context"
	"os"

	"github.com/deployagram/deployagram-go-dontforget-ginkgo-mockgen-confluent-demo/internal/registry"
	"testing"
	kafkastack "github.com/deployagram/deployagram-go/kafka-stack"
)

// brokers and registryURL point at the Kafka stack that TestMain starts for the package.
var (
	brokers     []string
	registryURL string
)

// TestMain starts one Kafka broker and Schema Registry for the package, and stops them after the tests.
func TestMain(m *testing.M) {
	stack, err := kafkastack.Start(context.Background())
	if err != nil {
		os.Stderr.WriteString("could not start Kafka: " + err.Error() + "\n")
		os.Exit(1)
	}
	brokers = []string{stack.Bootstrap}
	registryURL = stack.RegistryURL
	code := m.Run()
	stack.Stop()
	os.Exit(code)
}

func kafkaBrokers() []string {
	return brokers
}

func schemaRegistry() *registry.Client {
	return registry.New(registryURL)
}
