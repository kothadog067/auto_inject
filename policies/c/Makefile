PREFIX ?= $(CURDIR)

EXAMPLES_DIR := $(PREFIX)/examples
TEST_FILES := $(EXAMPLES_DIR)/test.c

SOURCES := $(filter-out $(TEST_FILES), $(wildcard $(PREFIX)/src/*.c))
EXAMPLES := basic-debugger basic-reader hardcoded-header-reader mmap-reader hardcoded_cmdline_evaluator
FILES_TO_CLEAN += $(OBJS) $(SCHEMA_OUTPUT_DIR) lib/ $(addprefix $(EXAMPLES_DIR)/, $(EXAMPLES))
FILES_TO_FORMAT += $(shell find . -type f \( -name "*.c" -o -name "*.h" \) )
LIB_SRC += $(SOURCES)
OBJS += $(SOURCES:.c=.o)

POLICIES_ROOT := $(PREFIX)/..

SCHEMA_DIR := $(POLICIES_ROOT)/fbs-schema
SCHEMA_OUTPUT_DIR := $(PREFIX)/include/generated

CFLAGS ?= \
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
	-Wvla

# add includes anyway
CFLAGS += -I$(PREFIX)/include \
	-I$(SCHEMA_OUTPUT_DIR) 


.PHONY: all clean fmt test-bin $(SCHEMA_OUTPUT_DIR) lib/libpolicies.a $(EXAMPLES)

all: $(SCHEMA_OUTPUT_DIR) $(OBJS) lib/libpolicies.a

%.o: %.c
	@$(CC) $(CFLAGS) -c $< -o $@

$(SCHEMA_OUTPUT_DIR): $(SCHEMA_DIR)/*.fbs  
	@echo "[i] Generating C schema headers..."  
	@mkdir -p $(SCHEMA_OUTPUT_DIR)  
	@flatcc --reader --common_reader -o $(SCHEMA_OUTPUT_DIR) $(SCHEMA_DIR)/*.fbs  

$(EXAMPLES): %: $(SCHEMA_OUTPUT_DIR) $(OBJS)
	@$(CC) $(CFLAGS) $(EXAMPLES_DIR)/$@.c $(OBJS) -o $(EXAMPLES_DIR)/$@

go-prerequisites:
	@echo "[i] Checking prerequisites..."
	@make -C ../go/ examples
	@command -v clang-format >/dev/null 2>&1 || { echo >&2 "clang-format is required but not installed. Aborting."; exit 1; }

examples: go-prerequisites $(EXAMPLES)
	@echo "[i] Building examples..."

clean:
	@echo "[i] Cleaning up..."
	@rm -rf $(FILES_TO_CLEAN)
	@echo "[i] done cleaning"

lib/libpolicies.a: $(OBJS)
	@mkdir -p lib
	@echo "[i] Linking policies library..."
	@ar rcs $@ $^
	@echo "[i] done linking policies library"

fmt:
	@echo "[i] Formatting source files..."
	@clang-format -i $(FILES_TO_FORMAT)

fmt-check:
	@echo -e "[i] Files to format:\n$(FILES_TO_FORMAT)"
	@clang-format --dry-run --Werror $(FILES_TO_FORMAT)
