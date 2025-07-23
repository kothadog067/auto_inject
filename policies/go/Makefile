PREFIX ?= $(CURDIR)

POLICIES_ROOT := $(PREFIX)/..

SCHEMA_DIR := $(POLICIES_ROOT)/fbs-schema
SCHEMA_OUTPUT_DIR := $(PREFIX)/schema/

.PHONE=generate-schema-headers run-writer-example clean

generate-schema-headers:
	@echo "Generating Go schema..."
	flatc -g -o $(SCHEMA_OUTPUT_DIR) $(SCHEMA_DIR)/*.fbs

run-writer-example: generate-schema-headers
	@echo "Running Go schema generation..."
	go run ./example_writer/main.go

clean:
	rm -rf $(SCHEMA_OUTPUT_DIR)/dd/
