.DEFAULT_GOAL := build

.PHONY: build generate vet test clean fmt

build: build-go build-c

build-go: install generate test
	./make.sh build_go

build-go-linux-x64: install generate test
	GOOS=linux GOARCH=amd64 ./make.sh build_go

build-go-linux-arm64: install generate test
	GOOS=linux GOARCH=arm64 ./make.sh build_go

build-c:
	cd ../src/ && OUT_DIR=$(PWD) make ; cd -

test-c:
	cd ../src/ && OUT_DIR=$(PWD) make tests; cd -

test: generate fmt vet
	go test ./... -cover

vet:
	go vet ./...
	staticcheck ./...

fmt:
	go fmt ./...
	goimports -w -l -local github.com/datadog/preload_go .

clean-go:
	go clean

clean-c:
	cd ../src/ && OUT_DIR=$(PWD) make clean ; cd -

clean: clean-go clean-c

generate:
	go generate ./...
	make fmt

install:
	go install golang.org/x/tools/cmd/goimports@latest
	go install honnef.co/go/tools/cmd/staticcheck@latest
	go install github.com/matryer/moq@latest

fmt_python:
	ruff format ./..
	ruff check ./..
