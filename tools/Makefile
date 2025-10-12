

# Find all subdirectories that contain a Makefile
SUBDIRS := $(shell find . -maxdepth 2 -name Makefile -not -path ./Makefile | xargs dirname)

.PHONY: all build test clean $(SUBDIRS)

all: build

build:
	@for dir in $(SUBDIRS); do \
		echo "Building in $$dir..."; \
		$(MAKE) -C $$dir build; \
	done

test:
	@for dir in $(SUBDIRS); do \
		echo "Testing in $$dir..."; \
		$(MAKE) -C $$dir test; \
	done

clean:
	@for dir in $(SUBDIRS); do \
		echo "Cleaning in $$dir..."; \
		$(MAKE) -C $$dir clean; \
	done

fmt:
	@for dir in $(SUBDIRS); do \
		echo "Formatting in $$dir..."; \
		$(MAKE) -C $$dir fmt; \
	done