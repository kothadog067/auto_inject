TEST_VERBOSITY ?= vv
TEST_DEFAULT_VERBOSITY=$(if $(TEST_VERBOSITY),-$(TEST_VERBOSITY),)
PYTEST_ENVARS?=INJECTOR_VERSION=$(shell cat ./version)
PYTEST_CMDLINE_ARGS?=-s

#  -k test_injection
TESTS_TO_RUN=$(addprefix -k ,$(TESTS))

# Verify dependencies:
DOCKER_INSTALLED=$(shell command -v docker)
ifndef DOCKER_INSTALLED
	@echo "Could not find docker, exiting."
	@exit 1
endif

PYTHON_BIN = python3
PYTHON_MAJOR_MIN = 3
PYTHON_MINOR_MIN = 11
PYTHON_VERSION_MIN = ${PYTHON_MAJOR_MIN},${PYTHON_MINOR_MIN}

# some default set to run if nothing is set
TESTS ?= test_injection
TESTS_PREFIXED = $(addprefix -k ,$(TESTS))

.PHONY : .venv .venv/touchfile

verify-dependencies:
ifeq (, $(shell command -v $(PYTHON_BIN) ))
  $(warning "$(PYTHON_BIN) not found in $(PATH)")
endif

define PYTHON_VERSION_TEST
import sys;
if sys.version_info >= (${PYTHON_MAJOR_MIN},${PYTHON_MINOR_MIN}):
	print(sys.version_info[0],sys.version_info[1] )
endef
PYTHON_VERSION=$(shell $(PYTHON_BIN) -c '$(PYTHON_VERSION_TEST)' )

ifeq ($(PYTHON_VERSION),)
  $(warning "Need python $(PYTHON_VERSION)>= $(PYTHON_VERSION_MIN)")
endif

.venv: verify-dependencies .venv/touchfile
	. .venv/bin/activate

requirements.txt:
	. .venv/bin/activate && pip install -Ur requirements.txt
	make fmt_python-go

.venv/touchfile: requirements.txt
	test -d .venv || python3 -m venv .venv
	touch .venv/touchfile

clean:
	rm -rf .venv

test-all: build .venv
	$(PYTEST_ENVARS) pytest -v -n auto $(PYTEST_CMDLINE_ARGS)

test: build .venv
	$(PYTEST_ENVARS) pytest $(TEST_VERBOSITY) $(TESTS_TO_RUN) $(PYTEST_CMDLINE_ARGS)