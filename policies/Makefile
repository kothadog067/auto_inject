LANGUAGES := c go

SCHEMA_DIR := ./fbs-schema
JSONSCHEMA_OUT_PATH := $(SCHEMA_DIR)/json/

.PHONY: all $(LANGUAGES)

%-all:
	$(MAKE) -C $(patsubst %-all,%,$@) all
all: $(addsuffix -all,$(LANGUAGES))

.PHONY: examples clean

%-examples:
	$(MAKE) -C $(patsubst %-examples,%,$@) examples

examples: $(addsuffix -examples,$(LANGUAGES))

%-clean:
	$(MAKE) -C $(patsubst %-clean,%,$@) clean

clean: $(addsuffix -clean,$(LANGUAGES))

generate-jsonschema:
	@echo "[i] generating JSON schema in: $(JSONSCHEMA_OUT_PATH)"
	@flatc --jsonschema -o $(JSONSCHEMA_OUT_PATH) $(SCHEMA_DIR)/policy.fbs
