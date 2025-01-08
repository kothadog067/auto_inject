RED="\033[0;31m"
GREEN="\033[0;32m"
NC="\033[0m" # No Color

SO_FILENAME := launcher.preload.so
INJECT_VERSION ?= unknown
INSTALL_PATH := $(if $(INSTALL_PATH),$(INSTALL_PATH),"/opt/datadog-packages/datadog-apm-inject/$(INJECT_VERSION)")
C_BUILD_OPTIONS := $(if $(C_BUILD_OPTIONS), $(C_BUILD_OPTIONS) , "-DINSTALL_PATH=\"$(INSTALL_PATH)\"")

INCLUDE_PATH := $(shell pwd)/include/
UNAME_S := $(shell uname -s)

CFLAGS = \
	-std=c99 \
	-fPIC \
	-fvisibility=hidden \
	-pedantic-errors \
	-Werror -Wall -Wextra \
	-fstrict-aliasing \
	-funsigned-char \
	-fwrapv \
	-fno-stack-protector \
	-Wconversion \
	-Wcast-align \
	-Wno-sign-conversion \
	-Wmissing-format-attribute \
	-Wpointer-arith \
	-Wformat-nonliteral \
	-Winit-self \
	-Wwrite-strings \
	-Wshadow \
	-Wparentheses \
	-I$(INCLUDE_PATH)

ifeq ($(UNAME_S),Darwin)
CFLAGS += -undefined dynamic_lookup
endif

TESTS_SRC = $(wildcard ./tests/*.c)
TEST_BIN = ./tests/test_bin

DEPFILES = $(shell find ./deps -type f)

SRC = ./libinject.c ./telemetry.pb-c.c
LIB_DEPS=deps/libprotobuf-c.a
LIB_SRC = $(filter-out  $(TESTS_SRC) $(SRC) $(TELEMETRY_FILE) $(DEPFILES),$(shell find . -type f -name '*.c'))

.PHONY: diagnostics all build test list-tests fmt

all: diagnostics test build

$(TEST_BIN): $(TESTS_SRC) $(LIB_SRC)
	@echo "[i] compiling tests into $@"
	@gcc -o $@ -I ./deps/include $^ $(CFLAGS) $(C_BUILD_OPTIONS)

test: $(TEST_BIN)
	@echo "Running tests"
ifneq ($(TEST_FILTER),)
	@./$< --filter=$(TEST_FILTER)
else
	@./$<
endif

list-tests: $(TEST_BIN)
	@echo "Listing tests"
	@./$< --list-tests

diagnostics:
	@echo "[i] INJECT_VERSION: $(INJECT_VERSION)"
	@echo "[i] INSTALL_PATH: $(INSTALL_PATH)"
	@echo "[i] C_BUILD_OPTIONS: $(C_BUILD_OPTIONS)"

deps/libprotobuf-c.a:
	make -C deps

telemetry.pb-c.c: deps/libprotobuf-c.a
	PATH="${PATH}:${PWD}/deps/protobuf-c-1.5.0/protoc-c" protoc --c_out=. telemetry.proto


build: $(LIB_SRC) $(SRC) $(LIB_DEPS)
	@echo ""
	@echo -n "[i] compiling into $(SO_FILENAME): "
	gcc -shared -o $(SO_FILENAME) -I ./deps/include $^ $(CFLAGS) $(C_BUILD_OPTIONS)
	@echo ${GREEN}DONE$(NC)
ifneq ($(OUT_DIR),)
	@mkdir -p $(OUT_DIR)
	@mv ./$(SO_FILENAME) $(OUT_DIR)/
	@echo $(GREEN)[i] Overriding output directory to: $(OUT_DIR)/$(SO_FILENAME)$(NC)
endif

clean:
	-@rm -rf ./$(SO_FILENAME)
	-@rm -rf $(TEST_BIN)
	-@rm telemetry.pb-c.*
	-@make -C deps clean
	@echo [i] done cleaning

install:
	@echo "nothing to install for C"

fmt:
	@clang-format -i ./**/*.c ./**/*.h
