RED="\033[0;31m"
GREEN="\033[0;32m"
NC="\033[0m" # No Color

SO_FILENAME := launcher.preload.so
C_BUILD_OPTIONS := "-DINSTALL_PATH=\"$(INSTALL_PATH)\""
INCLUDE_PATH := $(PWD)/include/

CFLAGS = -std=c2x -shared -fPIC -fvisibility=hidden -Werror -Wall -Wextra -funsigned-char -fwrapv -fno-stack-protector -Wconversion \
	-Wcast-align -Wno-sign-conversion -Wmissing-format-attribute -Wpointer-arith -Wformat-nonliteral -Winit-self \
    -Wwrite-strings -Wshadow -Wenum-compare -Wempty-body -Wparentheses -Wstrict-aliasing --pedantic-errors \
    -Wno-implicit-function-declaration -Wno-missing-braces -Wno-missing-field-initializers -I$(INCLUDE_PATH)

SRC = 	libinject.c 		\
		environ.c 			\
		lang-nodejs/lang.c

OBJ = $(SRC:%.c=%.o)

all: build clean-objs test

%.o : %.c
	@echo -n "[i] compiling $@: "
	@mkdir -p $(@D)
	@gcc -c $(C_BUILD_OPTIONS) $(CFLAGS) $< -o $@
	@echo ${GREEN}DONE$(NC)

test:
	@echo "\n[i] Unit Tests are not yet implemented for C... See INPLAT-214!"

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
