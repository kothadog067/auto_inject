PREFIX ?= $(CURDIR)

POLICIES_ROOT := $(PREFIX)/..

SCHEMA_DIR := $(POLICIES_ROOT)/fbs-schema
SCHEMA_OUTPUT_DIR := $(PREFIX)/schema/

generate-schema-headers:
	@echo "Generating Go schema..."
	flatc -g -o $(SCHEMA_OUTPUT_DIR) $(SCHEMA_DIR)/*.fbs

clean:
	rm -rf $(SCHEMA_OUTPUT_DIR)/dd/