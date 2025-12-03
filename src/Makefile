# Makefile for building the injector shared object and running tests

# Custom output directory
# If OUT_DIR is not set, it defaults to the current directory
OUT_DIR ?= .

REAL_CUR_DIR := $(dir $(abspath $(lastword $(MAKEFILE_LIST))))

# The current architecture
ARCH = $(shell uname -m)

# The Injector output shared object filename
SO_FILENAME := $(OUT_DIR)/launcher.preload.so

# The Injector entry point source file
# This file contains the main function and is the entry point for the shared object
INJECTOR_ENTRY = ./libinject.c

# The Injector source files used in the build
INJECTOR_C_SRC = $(filter-out $(INJECTOR_ENTRY), $(wildcard ./*.c ./lang/*/*.c ./linux/*.c ./linux/$(ARCH)/*.c))

# The Injector source files used in the build
INJECTOR_CPP_SRC = $(filter-out $(INJECTOR_ENTRY), $(wildcard ./*.cpp))

INJECTOR_SRC = $(INJECTOR_CPP_SRC) $(INJECTOR_C_SRC)

# The object files generated from the Injector source files (*.c to *.o)
INJECTOR_C_OBJ = $(patsubst %.c,%.o,$(INJECTOR_C_SRC))

# The object files generated from the Injector source files (*.c to *.o)
INJECTOR_CPP_OBJ = $(patsubst %.cpp,%.o,$(INJECTOR_CPP_SRC))

INJECTOR_OBJ = $(INJECTOR_CPP_OBJ) $(INJECTOR_C_OBJ)

# Include headers and source files for formatting
FILES_TO_FORMAT = $(wildcard ./*.c ./*.h ./include/*/*.h ./lang/*/*.c ./lang/*/*.h ./linux/*.c ./linux/*/*.c ./linux/*.h ./linux/$(ARCH)/*.h ./windows/*.c ./windows/*.h)

# Injector configuration
# Injector version (passed through CI, defaults to unknown)
INJECT_VERSION ?= "unknown"
INSTALL_PATH := $(if $(INSTALL_PATH),$(INSTALL_PATH),"/opt/datadog-packages/datadog-apm-inject/$(INJECT_VERSION)")

# default syslog identifier
LOG_SYSLOG_IDENT ?= datadog_preload_hook

# C build options
# C_BUILD_OPTIONS allows passing extra options to the C compiler, such as installer path, version, and syslog identifier for use in the code.
C_BUILD_OPTIONS := $(if $(C_BUILD_OPTIONS), $(C_BUILD_OPTIONS) , "-DINSTALL_PATH=\"$(INSTALL_PATH)\"" "-DINJECT_VERSION=\"$(INJECT_VERSION)\"" "-DLOG_SYSLOG_IDENT=\"$(LOG_SYSLOG_IDENT)\"")

# Allow passing the process path at build time, useful for development
C_BUILD_OPTIONS += $(if $(PROCESS_PATH),-DPROCESS_PATH=\"$(PROCESS_PATH)\",)

# Tools
# Policies convert json to flatbuffers
JSON_TO_FB_CONVERT ?= $(REAL_CUR_DIR)/../tools/json_to_hardcoded_fb_policies
JSON_HARDCODED_POLICIES ?= $(REAL_CUR_DIR)/workload_selection_hardcoded.json
JSON_HARDCODED_POLICIES_OUT ?= $(REAL_CUR_DIR)/linux/workload_selection_hardcoded.h

# Libraries
# Policies library
LIBPOLICIES_PREFIX  ?= /usr/local
LIBPOLICIES_INCLUDE ?= $(LIBPOLICIES_PREFIX)/include
LIBPOLICIES_LIB     ?= $(LIBPOLICIES_PREFIX)/lib
CFLAGS +=  \
	-I$(LIBPOLICIES_INCLUDE)

LDFLAGS += \
	-L$(LIBPOLICIES_LIB) \
	-lpolicies

# 3rd party libraries
# These libraries are already 'baked' into the build container so we just need to link against them
LDFLAGS += \
	-lcurl \
	-lmjson

# Compiler flags
# These flags are used to ensure the code is compiled with strict standards and warnings
# NOTE: Please DO NOT remove any flags unless you know what you're doing!
COMMON_FLAGS = \
	-fPIC \
	-fno-omit-frame-pointer \
	-fno-optimize-sibling-calls \
	-fvisibility=hidden \
	-pedantic-errors \
	-Werror -Wall -Wextra \
	-ftrivial-auto-var-init=zero \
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
	-Wvla \
	-I$(CURDIR)/include/

CFLAGS += \
	-std=c23 \
	${COMMON_FLAGS}

CXXFLAGS =  \
	-std=c++23 \
	-ffreestanding \
	-fno-exceptions \
	-fno-rtti \
	-fno-threadsafe-statics \
	${COMMON_FLAGS}

# allow building on macOS (might require more work for dependencies though)
ifeq ($(shell uname -s),Darwin)
CFLAGS += -undefined dynamic_lookup
endif

# Test configuration
TESTS_FIXTURES_DIR ?= $(CURDIR)/test/fixtures/
TESTS_TEMP_DIR ?= $(CURDIR)/test-temp/
TEST_BIN = ./test/test_bin

CFLAGS_TEST += $(CFLAGS) \
	-I./test/

.PHONY: diagnostics all build test test_bin fmt fmt-check $(POLICIES_DIR)/lib/libpolicies.a

all: build test

diagnostics:
	@echo "[i] INJECT_VERSION: $(INJECT_VERSION)"
	@echo "[i] INSTALL_PATH: $(INSTALL_PATH)"
	@echo "[i] LOG_SYSLOG_IDENT: $(LOG_SYSLOG_IDENT)"
	@echo "[i] C_BUILD_OPTIONS: $(C_BUILD_OPTIONS)"
	@echo "[i] Output dir: $(OUT_DIR)"

# Compile the any source files into object files
%.o: %.c
	@echo -e "[i] compiling C file $<"
	@gcc -c $(CFLAGS) $(C_BUILD_OPTIONS) $< -o $@

%.o: %.cpp
	@echo -e "[i] compiling C++ file $<"
	@g++ -c $(CXXFLAGS) $(C_BUILD_OPTIONS) $< -o $@

hardcoded_policies:
	cd $(JSON_TO_FB_CONVERT) && go run ./main.go $(JSON_HARDCODED_POLICIES) $(JSON_HARDCODED_POLICIES_OUT)

# Build the Injector's shared object file
build: diagnostics hardcoded_policies $(INJECTOR_OBJ)
	@mkdir -p $(OUT_DIR)/
	@echo -e "\n[i] compiling into $(SO_FILENAME): "
	@gcc -shared -o $(SO_FILENAME) $(CFLAGS) $(INJECTOR_ENTRY) $(INJECTOR_OBJ) $(LDFLAGS) $(C_BUILD_OPTIONS)

	@# The following line patches the shared object to use any libc version
	@patchelf --replace-needed $$(ldd "$(SO_FILENAME)" | grep -o 'libc\.musl-[^ ]*') libc.so.6 $(SO_FILENAME)
	@echo -e "[i] DONE\n"

clean: test-clean
	@rm -rf $(SO_FILENAME) $(INJECTOR_OBJ)
	@echo "[i] done cleaning"

test-clean:
	@rm -rf $(TESTS_TEMP_DIR) $(TEST_BIN)

# Build and execute the test binary
SYMBOLIZER := $(firstword $(wildcard /usr/bin/llvm-symbolizer /usr/lib/llvm-*/bin/llvm-symbolizer))
@ASAN_OPTIONS=abort_on_error=1:symbolize=1:external_symbolizer_path=$(SYMBOLIZER) \
 UBSAN_OPTIONS=print_stacktrace=1 \
 $(TEST_BIN)
