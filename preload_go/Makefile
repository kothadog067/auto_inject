.DEFAULT_GOAL := build

INJECT_VERSION ?= unknown
INSTALL_PATH := $(if $(INSTALL_PATH),$(INSTALL_PATH),"/opt/datadog-packages/datadog-apm-inject/$(INJECT_VERSION)")
GO_BUILD_OPTIONS := -ldflags="-X 'github.com/datadog/preload_go.BaseApmPath=$(INSTALL_PATH)' -X 'github.com/datadog/preload_go.InjectorVersion=$(INJECT_VERSION)'"

.PHONY: build generate vet test clean fmt

build: build-go build-c

build-go: install generate test
	CGO_ENABLED=0 go build $(GO_BUILD_OPTIONS) ./cmd/process
	CGO_ENABLED=0 go build $(GO_BUILD_OPTIONS) ./cmd/auto_inject_runc

build-go-linux-x64: install generate test
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build $(GO_BUILD_OPTIONS) ./cmd/process
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build $(GO_BUILD_OPTIONS) ./cmd/auto_inject_runc

build-go-linux-arm64: install generate test
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build $(GO_BUILD_OPTIONS) ./cmd/process
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build $(GO_BUILD_OPTIONS) ./cmd/auto_inject_runc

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
	rm -rf process auto_inject_runc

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
