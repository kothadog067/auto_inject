OUT_DIR ?= .
SO_FILENAME := $(OUT_DIR)/launcher.preload.so
INJECTOR_ENTRY = $(OUT_DIR)/libinject.c
INJECTOR_SRC = $(wildcard ./*.c ./lang/*/*.c)

# Include headers and source files for formatting
FILES_TO_FORMAT = $(wildcard ./*.c ./*.h ./include/*/*.h ./lang/*/*.c ./lang/*/*.h)

# Injector configuration
# Injector version (passed through CI, defaults to latest commit hash)
INJECT_VERSION ?= $(shell git rev-parse --short HEAD)
INSTALL_PATH := $(if $(INSTALL_PATH),$(INSTALL_PATH),"/opt/datadog-packages/datadog-apm-inject/$(INJECT_VERSION)")

# default syslog identifier
LOG_SYSLOG_IDENT ?= datadog_preload_hook

# Libraries
# Policies library
POLICIES_DIR := $(CURDIR)/../policies/c/
CFLAGS +=  \
	-I$(POLICIES_DIR)/include/ \
	-I$(POLICIES_DIR)/include/generated

LDFLAGS += \
	-L$(POLICIES_DIR)/lib/ \
	-lpolicies

# 3rd party libraries
# These libraries are already 'baked' into the build container so we just need to link against them
LDFLAGS += \
	-lcurl \
	-lmjson \
	-luuid

CFLAGS += \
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
	-Wenum-conversion \
	-I$(CURDIR)/include/

# allow building on macOS (might require more work for dependencies though)
ifeq ($(shell uname -s),Darwin)
CFLAGS += -undefined dynamic_lookup
endif

C_BUILD_OPTIONS := $(if $(C_BUILD_OPTIONS), $(C_BUILD_OPTIONS) , "-DINSTALL_PATH=\"$(INSTALL_PATH)\"" "-DINJECT_VERSION=\"$(INJECT_VERSION)\"" "-DLOG_SYSLOG_IDENT=\"$(LOG_SYSLOG_IDENT)\"")

.PHONY: diagnostics all build test fmt fmt-check $(POLICIES_DIR)/lib/libpolicies.a

all: build test 

test:
	@make -C tests/

$(POLICIES_DIR)/lib/libpolicies.a: 
	@echo "[i] Building Policies library from: $(POLICIES_DIR)"
	make clean -C $(POLICIES_DIR)
	make -C $(POLICIES_DIR)

diagnostics:
	@echo "[i] INJECT_VERSION: $(INJECT_VERSION)"
	@echo "[i] INSTALL_PATH: $(INSTALL_PATH)"
	@echo "[i] C_BUILD_OPTIONS: $(C_BUILD_OPTIONS)"
	@echo "[i] Output dir: $(OUT_DIR)"

build: $(POLICIES_DIR)/lib/libpolicies.a diagnostics
	@mkdir -p $(OUT_DIR)/
	@echo -e "\n[i] compiling into $(SO_FILENAME): "
	@gcc -shared -o $(SO_FILENAME) $(INJECTOR_SRC) $(CFLAGS) $(LDFLAGS) $(C_BUILD_OPTIONS)

	@# The following line patches the shared object to use any libc version
	@patchelf --replace-needed $$(ldd "$(SO_FILENAME)" | grep -o 'libc\.musl-[^ ]*') libc.so.6 $(SO_FILENAME)
	@echo -e "[i] DONE\n"

clean: 
	@rm -rf $(SO_FILENAME)
	@echo "[i] done cleaning"

fmt:
	@echo "[i] Formatting source files..."
	@clang-format -i $(FILES_TO_FORMAT)

fmt-check:
	@echo -e "[i] Files to format:\n$(FILES_TO_FORMAT)"
	@clang-format --dry-run --Werror $(FILES_TO_FORMAT)
