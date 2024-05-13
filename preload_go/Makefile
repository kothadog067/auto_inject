.DEFAULT_GOAL := build

.PHONY: build generate vet test clean fmt

GO_BUILD_OPTIONS ?=
C_BUILD_OPTIONS ?=
RUST_INSTALL_PATH ?=
RUST_MUSL_ARCH := $(shell rustc --version --verbose | grep host | awk '{print $$2;}' | sed -e 's/gnu/musl/g')

build: build-go
	gcc -std=c99 -fPIC -o launcher.preload.so -shared ../preload_go_c/preload.c -Wall -Wfatal-errors -g -ldl ${C_BUILD_OPTIONS}
	musl-gcc -std=c99 -fPIC -o musl-launcher.preload.so -shared ../preload_go_c/preload.c -Wall -Wfatal-errors -g -ldl ${C_BUILD_OPTIONS}

# If the cp fails it's likely because you're not building from Linux and it generates another
# format like dylib or dll.
build-rust: build-go
	INSTALL_PATH="${RUST_INSTALL_PATH}" cargo build --release --manifest-path=../Cargo.toml
	cp ../target/release/libdd_hook.so ./launcher.preload.so 

	rustup target add ${RUST_MUSL_ARCH}
	RUSTFLAGS="-C target-feature=-crt-static" INSTALL_PATH="${RUST_INSTALL_PATH}" cargo build --release --manifest-path=../Cargo.toml --target=${RUST_MUSL_ARCH}
	cp ../target/${RUST_MUSL_ARCH}/release/libdd_hook.so ./musl-launcher.preload.so

build-go: install generate test
	CGO_ENABLED=0 go build ${GO_BUILD_OPTIONS} ./cmd/process
	CGO_ENABLED=0 go build ${GO_BUILD_OPTIONS} ./cmd/auto_inject_runc

build-go-linux-x64: generate test
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build ${GO_BUILD_OPTIONS} ./cmd/process
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build ${GO_BUILD_OPTIONS} ./cmd/auto_inject_runc

build-go-linux-arm64: generate test
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build ${GO_BUILD_OPTIONS} ./cmd/process
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build ${GO_BUILD_OPTIONS} ./cmd/auto_inject_runc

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
