package dontforget

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/deployagram/deployagram-go-dontforget-ginkgo-mockgen-confluent-demo/internal/registry"
)

// MessageReader reads Kafka messages. A *kafka.Consumer satisfies it.
type MessageReader interface {
	ReadMessage(timeout time.Duration) (*kafka.Message, error)
	Close() error
}

// Config says where the application reads from and where it sends emails.
type Config struct {
	Brokers  []string
	Topic    string
	Group    string
	Registry *registry.Client
	Mailer   EmailSender
	// WrapConsumer, when set, wraps the consumer. A test uses it to add Deployagram's consumer.
	WrapConsumer func(*kafka.Consumer) MessageReader
}

// App is a running consumer.
type App struct {
	reader MessageReader
	cancel context.CancelFunc
	done   chan struct{}
}

// Start joins the consumer group and reads the topic from its first message, so no message is missed.
func Start(ctx context.Context, cfg Config) (*App, error) {
	raw, err := kafka.NewConsumer(&kafka.ConfigMap{
		"bootstrap.servers":  strings.Join(cfg.Brokers, ","),
		"group.id":           cfg.Group,
		"auto.offset.reset":  "earliest",
		"enable.auto.commit": true,
	})
	if err != nil {
		return nil, err
	}
	if err := raw.Subscribe(cfg.Topic, nil); err != nil {
		_ = raw.Close()
		return nil, err
	}
	var reader MessageReader = raw
	if cfg.WrapConsumer != nil {
		reader = cfg.WrapConsumer(raw)
	}
	loopCtx, cancel := context.WithCancel(ctx)
	app := &App{reader: reader, cancel: cancel, done: make(chan struct{})}
	go app.run(loopCtx, cfg)
	return app, nil
}

// Stop ends the loop and closes the consumer, which leaves the group.
func (a *App) Stop() {
	a.cancel()
	<-a.done
	_ = a.reader.Close()
}

func (a *App) run(ctx context.Context, cfg Config) {
	defer close(a.done)
	for ctx.Err() == nil {
		message, err := a.reader.ReadMessage(500 * time.Millisecond)
		if err != nil {
			continue // a timeout, or a transient error the next read recovers from
		}
		if err := handle(ctx, cfg, message); err != nil {
			log.Printf("dontforget: could not process the message at offset %d: %v", message.TopicPartition.Offset, err)
		}
	}
}

// handle decodes one message and emails the suggestion.
func handle(ctx context.Context, cfg Config, message *kafka.Message) error {
	if message.Value == nil {
		return nil
	}
	var suggestion SuggestionMessage
	if err := cfg.Registry.Decode(ctx, message.Value, &suggestion); err != nil {
		return fmt.Errorf("decode: %w", err)
	}
	return cfg.Mailer.SendEmail(ctx, EmailFor(suggestion))
}
