.DEFAULT_GOAL := build

.PHONY: build vet test clean fmt

build: test
	gcc -v -std=c99 -o launcher.preload.so -shared ../preload_go_c/preload.c -Wall -Wfatal-errors -fPIC -g -ldl -luuid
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
