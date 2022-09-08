.DEFAULT_GOAL := build

.PHONY: build vet test clean fmt

build: test
	go build -buildmode c-shared -o launcher.preload.so

test: fmt vet
	go test ./... -cover

vet:
	go vet ./...

fmt:
	go fmt ./...

clean:
	go clean
