.DEFAULT_GOAL := build

.PHONY: build generate vet test clean fmt

build: generate test test_minio
	gcc -std=c99 -o launcher.preload.so -shared ../preload_go_c/preload.c -Wall -Wfatal-errors -fPIC -g -ldl -luuid
	go build -o process

test: generate fmt vet
	go test ./... -cover

test_minio:
	./tests/scripts/start-minio.sh
	go test -tags minio
	./tests/scripts/stop-minio.sh

vet:
	go vet ./...

fmt:
	go fmt ./...

clean:
	go clean

generate:
	go generate ./...
