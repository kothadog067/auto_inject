SHELL := /bin/bash

.PHONY: all check_docker build build_container fmt_python test 

all: build


build:
	make -C preload_go build
	make -C src build

shell:
	sh

test:
	make -C preload_go test
	make -C src test

integration_test:
	pytest -vvs -n auto

clean:
	make -C preload_go clean
	make -C src clean

fmt_python:
	ruff format .
	ruff check .
