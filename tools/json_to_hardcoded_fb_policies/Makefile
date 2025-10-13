TARGET := ./out/json_to_hardcoded_fb_policies

all: build

clean:
	@rm -rf out

build:
	go build -o $(TARGET) main.go

test:
	go test -v ./...

fmt:
	go fmt ./...