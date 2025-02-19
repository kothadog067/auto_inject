SHELL := /bin/bash

include Makefile.docker

.PHONY: all build build_container fmt_python test 

all: build

build-c:
	$(DOCKER_RUN) make -C src build

build-go:
	$(DOCKER_RUN) make -C preload_go build

build: build_container build-c build-go

shell:
	$(DOCKER_RUN) sh

test:
	$(DOCKER_RUN) make -C preload_go test
	$(DOCKER_RUN) make -C src test

integration_test:
	pytest -vvs -n auto

clean: build_container
	$(DOCKER_RUN) make -C preload_go clean
	$(DOCKER_RUN) make -C src clean

fmt_python:
	ruff format .
	ruff check .

build_container:
ifeq ($(IN_DOCKER),false)
	docker build -t $(DOCKER_IMAGE) -f ./.gitlab/Dockerfile .
endif
