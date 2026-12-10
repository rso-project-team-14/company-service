SERVICE := company-membership

.PHONY: build test

build:
	go build -o bin/$(SERVICE) ./cmd/$(SERVICE)

test:
	go test ./...
