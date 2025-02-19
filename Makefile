SHELL := /bin/bash

IN_DOCKER := $(shell if [ -f /.dockerenv ]; then echo "true"; \
                     elif grep -q docker /proc/1/cgroup 2>/dev/null; then echo "true"; \
                     else echo "false"; fi)

# you can override these (these should also be moved to a seperate file)
DOCKER_PLATFORM	  := $(shell uname -m | sed "s/x86_64/amd64/g" | sed "s/aarch64/arm64/g")
DOCKER_TAG		  := 1
DOCKER_IMAGE      := injector-build-container:$(DOCKER_TAG)
DOCKER_CONTAINER  := run --rm -it --platform $(DOCKER_PLATFORM)
DOCKER_WORKDIR    := -v $(CURDIR):/work -w /work
DOCKER_EXTRA_OPTS := 

ifeq ($(IN_DOCKER),false)
DOCKER_RUN        := docker $(DOCKER_CONTAINER) $(DOCKER_WORKDIR) $(DOCKER_EXTRA_OPTS) $(DOCKER_IMAGE)
else
DOCKER_RUN		  := ""
endif

.PHONY: fmt_python test check_docker

check_docker:
ifeq ($(IN_DOCKER), true)
	@echo "Running inside a Docker container"
else
	@echo "Not running inside a Docker container"
endif

build: check_docker build-container
	$(DOCKER_RUN) make -C preload_go build
	$(DOCKER_RUN) make -C src build

shell:
	$(DOCKER_RUN) sh

test:
	$(DOCKER_RUN) make -C preload_go test
	$(DOCKER_RUN) make -C src test

integration_test:
	pytest -vvs -n auto

clean:
	$(DOCKER_RUN) make -C preload_go clean
	$(DOCKER_RUN) make -C src clean

fmt_python:
	$(DOCKER_RUN) ruff format .
	$(DOCKER_RUN) ruff check .

build-container:
	docker build -t $(DOCKER_IMAGE) -f ./.gitlab/Dockerfile .
