.PHONY: build generate vet test clean fmt

GO_BUILD_OPTIONS ?= '-ldflags=-X 'github.com/datadog/preload_go.BaseApmPath=$(INSTALL_PATH)' -X 'github.com/datadog/preload_go.InjectorVersion=$(INJECTOR_VERSION)''
PROCESS_NAME := process
RUNC_INJECT_NAME := auto_inject_runc
GO_ARTIFACTS = $(PROCESS_NAME) $(RUNC_INJECT_NAME)

build: install generate test
	@echo "Output directory: $(OUT_DIR)\nGO_BUILD_OPTIONS: '$(GO_BUILD_OPTIONS)'\nINJECTOR_VERSION: $(INJECTOR_VERSION)"
	CGO_ENABLED=0 go build $(GO_BUILD_OPTIONS) ./cmd/$(PROCESS_NAME)
	CGO_ENABLED=0 go build $(GO_BUILD_OPTIONS) ./cmd/$(RUNC_INJECT_NAME)
ifneq (${OUT_DIR},)
	@cp ./${PROCESS_NAME} ../${OUT_DIR}/
	@cp ./${RUNC_INJECT_NAME} ../${OUT_DIR}/
endif

test: generate fmt vet
	go test ./... -cover

test_minio:
	./tests/scripts/start-minio.sh
	go test -tags minio
	./tests/scripts/stop-minio.sh

vet:
	go vet ./...
	staticcheck ./...

fmt:
	go fmt ./...
	goimports -w -l -local github.com/datadog/preload_go .

clean:
	go clean
	rm -rf $(GO_ARTIFACTS)

generate:
	go generate ./cmd/$(PROCESS_NAME)

install:
	go install golang.org/x/tools/cmd/goimports@latest
	go install honnef.co/go/tools/cmd/staticcheck@latest

deny_list:
	go run cmd/deny_builder/deny_list/main.go -file cmd/deny_builder/deny_list/deny.txt

fmt_python:
	ruff format ./..
	ruff check ./..