PREFIX ?= $(CURDIR)

TARGET := policies-poc
TEST_FILES := $(PREFIX)/src/test.c

SOURCES := $(filter-out $(TEST_FILES), $(wildcard $(PREFIX)/src/*.c))
FILES_TO_CLEAN += $(OBJS) $(TARGET) $(TARGET)-test $(SCHEMA_OUTPUT_DIR) lib/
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

.PHONY: all clean fmt test-bin $(SCHEMA_OUTPUT_DIR) lib/libpolicies.a

all: $(SCHEMA_OUTPUT_DIR) $(OBJS) lib/libpolicies.a

%.o: %.c
	@$(CC) $(CFLAGS) -c $< -o $@

$(SCHEMA_OUTPUT_DIR): $(SCHEMA_DIR)/*.fbs  
	@echo "[i] Generating C schema headers..."  
	@mkdir -p $(SCHEMA_OUTPUT_DIR)  
	@flatcc --reader --common_reader -o $(SCHEMA_OUTPUT_DIR) $(SCHEMA_DIR)/*.fbs  

test-bin: $(SCHEMA_OUTPUT_DIR) $(TEST_FILES) $(OBJS)
	@$(CC) $(CFLAGS) $(TEST_FILES) $(OBJS) -o $(TARGET)-test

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
