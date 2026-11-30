.PHONY: build test vet fmt check cover docker clean

build:
	go build -trimpath -o bin/harness ./cmd/harness

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -l .

check: vet fmt test

cover:
	go test ./... -coverprofile=/tmp/agent-harness.cover
	go tool cover -func=/tmp/agent-harness.cover | tail -1

docker:
	docker build -t agent-harness:local .

clean:
	rm -rf bin
