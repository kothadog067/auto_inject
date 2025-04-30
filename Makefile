SHELL := /bin/bash

include Makefile.docker

.PHONY: all build build-container fmt-python test

all: build

build-c:
	$(DOCKER_RUN) make -C src build

build-go:
	$(DOCKER_RUN) make -C preload_go build

build: build-container build-c build-go

shell: build-container
	DOCKER_EXTRA_OPTS=-i; $(DOCKER_RUN_I) sh

docs: build-container
	$(DOCKER_RUN) doxygen

test-c: build-container
	$(DOCKER_RUN) make -C src test

test-go: build-container
	$(DOCKER_RUN) make -C preload_go test

test: test-c test-go

ifeq ($(shell uname -s),Darwin)
PYTEST_TMP_DIR = --basetemp=$(shell pwd)/tmp
endif

integration_test:
	pytest -vvs -n auto $(PYTEST_TMP_DIR) $(ARGS)

clean: build-container
	$(DOCKER_RUN) make -C preload_go clean
	$(DOCKER_RUN) make -C src clean

fmt-python:
	$(DOCKER_RUN) ruff format .
	$(DOCKER_RUN) ruff check .

fmt: build-container
	$(DOCKER_RUN) make -C src fmt
	$(DOCKER_RUN) make -C preload_go fmt

fmt-check-c:
	$(DOCKER_RUN) make -C src fmt-check

fmt-check-go:
	$(DOCKER_RUN) make -C preload_go fmt-check

fmt-check: build-container fmt-check-c fmt-check-go


build-container:
ifeq ($(IN_DOCKER),false)
	docker build -t $(DOCKER_IMAGE) -f ./.gitlab/Dockerfile .
endif
