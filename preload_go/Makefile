.DEFAULT_GOAL := build

INJECT_VERSION ?= unknown
INSTALL_PATH := $(if $(INSTALL_PATH),$(INSTALL_PATH),"/opt/datadog-packages/datadog-apm-inject/$(INJECT_VERSION)")
GO_BUILD_OPTIONS := -ldflags="-X 'github.com/datadog/preload_go.BaseApmPath=$(INSTALL_PATH)' -X 'github.com/datadog/preload_go/telemetry.InjectorVersion=$(INJECT_VERSION)'"

.PHONY: build generate vet test clean fmt

build:
	CGO_ENABLED=0 go build $(GO_BUILD_OPTIONS) ./cmd/process
	CGO_ENABLED=0 go build $(GO_BUILD_OPTIONS) ./cmd/auto_inject_runc

test:
	go test ./... -cover

vet:
	go vet ./...
	staticcheck ./...

fmt:
	go fmt ./...
	goimports -w -l -local github.com/datadog/preload_go .

clean:
	go clean
	rm -rf process auto_inject_runc

generate:
	go generate ./...
	make fmt

install:
	go install golang.org/x/tools/cmd/goimports@latest
	go install honnef.co/go/tools/cmd/staticcheck@latest
	go install github.com/matryer/moq@latest
