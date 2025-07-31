PREFIX ?= $(CURDIR)

POLICIES_ROOT := $(PREFIX)/..

SCHEMA_DIR := $(POLICIES_ROOT)/fbs-schema
SCHEMA_OUTPUT_DIR := $(PREFIX)/schema/
EXAMPLES := example_writer example_generate_c_header_buffer

.PHONE=generate-schema-headers run-writer-example clean

generate-schema-headers:
	@echo "Generating Go schema..."
	flatc -g -o $(SCHEMA_OUTPUT_DIR) $(SCHEMA_DIR)/*.fbs

example_writer: generate-schema-headers
	@echo "Running $@..."
	@cd $@ ; go run ./main.go ; cd -

example_generate_c_header_buffer: generate-schema-headers
	@echo "Running $@..."
	@cd $@ ; go run ./main.go ; cd -

examples: $(EXAMPLES)

clean:
	rm -rf $(SCHEMA_OUTPUT_DIR)/dd/
	@rm -rf $(addsuffix /out,$(EXAMPLES))
