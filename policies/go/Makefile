PREFIX ?= $(CURDIR)

POLICIES_ROOT := $(PREFIX)/..

SCHEMA_DIR := $(POLICIES_ROOT)/fbs-schema
SCHEMA_OUTPUT_DIR := $(PREFIX)/schema/
EXAMPLES := example_writer example_generate_c_header_buffer example_json_to_hardcoded_injector_policies

.PHONY=$(EXAMPLES) clean

generate-schema-headers:
	@echo "[i] Generating Go schema..."
	@flatc -g -o $(SCHEMA_OUTPUT_DIR) $(SCHEMA_DIR)/*.fbs

$(EXAMPLES): generate-schema-headers
	@echo "[i] Running $@..."
	@cd $@ && go run ./main.go

examples: $(EXAMPLES)

clean:
	@echo "[i] Cleaning up GO artifacts"
	@rm -rf $(SCHEMA_OUTPUT_DIR)/dd/
	@rm -rf $(addsuffix /out,$(EXAMPLES))

all:
	@echo "[i] Nothing to do for GO for now..."