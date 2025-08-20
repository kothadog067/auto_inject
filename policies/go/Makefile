PREFIX ?= $(CURDIR)

POLICIES_ROOT := $(PREFIX)/..

SCHEMA_DIR := $(POLICIES_ROOT)/fbs-schema
SCHEMA_OUTPUT_DIR := $(PREFIX)/schema/
EXAMPLES := examples/example_writer examples/example_generate_c_header_buffer

.PHONE=generate-schema-headers run-writer-example clean

all: build

generate-schema-headers:
	@echo "Generating Go schema..."
	flatc -g -o $(SCHEMA_OUTPUT_DIR) $(SCHEMA_DIR)/*.fbs

examples/example_writer: generate-schema-headers
	@echo "Running $@..."
	@cd $@ ; go run ./main.go ; cd -

examples/example_generate_c_header_buffer: generate-schema-headers
	@echo "Running $@..."
	@cd $@ ; go run ./main.go ; cd -

examples: $(EXAMPLES)

clean:
	find $(SCHEMA_OUTPUT_DIR)/dd/wls -type f ! -name 'json.go' -delete
	@rm -rf $(addsuffix /out,$(EXAMPLES))

build: generate-schema-headers
	go mod tidy
	CGO_ENABLED=0 go build -ldflags="-s -w" ./cmd/... 

# Verify by unmarshalling compiled policy to JSON
verify_json:
ifndef BIN
	$(error You must specify BIN=<path_to_bin_file>)
endif
	flatc --json --defaults-json --strict-json --raw-binary -o . $(SCHEMA_DIR)/policy.fbs -- $(BIN)
	@echo "Verification JSON written to $(BIN:.bin=.json)"
