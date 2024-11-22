RED="\033[0;31m"
GREEN="\033[0;32m"
NC="\033[0m" # No Color

SO_FILENAME := launcher.preload.so
INJECT_VERSION := $(if $(INJECT_VERSION),"/opt/datadog-packages/datadog-apm-inject/$(INJECT_VERSION)")
INSTALL_PATH := $(if $(INSTALL_PATH),$(INSTALL_PATH),$(INJECT_VERSION))
C_BUILD_OPTIONS := $(if $(C_BUILD_OPTIONS), $(C_BUILD_OPTIONS) , "-DINSTALL_PATH=\"$(INSTALL_PATH)\"")

INCLUDE_PATH := $(PWD)/include/

CFLAGS = -std=c99 -shared -fPIC -fvisibility=hidden -Werror -Wall -Wextra -funsigned-char -fwrapv -fno-stack-protector -Wconversion \
	-Wcast-align -Wno-sign-conversion -Wmissing-format-attribute -Wpointer-arith -Wformat-nonliteral -Winit-self \
    -Wwrite-strings -Wshadow -Wenum-compare -Wempty-body -Wparentheses -Wstrict-aliasing --pedantic-errors \
    -Wno-implicit-function-declaration -Wno-missing-braces -Wno-missing-field-initializers -I$(INCLUDE_PATH)

SRC = 	libinject.c 		\
		lang-nodejs/lang.c	\
		lang-dotnet/lang.c	\
		lang-python/lang.c
		# more translation units

OBJ = $(SRC:%.c=%.o)

.PHONY: diagnostics all build

all: diagnostics build clean-objs test

%.o : %.c
	@echo -n "[i] compiling $@: "
	@mkdir -p $(@D)
	@gcc -c $(C_BUILD_OPTIONS) $(CFLAGS) $< -o $@
	@echo ${GREEN}DONE$(NC)

test:
	@echo "\n[i] Unit Tests are not yet implemented for C... See INPLAT-214!"

diagnostics:
	@echo "[i] INJECT_VERSION: $(INJECT_VERSION)"
	@echo "[i] INSTALL_PATH: $(INSTALL_PATH)"
	@echo "[i] C_BUILD_OPTIONS: $(C_BUILD_OPTIONS)"

build: $(OBJ)
	@echo ""
	@echo -n "[i] linking into $(SO_FILENAME): "
	@gcc -o $(SO_FILENAME) $^ $(CFLAGS) $(C_BUILD_OPTIONS)
	@echo ${GREEN}DONE$(NC)
	
ifneq ($(OUT_DIR),)
	@mkdir -p $(OUT_DIR)
	@mv ./$(SO_FILENAME) $(OUT_DIR)/
	@echo $(GREEN)[i] Overriding output directory to: $(OUT_DIR)/$(SO_FILENAME)$(NC)
endif

clean-objs:
	@echo ""
	@rm -f $(OBJ)
	@echo [i] cleaned object files

clean: clean-objs
	@rm -rf ./$(SO_FILENAME)
	@echo [i] done cleaning

install:
	@echo "nothing to install for C"
