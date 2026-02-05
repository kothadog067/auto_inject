.DEFAULT_GOAL := build

INJECT_VERSION ?= unknown
INSTALL_PATH := $(if $(INSTALL_PATH),$(INSTALL_PATH),"/opt/datadog-packages/datadog-apm-inject/$(INJECT_VERSION)")
STRIPPED ?=
EXTRA_GO_LDFLAGS := $(if $(STRIPPED), -s -w,)
GO_BUILD_OPTIONS := -ldflags=" -X 'github.com/datadog/preload_go/common.BaseApmPath=$(INSTALL_PATH)' -X 'github.com/datadog/preload_go/version.InjectorVersion=$(INJECT_VERSION)'$(EXTRA_GO_LDFLAGS)"

.PHONY: build generate vet test clean fmt fmt-check install update

build: generate build-forwarder
	mkdir -p bin
	CGO_ENABLED=0 go build $(GO_BUILD_OPTIONS) -o bin/process ./cmd/process
	CGO_ENABLED=0 go build $(GO_BUILD_OPTIONS) -o bin/auto_inject_runc ./cmd/auto_inject_runc
	CGO_ENABLED=0 go build $(GO_BUILD_OPTIONS) -o bin/ssi-starter ./cmd/ssi-starter

build-forwarder:
	mkdir -p bin
	CGO_ENABLED=0 go build $(GO_BUILD_OPTIONS) -o bin/telemetry_forwarder$(EXE_SUFFIX) ./cmd/telemetry_forwarder

test:
	go test ./... -cover

vet:
	go vet ./...
	staticcheck ./...

fmt:
	go fmt ./...
	goimports -w -l -local github.com/datadog/preload_go .

fmt-check:
	@files=$$(gofmt -l .); \
	if [ -z "$$files" ]; then \
		echo "Format check passed"; \
	else \
		echo "Format check failed"; \
		exit 1; \
	fi

clean:
	go clean
	rm -rf bin

generate:
	go generate ./...
	make fmt

install:
	go install golang.org/x/tools/cmd/goimports@latest
	go install honnef.co/go/tools/cmd/staticcheck@latest
	go install github.com/matryer/moq@latest

update:
	go get -u ./...
	go mod tidy
