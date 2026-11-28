module github.com/deployagram/deployagram-go-dontforget-ginkgo-mockgen-confluent-demo

go 1.26.10

require (
	github.com/confluentinc/confluent-kafka-go/v2 v2.16.1
	github.com/deployagram/deployagram-go/kafka-stack v0.0.0
	github.com/hamba/avro/v2 v2.31.0
	github.com/onsi/ginkgo/v2 v2.34.0
	github.com/onsi/gomega v1.44.0
	go.uber.org/mock v0.6.0
)

require (
	github.com/Masterminds/semver/v3 v3.4.0 // indirect
	github.com/deployagram/deployagram-go/api v0.0.0 // indirect
	github.com/deployagram/deployagram-go/environment v0.0.0 // indirect
	github.com/deployagram/deployagram-go/logger-client v0.0.0 // indirect
	github.com/go-logr/logr v1.4.3 // indirect
	github.com/go-task/slim-sprig/v3 v3.0.0 // indirect
	github.com/go-viper/mapstructure/v2 v2.5.0 // indirect
	github.com/google/go-cmp v0.7.0 // indirect
	github.com/google/pprof v0.0.0-20260402051712-545e8a4df936 // indirect
	github.com/json-iterator/go v1.1.12 // indirect
	github.com/modern-go/concurrent v0.0.0-20180306012644-bacd9c7ef1dd // indirect
	github.com/modern-go/reflect2 v1.0.2 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
	golang.org/x/mod v0.38.0 // indirect
	golang.org/x/net v0.57.0 // indirect
	golang.org/x/sync v0.22.0 // indirect
	golang.org/x/sys v0.47.0 // indirect
	golang.org/x/text v0.41.0 // indirect
	golang.org/x/tools v0.48.0 // indirect
)

// Until the packages are published, each is built from the local library.
replace (
	github.com/deployagram/deployagram-go/api => ../../../LANGUAGES/go/deployagram-go/api
	github.com/deployagram/deployagram-go/core => ../../../LANGUAGES/go/deployagram-go/core
	github.com/deployagram/deployagram-go/environment => ../../../LANGUAGES/go/deployagram-go/environment
	github.com/deployagram/deployagram-go/ginkgo => ../../../LANGUAGES/go/deployagram-go/ginkgo
	github.com/deployagram/deployagram-go/gock => ../../../LANGUAGES/go/deployagram-go/gock
	github.com/deployagram/deployagram-go/godog => ../../../LANGUAGES/go/deployagram-go/godog
	github.com/deployagram/deployagram-go/gotest => ../../../LANGUAGES/go/deployagram-go/gotest
	github.com/deployagram/deployagram-go/httpmock => ../../../LANGUAGES/go/deployagram-go/httpmock
	github.com/deployagram/deployagram-go/kafka-confluent => ../../../LANGUAGES/go/deployagram-go/kafka-confluent
	github.com/deployagram/deployagram-go/kafka-franzgo => ../../../LANGUAGES/go/deployagram-go/kafka-franzgo
	github.com/deployagram/deployagram-go/kafka-kafkago => ../../../LANGUAGES/go/deployagram-go/kafka-kafkago
	github.com/deployagram/deployagram-go/kafka-sarama => ../../../LANGUAGES/go/deployagram-go/kafka-sarama
	github.com/deployagram/deployagram-go/kafka-stack => ../../../LANGUAGES/go/deployagram-go/kafka-stack
	github.com/deployagram/deployagram-go/logger-client => ../../../LANGUAGES/go/deployagram-go/logger-client
)
