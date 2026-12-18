BINARY ?= pet-yazi
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -ldflags "-X github.com/knqyf263/pet/cmd.version=$(VERSION)"

.PHONY: dep install build vet test test-race

dep:
	go mod download

build:
	go build $(LDFLAGS) -o $(BINARY) .

install:
	go install $(LDFLAGS) .

test:
	go test ./...

test-race:
	go test -race ./...

vet:
	go vet ./...
