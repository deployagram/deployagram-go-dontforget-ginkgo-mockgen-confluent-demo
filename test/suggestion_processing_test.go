package dontforget_test

import (
	"context"
	deployagramgomock "github.com/deployagram/deployagram-go/gomock"
	"github.com/deployagram/deployagram-go/gotest"
	"os"
	"time"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/deployagram/deployagram-go-dontforget-ginkgo-mockgen-confluent-demo/dontforget"
	"github.com/deployagram/deployagram-go-dontforget-ginkgo-mockgen-confluent-demo/internal/registry"
	"github.com/deployagram/deployagram-go-dontforget-ginkgo-mockgen-confluent-demo/mocks"
	deployagramginkgo "github.com/deployagram/deployagram-go/ginkgo"
	kafkaconfluent "github.com/deployagram/deployagram-go/kafka-confluent"
	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
	"go.uber.org/mock/gomock"
)

var _ = ginkgo.Describe("SuggestionProcessingTest", func() {
	var (
		emailer  *mocks.MockEmailSender
		emailed  chan dontforget.EmailRequest
		topic    string
		schemaID int
	)

	ginkgo.BeforeEach(func() {
		topic = uniqueTopic(ginkgo.GinkgoT())
		schemaID = registerSchema(ginkgo.GinkgoT(), topic)
		emailed = make(chan dontforget.EmailRequest, 1)
		emailer = givenEmailerExpectingOneEmail(ginkgo.GinkgoT(), emailed)
		startApplication(topic, emailer)
	})

	deployagramginkgo.Instrument(deployagramginkgo.Config{Name: "SuggestionProcessingTest"})

	ginkgo.It("messageIsProcessed", func() {
		whenMessageArrivesOnKafka(topic, schemaID)

		thenEmailerIsCalled(emailed)
	})
})

var _ = ginkgo.Describe("Suggestion email", func() {
	ginkgo.It("usesOnlyTheSurnamesOfTheAuthors", func() {
		suggestion := givenSuggestion()

		email := whenEmailIsBuilt(suggestion)

		thenTheEmailIs(email, expectedEmail)
	})
})

func givenSuggestion() dontforget.SuggestionMessage {
	return sampleSuggestion
}

func whenEmailIsBuilt(message dontforget.SuggestionMessage) dontforget.EmailRequest {
	return dontforget.EmailFor(message)
}

func thenTheEmailIs(actual, expected dontforget.EmailRequest) {
	gomega.Expect(actual).To(gomega.Equal(expected))
}

func givenEmailerExpectingOneEmail(t ginkgoT, emailed chan<- dontforget.EmailRequest) *mocks.MockEmailSender {
	recorder := deployagramgomock.NewRecorder(gotest.Environment().Logger, "DontForget")
	emailer := mocks.NewMockEmailSender(gomock.NewController(t))
	emailer.EXPECT().SendEmail(gomock.Any(), expectedEmail).Times(1).DoAndReturn(
		func(_ context.Context, email dontforget.EmailRequest) error {
			return recorder.Record(emailerCallee, "POST", email, func() error {
				emailed <- email
				return nil
			})
		})
	return emailer
}

func startApplication(topic string, emailer dontforget.EmailSender) {
	app, err := dontforget.Start(context.Background(), dontforget.Config{
		Brokers:  kafkaBrokers(),
		Topic:    topic,
		Group:    consumerGroup,
		Registry: schemaRegistry(),
		Mailer:   emailer,
		WrapConsumer: func(c *kafka.Consumer) dontforget.MessageReader {
			return kafkaconfluent.NewConsumer(c, gotest.Environment().Logger, "DontForget")
		},
	})
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
	ginkgo.DeferCleanup(app.Stop)
}

func whenMessageArrivesOnKafka(topic string, schemaID int) {
	value, err := schemaRegistry().Encode(context.Background(), schemaID, sampleSuggestion)
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
	produce(topic, value)
}

func thenEmailerIsCalled(emailed <-chan dontforget.EmailRequest) {
	gomega.Eventually(emailed, 20*time.Second).Should(gomega.Receive(gomega.Equal(expectedEmail)))
}

func uniqueTopic(t ginkgoT) string {
	topic := topicBase
	createTopic(t, topic)
	return topic
}

func registerSchema(t ginkgoT, topic string) int {
	schema, err := os.ReadFile("resources/dont_forget_message.avsc")
	if err != nil {
		t.Fatal(err)
	}
	id, err := schemaRegistry().Register(context.Background(), topic+"-value", string(schema))
	if err != nil {
		t.Fatal(err)
	}
	return id
}

var _ = registry.New

// emailerCallee is the Emailer as DontForget calls it. The Emailer belongs to another organisation, so its name is
// namespaced.
var emailerCallee = deployagramgomock.Callee{Name: "ORG_ctm_01m2zttafctbr81r36aem7z8qw:Emailer", Endpoint: "Emailer/email"}
