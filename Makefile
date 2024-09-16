# in Docker the default shell would be sh and $(shell ...) would fall into that
SHELL=/bin/bash

VERSION_FILE?=version
# get the latest tag and drop the 1st v if exists
LATEST_TAG=$(shell GITVER=$$(git describe --tags --abbrev=0) && [[ $$GITVER == v* ]] && GITVER="$${GITVER:1}"; echo "$$GITVER")
# CURRENT_HASH=$(shell git diff  | md5sum | cut -c 1-5)
CURRENT_HASH=$(shell git rev-parse --short HEAD)
INJECTOR_VERSION ?= $(LATEST_TAG)-$(CURRENT_HASH)
$(info Writing $(INJECTOR_VERSION) to ./$(VERSION_FILE))
$(shell echo "$(INJECTOR_VERSION)" > ./$(VERSION_FILE))

INSTALL_PATH ?= /opt/datadog-packages/datadog-apm-inject/${INJECTOR_VERSION}
OUT_DIR ?= 
LANGUAGES := go c 

# make sure src-<lang> Makefiles see these ^^^
export

LANGUAGES_SRC_DIRS = $(addprefix src-,$(LANGUAGES))

.PHONY : build $(shell ls) $(LANGUAGES_SRC_DIRS)
build install clean : setup-dir $(LANGUAGES_SRC_DIRS)

.DEFAULT_GOAL := build

setup-dir: ${OUT_DIR}

${OUT_DIR} :
	mkdir -p ${OUT_DIR}

$(LANGUAGES_SRC_DIRS):
	@echo "INJECTOR_VERSION: $(INJECTOR_VERSION)"
	@echo "build +$(MAKE) -C $@ $(MAKECMDGOALS)"
	+$(MAKE) -C $@ $(MAKECMDGOALS)

define do_for_lang
	@echo "executing $2 for $1:"
	+$(MAKE) -C src-$1/ $2
	
endef

%-go :
	$(call do_for_lang,go,$*)

%-c :
	$(call do_for_lang,c,$*)

help :
	@echo '<cmd>-<lang> will execute "make cmd" inside src-<lang> \
For example: '

# Try to propogate what is not defined here to sub-make
.DEFAULT : $(LANGUAGES_SRC_DIRS)
	$(foreach lang,${LANGUAGES_SRC_DIRS},$(call do_for_lang,$(lang),$@))


# include tests makefile
include Makefile.tests.mk