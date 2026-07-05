.PHONY: build test run tidy clean vendor

BINARY := bin/code-agent
GOFLAGS := -mod=vendor

build:
	go build $(GOFLAGS) -o $(BINARY) ./cmd/code-agent

test:
	go test $(GOFLAGS) ./...

run: build
	./$(BINARY)

tidy:
	go mod tidy

vendor:
	go mod vendor

clean:
	rm -rf bin/
