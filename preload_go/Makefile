.DEFAULT_GOAL := build

.PHONY: build generate vet test clean fmt

build: build-go
	gcc -std=c99 -o launcher.preload.so -shared ../preload_go_c/preload.c -Wall -Wfatal-errors -fPIC -g -ldl -luuid

build-go: generate test
	go build ./cmd/process
	go build ./cmd/auto_inject_runc

build-go-linux-x64: generate test
	GOOS=linux GOARCH=amd64 go build ./cmd/process
	GOOS=linux GOARCH=amd64 go build ./cmd/auto_inject_runc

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
	goimports -w -l -local github.com/datadog/preload_go .

clean:
	go clean

generate:
	go generate ./cmd/process

install:
	go install golang.org/x/tools/cmd/goimports@latest

deny_list:
	go run cmd/deny_builder/deny_list/main.go -file cmd/deny_builder/deny_list/deny.txt
