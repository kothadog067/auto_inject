SO_FILENAME := launcher.preload.so
C_BUILD_OPTIONS := "-DINSTALL_PATH=\"${INSTALL_PATH}\""
C_ARTIFACTS = $(SO_FILENAME)

all: build test

test:
	@echo "Unit Tests are not yet implemented for C... See APMON-1279!"

build:
	gcc -std=c99 -shared -fPIC -o ./$(SO_FILENAME) ./libinject.c ${C_BUILD_OPTIONS} \
	-fvisibility=hidden -Werror -Wall -Wextra -funsigned-char -fwrapv -fno-stack-protector -Wconversion \
	-Wcast-align -Wno-sign-conversion -Wmissing-format-attribute -Wpointer-arith -Wformat-nonliteral -Winit-self \
    -Wwrite-strings -Wshadow -Wenum-compare -Wempty-body -Wparentheses -Wstrict-aliasing --pedantic-errors \
    -Wno-implicit-function-declaration -Wno-missing-braces -Wno-missing-field-initializers
ifneq (${OUT_DIR},)
	@cp ./${SO_FILENAME} ../${OUT_DIR}/
endif

clean:
	rm -rf ./$(SO_FILENAME)

install:
	@echo "nothing to install for C"