SHELL := /bin/bash

include Makefile.docker

.PHONY: all build build-container fmt-python test

all: build

build-c:
	$(DOCKER_RUN) make -C src build

build-go:
	$(DOCKER_RUN) make -C preload_go build

build-forwarder:
	$(DOCKER_RUN) make -C preload_go build-forwarder

build-dd-compile-policy:
	$(DOCKER_RUN) make -C policies/dd-compile-policy build

build: build-container build-c build-go build-dd-compile-policy

shell:
	DOCKER_EXTRA_OPTS=-i; $(DOCKER_RUN_I) sh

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
	$(DOCKER_RUN) make -C policies/dd-compile-policy clean

fmt-python:
	$(DOCKER_RUN) ruff format .
	$(DOCKER_RUN) ruff check --fix .

fmt: build-container fmt-python
	$(DOCKER_RUN) make -C src fmt
	$(DOCKER_RUN) make -C preload_go fmt
	$(DOCKER_RUN) make -C policies/dd-compile-policy fmt

fmt-check-c:
	$(DOCKER_RUN) make -C src fmt-check
	$(DOCKER_RUN) make -C policies/dd-compile-policy fmt-check

fmt-check-go:
	$(DOCKER_RUN) make -C preload_go fmt-check
	
fmt-check-python:
	$(DOCKER_RUN) ruff format --check .
	$(DOCKER_RUN) ruff check .

fmt-check: build-container fmt-check-c fmt-check-go fmt-check-python

release-notes:
# get the editor used for git commits 
	@read -p "Enter a short description for the release notes: " desc; \
	if [ $${#desc} -lt 1 ]; then \
		echo "Release notes short description can't be empty. Exiting."; \
		exit 1; \
	fi; \
	file_path=$$(reno new "$$desc" | awk -F' ' '/Created new notes file in/ {print $$NF}'); \
	$$(`git config core.editor` $$file_path) && \
	echo "Generated release notesddd file: $$file_path";

build-container:
ifeq ($(IN_DOCKER),false)
	docker build -t $(DOCKER_IMAGE) -f ./.gitlab/Dockerfile .
endif
