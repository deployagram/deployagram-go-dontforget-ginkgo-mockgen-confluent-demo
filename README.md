# Deployagram Go Don't Forget Demo (ginkgo, mockgen, confluent-kafka-go)

A Go consumer that reads book suggestions from Kafka with **confluent-kafka-go** (librdkafka, cgo) and emails each one through an `EmailSender` interface. The tests use Ginkgo and Gomega, and a `mockgen` mock of the Emailer. They run against a real Kafka broker and Confluent Schema Registry in Docker.

## Build

```bash
GOWORK=off go build ./...
```

## Run the tests

The confluent client needs librdkafka: `brew install librdkafka` on macOS, or `apt-get install librdkafka-dev` on Linux.

```bash
set -a; source .env; set +a
go test ./test -v
```

## Git history

1. `Add failing Ginkgo tests for Don't Forget (confluent)`
2. `Add the Don't Forget application (confluent); the Ginkgo specs pass`
3. `Instrument the Don't Forget (confluent) tests with Deployagram`: `kafka-confluent` reports each consumed message before the handler runs, and `deployagram-go/ginkgo` marks each spec's end.

## Known limits

* The Emailer is a `mockgen` mock, so its calls are not recorded as HTTP traffic.
* The `deployagram-go` packages are pinned to their published versions, so this repository can be checked out alone.

## License Files

You will need to obtain a license to be able to use Deployagram. This can be done through the deployagram.com site.
