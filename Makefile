SHELL := /bin/bash
STRIPPED ?=

include Makefile.docker

.PHONY: all build build-container fmt-python test update build-oci-package install
	
all: build

# Allow passing the process path at build time, useful for development
PROCESS_PATH ?=

INJECT_VERSION ?= unknown

build-c:
	$(DOCKER_RUN) make -C src build PROCESS_PATH=$(PROCESS_PATH) INJECT_VERSION=$(INJECT_VERSION) $(if $(INSTALL_PATH),INSTALL_PATH=$(INSTALL_PATH),)

build-go:
	$(DOCKER_RUN) make -C preload_go build INJECT_VERSION=$(INJECT_VERSION)

build-forwarder:
	$(DOCKER_RUN) make -C preload_go build-forwarder

build: build-container build-c build-go

generate-go:
	$(DOCKER_RUN) make -C preload_go generate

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
	pytest -vvs --durations=0 --maxfail=1 -n auto $(PYTEST_TMP_DIR) $(ARGS) --ignore=test/windows

clean: build-container
	$(DOCKER_RUN) make -C preload_go clean
	$(DOCKER_RUN) make -C src clean

fmt-python:
	$(DOCKER_RUN) ruff format .
	$(DOCKER_RUN) ruff check --fix .

fmt-c:
	$(DOCKER_RUN) make -C src fmt

fmt-go:
	$(DOCKER_RUN) make -C preload_go fmt

fmt: build-container fmt-python fmt-c fmt-go

fmt-check-c:
	$(DOCKER_RUN) make -C src fmt-check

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

INSTALL_DIR ?= ./tmp
INSTALL_PATH ?=
ARCH ?= $(shell uname -m | sed 's/x86_64/amd64/g' | sed 's/aarch64/arm64/g')
GENERATE_LOCAL_VERSION = bash .gitlab/patch_dev_version.sh local "$$(date +%Y%m%d%H%M%S)" "$$(git rev-parse --abbrev-ref HEAD)" "$$(git rev-parse HEAD)"

# Effective install path: use explicit INSTALL_PATH if set, otherwise absolute path of INSTALL_DIR
_EFFECTIVE_INSTALL_PATH = $(or $(INSTALL_PATH),$(abspath $(INSTALL_DIR)))

install:
	$(MAKE) build INJECT_VERSION=$(INJECT_VERSION) INSTALL_PATH=$(_EFFECTIVE_INSTALL_PATH)
	@echo "Installing files to $(INSTALL_DIR)"
	mkdir -p $(INSTALL_DIR)/inject
	cp preload_go/bin/process $(INSTALL_DIR)/inject/
	cp preload_go/bin/auto_inject_runc $(INSTALL_DIR)/inject/
	cp src/launcher.preload.so $(INSTALL_DIR)/inject/
	printf '%s' "$(INJECT_VERSION)" > $(INSTALL_DIR)/version
	@echo "Installation complete: $(INSTALL_DIR)/inject"

build-oci-package:
	@echo "Generating version..."
	$(GENERATE_LOCAL_VERSION)
	$(MAKE) install INSTALL_DIR=packaging/install/$(ARCH)/ INJECT_VERSION=$$(cat version) INSTALL_PATH=/opt/datadog-packages/datadog-apm-inject/$$(cat version)
	@version=$$(cat packaging/install/$(ARCH)/version) && \
	echo "Building OCI package (version: $$version)..." && \
	$(DOCKER_RUN) bash -c "cd packaging && INSTALL_DIR=/work/packaging/install/$(ARCH)/ VERSION=$$version bash build-oci-package-local.sh"

update:
	$(DOCKER_RUN) make -C preload_go update
