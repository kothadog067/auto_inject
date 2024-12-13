RED="\033[0;31m"
GREEN="\033[0;32m"
YELLOW="\033[0;33m"
NC="\033[0m" # No Color

include ./Makefile.env
include ./lang-python/Makefile.env
include ./detect-runtime-dummy/Makefile

DD_START ?= _dd_start
BASE_INSTALL_PATH ?= /opt/datadog-packages/datadog-apm-inject


# to make this cross platform, set SYSTEM_LD to
DEFAULT_LD := $(shell ldd `which ls` | grep "ld-" -m1 | awk '{print $$1}')
SYSTEM_LD ?= $(shell ldd `which ls` | grep "ld-" -m1 | awk '{print $$1}')

# you can either set DD_LD_PATH for an absolute path or DD_LD_FILENAME for a relative to $(BASE_INSTALL_PATH)
DD_LD_PATH ?=  $(if $(DD_LD_FILENAME),$(BASE_INSTALL_PATH)/$(DD_LD_FILENAME),$(SYSTEM_LD))
SO_FILENAME := "dd-inject.so"
INJECT_VERSION ?= unknown
INSTALL_PATH ?= "$(BASE_INSTALL_PATH)/$(INJECT_VERSION)"
CODE_VARS += "-DINSTALL_PATH=\"$(INSTALL_PATH)\"" "-DDD_LD_PATH=\"$(DD_LD_PATH)\"" "-DDD_START=\"$(DD_START)\""
SO_TO_RM += $(SO_FILENAME)


INCLUDE_PATH := "-I$(MAKEFILE_PWD)include/" "-I$(MAKEFILE_PWD)../deps/injector/include/" $(PYTHON_INCLUDES)
UNAME_S := $(shell uname -s)

CFLAGS += \
	-std=c99 \
	-fPIC \
	-fvisibility=hidden \
	-pedantic-errors \
	-pedantic \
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
	-z noexecstack \
	-Wformat-nonliteral \
	-Winit-self \
	-Wwrite-strings \
	-Wshadow \
	-Wparentheses \
	-Wno-cpp \
	$(INCLUDE_PATH)

LDFLAGS := ""


ifeq ($(UNAME_S),Darwin)
CFLAGS += -undefined dynamic_lookup
endif

TESTS_SRC = $(wildcard ./tests/*.c)
TEST_BIN = ./tests/test_bin

LIB_ENTRYPOINT = ./libinject.c
LIB_SRC = $(wildcard ./*.c ./lang-*/*.c)
LIB_OBJ = $(LIB_SRC:.c=.o)

SOURCES = $(wildcard ./*.c ./lang-*/*.c)

.PHONY: diagnostics all build test list-tests runtime-dummy

all: diagnostics build runtime-dummy

$(TEST_BIN): $(TESTS_SRC) $(LIB_SRC)
	@echo "[i] compiling tests into $@"
	-@gcc -o $@ $^ $(CFLAGS) $(CODE_VARS)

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
	@echo "[i] INCLUDE_PATH: $(INCLUDE_PATH)"
	@echo "[i] INJECT_VERSION: $(INJECT_VERSION)"
	@echo "[i] INSTALL_PATH: $(INSTALL_PATH)"
	@echo "[i] CODE_VARS: $(CODE_VARS)"
ifneq ($(DEFAULT_LD), $(SYSTEM_LD))
	@echo ${YELLOW}"\n!!!NOTICE!!!"$(NC)
	@echo "You chose a custom ld path: $(SYSTEM_LD), make sure you run the injector with the same ld path"
	@echo "on the host you're running you can run: \nln -s \$$(ldd \$$(which ls) | grep \"ld-\" -m1 | awk '{print \$$1}') $(SYSTEM_LD)"
	@echo ${YELLOW}"!!!NOTICE!!!\n"$(NC)
endif

$(LIB_OBJ):
	@echo "[i] compiling into $@"
	@gcc -c $(@:.o=.c) -o $@ $(CFLAGS) $(CODE_VARS)

build: $(LIB_OBJ) $(LIB_ENTRYPOINT) runtime-dummy
	@echo ""
	@echo -n "[i] compiling into $(SO_FILENAME): "
	@gcc -shared  $(CODE_VARS) -o $(SO_FILENAME) $(LIB_OBJ) $(CFLAGS) -Wl,-e,$(DD_START) -L$(MAKEFILE_PWD)/../deps/injector/src/linux/ -Wl,-Bstatic -l:libinjector.a -Wl,-Bdynamic -lgcc_s
	@echo ${GREEN}DONE$(NC)
ifneq ($(OUT_DIR),)
	@mkdir -p $(OUT_DIR)
	@mv ./$(SO_FILENAME) $(OUT_DIR)/
	@echo $(GREEN)[i] Overriding output directory to: $(OUT_DIR)/$(SO_FILENAME)$(NC)
endif

clean:
	@rm -rf ./$(SO_TO_RM)
	@rm -rf $(TEST_BIN)
	@rm -rf $(LIB_OBJ)
	@echo [i] done cleaning

install:
	@echo "nothing to install for C"
