.PHONY: fmt_python test

build:
	make -C preload_go build
	make -C src build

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
