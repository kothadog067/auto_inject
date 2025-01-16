RED="\033[0;31m"
GREEN="\033[0;32m"
NC="\033[0m" # No Color

SO_FILENAME := launcher.preload.so
INJECT_VERSION ?= unknown
INSTALL_PATH := $(if $(INSTALL_PATH),$(INSTALL_PATH),"/opt/datadog-packages/datadog-apm-inject/$(INJECT_VERSION)")
C_BUILD_OPTIONS := $(if $(C_BUILD_OPTIONS), $(C_BUILD_OPTIONS) , "-DINSTALL_PATH=\"$(INSTALL_PATH)\"")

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
	-I$(shell pwd)/include/ \
	-I$(shell pwd)/deps/artifacts/usr/include/ \
	-L$(shell pwd)/deps/artifacts/usr/lib/

ifeq ($(UNAME_S),Darwin)
CFLAGS += -undefined dynamic_lookup
endif

DEPFLAGS = -lcurl -lprotobuf-c
DEPFILES = $(shell find ./deps -type f)

TESTS_SRC = $(wildcard ./tests/*.c)
TEST_BIN = ./tests/test_bin

LIB_ENTRYPOINT = ./libinject.c
LIB_SRC = $(filter-out  $(TESTS_SRC) $(LIB_ENTRYPOINT) $(DEPFILES),$(shell find . -type f -name '*.c'))

.PHONY: diagnostics all build test list-tests fmt fmt-check

all: diagnostics test build

$(TEST_BIN): $(TESTS_SRC) $(LIB_SRC)
	@echo "[i] compiling tests into $@"
	@gcc -o $@ $^ $(CFLAGS) $(C_BUILD_OPTIONS)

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

build: $(LIB_SRC) $(LIB_ENTRYPOINT) dependencies
	@echo ""
	@echo -n "[i] compiling into $(SO_FILENAME): "
	gcc -shared -o $(SO_FILENAME) $(LIB_SRC) $(LIB_ENTRYPOINT) $(DEPFLAGS) $(CFLAGS) $(C_BUILD_OPTIONS)
	@echo ${GREEN}DONE$(NC)
ifneq ($(OUT_DIR),)
	@mkdir -p $(OUT_DIR)
	@mv ./$(SO_FILENAME) $(OUT_DIR)/
	@echo $(GREEN)[i] Overriding output directory to: $(OUT_DIR)/$(SO_FILENAME)$(NC)
endif

clean:
	@rm -rf ./$(SO_FILENAME)
	@rm -rf $(TEST_BIN)
	@make -C deps clean
	@echo [i] done cleaning

install:
	@echo "nothing to install for C"

fmt:
	@clang-format -i $(shell find . -type f -name '*.c') $(shell find . -type f -name '*.h')

fmt-check:
	@clang-format --dry-run --Werror $(shell find . -type f -name '*.c') $(shell find . -type f -name '*.h')

dependencies:
	make -C deps all
