LANGUAGES := c go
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
