.DEFAULT_GOAL := build

.PHONY: build generate vet test clean fmt

GO_BUILD_OPTIONS ?= -ldflags="-s -w"
RUST_INSTALL_PATH ?=
C_BUILD_OPTIONS ?=
ARCH := $(shell uname -m | sed -e 's/aarch64/arm64/' -e 's/x86_64/amd64/')
UPX_OPTIONS ?= --lzma --best

build: build-go build-rust build-c

build-go: install generate test
	CGO_ENABLED=0 go build ${GO_BUILD_OPTIONS} ./cmd/process
	CGO_ENABLED=0 go build ${GO_BUILD_OPTIONS} ./cmd/auto_inject_runc
	./upx-4.2.4-${ARCH}_linux/upx ${UPX_OPTIONS} ./process
	./upx-4.2.4-${ARCH}_linux/upx ${UPX_OPTIONS} ./auto_inject_runc

build-go-linux-x64: generate test
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build ${GO_BUILD_OPTIONS} ./cmd/process
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build ${GO_BUILD_OPTIONS} ./cmd/auto_inject_runc
	./upx-4.2.4-amd64_linux/upx ${UPX_OPTIONS} ./process
	./upx-4.2.4-amd64_linux/upx ${UPX_OPTIONS} ./auto_inject_runc

build-go-linux-arm64: generate test
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build ${GO_BUILD_OPTIONS} ./cmd/process
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build ${GO_BUILD_OPTIONS} ./cmd/auto_inject_runc
	./upx-4.2.4-arm64_linux/upx ${UPX_OPTIONS} ./process
	./upx-4.2.4-arm64_linux/upx ${UPX_OPTIONS} ./auto_inject_runc

build-c: 
	gcc -std=c99 -shared -fPIC -o ./launcher.preload.so ../librouter.c -ldl -fvisibility=hidden ${C_BUILD_OPTIONS} \
-Werror -Wall -Wextra -funsigned-char -fwrapv -Wconversion \
-Wno-sign-conversion -Wmissing-format-attribute \
-Wpointer-arith -Wformat-nonliteral -Winit-self \
-Wwrite-strings -Wshadow -Wenum-compare -Wempty-body \
-Wparentheses -Wcast-align -Wstrict-aliasing \
--pedantic-errors -Wno-implicit-function-declaration

build-rust:
	INSTALL_PATH="${RUST_INSTALL_PATH}" cargo build --release --manifest-path=../Cargo.toml
	cp ../target/release/libdd_hook.so ./glibc-launcher.preload.so

build-rust-musl:
	RUSTFLAGS="-C target-feature=-crt-static" INSTALL_PATH="${RUST_INSTALL_PATH}" cargo build --release --manifest-path=../Cargo.toml
	cp ../target/release/libdd_hook.so ./musl-launcher.preload.so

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
	rm ./process
	rm ./auto_inject_runc
	rm -r upx-4.2.4*

generate:
	go generate ./cmd/process

install:
	go install golang.org/x/tools/cmd/goimports@latest
	curl -OL https://github.com/upx/upx/releases/download/v4.2.4/upx-4.2.4-amd64_linux.tar.xz
	tar -xvf upx-4.2.4-amd64_linux.tar.xz && rm upx-4.2.4-amd64_linux.tar.xz
	curl -OL https://github.com/upx/upx/releases/download/v4.2.4/upx-4.2.4-arm64_linux.tar.xz
	tar -xvf upx-4.2.4-arm64_linux.tar.xz && rm upx-4.2.4-arm64_linux.tar.xz

deny_list:
	go run cmd/deny_builder/deny_list/main.go -file cmd/deny_builder/deny_list/deny.txt