ASAN_CFLAGS := -g -O0 -fno-omit-frame-pointer -fsanitize=address,undefined  \
               -fno-sanitize-recover=all \
               -Wno-gnu-zero-variadic-macro-arguments \
               -Wno-ignored-attributes \
               -Wno-format-nonliteral \
               -Wno-error=sign-conversion \
               -DCURL_DISABLE_TYPECHECK=1

ASAN_LDFLAGS := -fsanitize=address,undefined -rdynamic

TEST_LDFLAGS := -lpcre2-8

test: build $(filter-out %_windows.c, $(wildcard test/*.c test/utils/*.c))
	@echo "[i] Building tests (clang + ASan/UBSan)..."
	@echo "[i] Generating temp test directory: $(TESTS_TEMP_DIR)"
	@mkdir -p $(TESTS_TEMP_DIR)
	# instrument both test sources and injector sources; leave the .so build untouched
	@clang -fuse-ld=lld -o $(TEST_BIN) \
		$(filter %.c,$^) $(INJECTOR_C_SRC) \
		$(CFLAGS_TEST) $(ASAN_CFLAGS) \
		$(LDFLAGS) $(ASAN_LDFLAGS) $(TEST_LDFLAGS) \
		$(INJECTOR_CPP_OBJ) \
		$(C_BUILD_OPTIONS) \
		-DTESTS=1 "-DTESTS_TEMP_DIR=\"$(TESTS_TEMP_DIR)\"" "-DTESTS_FIXTURES_DIR=\"$(TESTS_FIXTURES_DIR)\""
	@echo "[i] Executing tests with ASan..."
	@ASAN_OPTIONS=abort_on_error=1:symbolize=1:detect_leaks=1 $(TEST_BIN)
	@echo "[i] Tests completed."
	@echo "[i] Test binary created at: $(TEST_BIN)"

# List the available tests in the test binary
# To run specific tests run $(TEST_BIN) --filter=<filter>
list-tests: $(TEST_BIN)
	@echo -e "[i] Listing tests:"
	@./$< --list-tests
	@echo -e "\n[i] To run specific tests run $(TEST_BIN) --filter=<filter>"


fmt:
	@echo "[i] Formatting source files..."
	@clang-format -i $(FILES_TO_FORMAT)

fmt-check:
	@echo -e "[i] Files to format:\n$(FILES_TO_FORMAT)"
	@clang-format --dry-run --Werror $(FILES_TO_FORMAT)
