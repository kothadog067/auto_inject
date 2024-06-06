.DEFAULT_GOAL := build

.PHONY: build generate vet test clean fmt

GO_BUILD_OPTIONS ?=
RUST_INSTALL_PATH ?=

build: build-go build-rust

build-go: install generate test
	CGO_ENABLED=0 go build ${GO_BUILD_OPTIONS} ./cmd/process
	CGO_ENABLED=0 go build ${GO_BUILD_OPTIONS} ./cmd/auto_inject_runc

build-go-linux-x64: generate test
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build ${GO_BUILD_OPTIONS} ./cmd/process
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build ${GO_BUILD_OPTIONS} ./cmd/auto_inject_runc

build-go-linux-arm64: generate test
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build ${GO_BUILD_OPTIONS} ./cmd/process
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build ${GO_BUILD_OPTIONS} ./cmd/auto_inject_runc

build-rust:
	RUSTFLAGS="-C target-feature=+crt-static" INSTALL_PATH="${RUST_INSTALL_PATH}" cargo +nightly build --release --manifest-path=../Cargo.toml --target=aarch64-unknown-linux-musl
	gcc -shared -static-libgcc -o ./launcher.preload.so -Wl,--version-script,version.map,--whole-archive,--allow-multiple-definition ../target/aarch64-unknown-linux-musl/release/libdd_hook.a

build-rust-musl:
	INSTALL_PATH="${RUST_INSTALL_PATH}" cargo +nightly build --release --manifest-path=../Cargo.toml
	gcc -shared -static-libgcc -o ./musl-launcher.preload.so -Wl,--version-script,version.map,--whole-archive,--allow-multiple-definition ../target/release/libdd_hook.a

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
