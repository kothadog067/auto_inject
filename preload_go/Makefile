.DEFAULT_GOAL := build

.PHONY: build generate vet test clean fmt

build: build-go build-c build-rust 

build-go: install generate test
	./make.sh build_go

build-go-linux-x64: install generate test
	GOOS=linux GOARCH=amd64 ./make.sh build_go

build-go-linux-arm64: install generate test
	GOOS=linux GOARCH=arm64 ./make.sh build_go

build-c:
	./make.sh build_c

build-rust:
	./make.sh build_rust
	cp ../target/release/libdd_hook.so ./glibc-launcher.preload.so

build-rust-musl:
	RUSTFLAGS="-C target-feature=-crt-static" ./make.sh build_rust
	cp ../target/release/libdd_hook.so ./musl-launcher.preload.so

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

generate:
	go generate ./cmd/process

install:
	go install golang.org/x/tools/cmd/goimports@latest
	go install honnef.co/go/tools/cmd/staticcheck@latest

deny_list:
	go run cmd/deny_builder/deny_list/main.go -file cmd/deny_builder/deny_list/deny.txt
