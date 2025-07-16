PREFIX ?= $(CURDIR)

TARGET := policies-poc
TEST_FILES := $(PREFIX)/src/test.c

SOURCES := $(filter-out $(TEST_FILES), $(wildcard $(PREFIX)/src/*.c))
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
	-Wsign-conversion

# add includes anyway
CFLAGS += -I$(PREFIX)/include \
	-I$(SCHEMA_OUTPUT_DIR) 

.PHONY: all clean fmt generate-schema-headers test-bin

all: $(OBJS)  

%.o: %.c $(SCHEMA_OUTPUT_DIR)  
	$(CC) $(CFLAGS) -c $< -o $@  

$(SCHEMA_OUTPUT_DIR): $(SCHEMA_DIR)/*.fbs  
	@echo "Generating C schema headers..."  
	mkdir -p $(SCHEMA_OUTPUT_DIR)  
	flatcc --reader --common_reader -o $(SCHEMA_OUTPUT_DIR) $(SCHEMA_DIR)/*.fbs  

test-bin: generate-schema-headers $(TEST_FILES) $(OBJS)
	$(CC) $(CFLAGS) $(TEST_FILES) $(OBJS) -o $(TARGET)-test

test-bin: generate-schema-headers $(TEST_FILES) $(OBJS)
	$(CC) $(CFLAGS) $(TEST_FILES) $(OBJS) -o $(TARGET)-test

test-bin: generate-schema-headers $(TEST_FILES) $(OBJS)
	$(CC) $(CFLAGS) $(TEST_FILES) $(OBJS) -o $(TARGET)-test

test-bin: generate-schema-headers $(TEST_FILES) $(OBJS)
	$(CC) $(CFLAGS) $(TEST_FILES) $(OBJS) -o $(TARGET)-test

FILES_TO_FORMAT := $(shell find . -type f \( -name "*.c" -o -name "*.h" \) )

fmt:
	clang-format -i $(FILES_TO_FORMAT)

clean:
	rm -f $(OBJS) $(TARGET) $(TARGET)-test
	rm -rf $(SCHEMA_OUTPUT_DIR)
