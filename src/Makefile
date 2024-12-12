RED="\033[0;31m"
GREEN="\033[0;32m"
NC="\033[0m" # No Color

DD_START ?= "_dd_start"
BASE_INSTALL_PATH ?= /opt/datadog-packages/datadog-apm-inject
SYSTEM_LD := $(shell ldd `which ls` | grep "ld-" -m1 | awk '{print $$1}')
# you can either set DD_LD_PATH for an absolute path or DD_LD_FILENAME for a relative to $(BASE_INSTALL_PATH)
DD_LD_PATH ?=  $(if $(DD_LD_FILENAME),$(BASE_INSTALL_PATH)/$(DD_LD_FILENAME),$(SYSTEM_LD))
SO_FILENAME := dd-inject.so
INJECT_VERSION ?= unknown
INSTALL_PATH ?= "$(BASE_INSTALL_PATH)/$(INJECT_VERSION)"
C_BUILD_OPTIONS ?= "-DINSTALL_PATH=\"$(INSTALL_PATH)\"" "-DDD_LD_PATH=\"$(DD_LD_PATH)\"" "-DDD_START=\"$(DD_START)\""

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
	-Wno-cpp \
	-I$(INCLUDE_PATH) \
	 -Wl,-e,$(DD_START)


ifeq ($(UNAME_S),Darwin)
CFLAGS += -undefined dynamic_lookup
endif

TESTS_SRC = $(wildcard ./tests/*.c)
TEST_BIN = ./tests/test_bin

LIB_ENTRYPOINT = ./libinject.c
LIB_SRC = $(filter-out  $(TESTS_SRC) $(LIB_ENTRYPOINT),$(shell find . -type f -name '*.c'))

.PHONY: diagnostics all build test list-tests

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

build: $(LIB_SRC) $(LIB_ENTRYPOINT)
	@echo ""
	@echo -n "[i] compiling into $(SO_FILENAME): "
	@gcc -shared -o $(SO_FILENAME) $^ $(CFLAGS) $(C_BUILD_OPTIONS)
	@echo ${GREEN}DONE$(NC)
ifneq ($(OUT_DIR),)
	@mkdir -p $(OUT_DIR)
	@mv ./$(SO_FILENAME) $(OUT_DIR)/
	@echo $(GREEN)[i] Overriding output directory to: $(OUT_DIR)/$(SO_FILENAME)$(NC)
endif

clean:
	@rm -rf ./$(SO_FILENAME)
	@rm -rf $(TEST_BIN)
	@echo [i] done cleaning

install:
	@echo "nothing to install for C"
