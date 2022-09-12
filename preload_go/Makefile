.DEFAULT_GOAL := build

.PHONY: build vet test clean fmt

build: test
	gcc -std=c99 -o launcher.preload.so -shared preload.c -Wall -Wfatal-errors -fPIC -g -ldl
	go build -o process

test: fmt vet
	go test ./... -cover

vet:
	go vet ./...

fmt:
	go fmt ./...

clean:
	go clean
	rm launcher.preload.so
