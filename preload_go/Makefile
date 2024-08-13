.DEFAULT_GOAL := build

.PHONY: build generate vet test clean fmt

GO_BUILD_OPTIONS ?=
RUST_INSTALL_PATH ?=
C_BUILD_OPTIONS ?=
ARCH ?= `uname -m`
RUST_TOOLCHAIN ?= ${ARCH}-unknown-linux-musl


build: build-go build-c

build-go: install generate test
	CGO_ENABLED=0 go build ${GO_BUILD_OPTIONS} ./cmd/process
	CGO_ENABLED=0 go build ${GO_BUILD_OPTIONS} ./cmd/auto_inject_runc

build-go-linux-x64: generate test
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build ${GO_BUILD_OPTIONS} ./cmd/process
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build ${GO_BUILD_OPTIONS} ./cmd/auto_inject_runc

build-go-linux-arm64: generate test
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build ${GO_BUILD_OPTIONS} ./cmd/process
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build ${GO_BUILD_OPTIONS} ./cmd/auto_inject_runc

build-c: build-rust
	gcc -std=c99 -shared -fPIC -flto -o ./launcher.preload.so ../librouter.c -ldl `pwd`/${RUST_TOOLCHAIN}/release/libdd_hook.a -fvisibility=hidden ${C_BUILD_OPTIONS} \
-Werror -Wall -Wextra -funsigned-char -fno-stack-protector -Wconversion \
-Wno-sign-conversion -Wmissing-format-attribute \
-Wpointer-arith -Wformat-nonliteral -Winit-self \
-Wwrite-strings -Wshadow -Wenum-compare -Wempty-body \
-Wparentheses -Wcast-align -Wstrict-aliasing \
--pedantic-errors -Wno-implicit-function-declaration -static-libgcc

build-rust:
	@echo "Using rust toolchain: ${RUST_TOOLCHAIN}" 
	INSTALL_PATH="${RUST_INSTALL_PATH}" RUSTFLAGS='-C target-feature=+crt-static' cargo build --release --target=${RUST_TOOLCHAIN} --config=../Cargo.toml --target-dir=./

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
