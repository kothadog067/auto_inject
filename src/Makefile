RED="\033[0;31m"
GREEN="\033[0;32m"
NC="\033[0m" # No Color

LIBC := libc.so.6
SO_FILENAME := launcher.preload.so
INJECT_VERSION ?= unknown
INSTALL_PATH := $(if $(INSTALL_PATH),$(INSTALL_PATH),"/opt/datadog-packages/datadog-apm-inject/$(INJECT_VERSION)")
LOG_SYSLOG_IDENT ?= datadog_preload_hook
TESTS_TEMP_DIR ?= $(shell pwd)/../test-temp/
TESTS_FIXTURES_DIR ?= $(shell pwd)/tests/fixtures/
C_BUILD_OPTIONS := $(if $(C_BUILD_OPTIONS), $(C_BUILD_OPTIONS) , "-DINSTALL_PATH=\"$(INSTALL_PATH)\"" "-DINJECT_VERSION=\"$(INJECT_VERSION)\"" "-DLOG_SYSLOG_IDENT=\"$(LOG_SYSLOG_IDENT)\"")

INCLUDE_PATH := $(shell pwd)/include/
UNAME_S := $(shell uname -s)
LIBS_BASE_PATH ?= $(shell pwd)/deps/artifacts/

CFLAGS = \
	-std=c23 \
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
	-Wsign-conversion \
	-I$(INCLUDE_PATH) \
	-I$(shell pwd)/include/ \
	-I$(LIBS_BASE_PATH)/include/ \
	-L$(LIBS_BASE_PATH)/lib/

DEPFLAGS = -lcurl -lmjson
ifeq ($(UNAME_S),Linux)
	DEPFLAGS += -luuid
endif
# DEPFILES = $(shell find $(LIBS_BASE_PATH)/lib/ -type f)

ifeq ($(UNAME_S),Darwin)
CFLAGS += -undefined dynamic_lookup -I/usr/local/include -L/usr/local/lib
endif

TESTS_SRC = $(shell find ./tests -type f -name '*.c')
TEST_BIN = ./tests/test_bin

LIB_ENTRYPOINT = ./libinject.c
LIB_SRC = $(filter-out $(TESTS_SRC) $(LIB_ENTRYPOINT),$(shell find . -type f -name '*.c' -not -path './arch/*'))

PHONY_TARGETS := diagnostics all build test list-tests fmt fmt-check
.PHONY: $(PHONY_TARGETS)

all: test build

.PHONY: $(TEST_BIN) test-clean
$(TEST_BIN): $(TESTS_SRC) $(LIB_SRC)
	@echo "[i] compiling tests into $@"
	@gcc -o $@ $^ -ggdb $(CFLAGS) $(DEPFLAGS) $(C_BUILD_OPTIONS) -DTESTS=1 "-DTESTS_TEMP_DIR=\"$(TESTS_TEMP_DIR)\"" "-DTESTS_FIXTURES_DIR=\"$(TESTS_FIXTURES_DIR)\""

test-clean:
	@rm -rf $(TESTS_TEMP_DIR)

test: $(TEST_BIN) test-clean
	@echo "Creating temp directory for tests: $(TESTS_TEMP_DIR)"
	@mkdir -p $(TESTS_TEMP_DIR)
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
ifeq ($(UNAME_S),Darwin)
	@if [ -f /usr/local/include/mjson.h ]; then \
		echo "[i] Found mjson.h at /usr/local/include/mjson.h"; \
	else \
		echo "$(RED)[!] mjson.h not found at /usr/local/include/mjson.h$(NC)"; \
	fi
	@if [ -f /usr/local/lib/libmjson.a ]; then \
		echo "[i] Found libmjson.a at /usr/local/lib/libmjson.a"; \
	else \
		echo "$(RED)[!] libmjson.a not found at /usr/local/lib/libmjson.a$(NC)"; \
	fi
endif

build: $(LIB_SRC) $(LIB_ENTRYPOINT) diagnostics
	@echo ""
	@echo "[i] compiling into $(SO_FILENAME): "
	@gcc -shared -o $(SO_FILENAME) $(filter-out $(PHONY_TARGETS), $^) $(CFLAGS) $(DEPFLAGS) $(C_BUILD_OPTIONS)
ifeq ($(UNAME_S),Linux)
	@patchelf --replace-needed $$(ldd "$(SO_FILENAME)" | grep -o 'libc\.musl-[^ ]*') $(LIBC) $(SO_FILENAME)
endif
	@echo ${GREEN}DONE$(NC)
ifneq ($(OUT_DIR),)
	@mkdir -p $(OUT_DIR)
	@mv ./$(SO_FILENAME) $(OUT_DIR)/
	@echo $(GREEN)[i] Overriding output directory to: $(OUT_DIR)/$(SO_FILENAME)$(NC)
endif

clean: test-clean
	@rm -rf ./$(SO_FILENAME)
	@rm -rf $(TEST_BIN)
	@echo [i] done cleaning

install:
	@echo "nothing to install for C"

FILES_TO_FORMAT=$(shell find . -type f \( -name "*.c" -o -name "*.h" \) -not \( -path "./deps/*" \))

fmt:
	@clang-format -i $(FILES_TO_FORMAT)

fmt-check:
	@clang-format --dry-run --Werror $(FILES_TO_FORMAT)
