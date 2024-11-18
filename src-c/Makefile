include deps/nanopb/extra/nanopb.mk

CC_FLAGS := -Werror -Wall -Wextra --pedantic-errors \
	-funsigned-char -fwrapv -fno-stack-protector -Wconversion \
    -Wno-sign-conversion -Wmissing-format-attribute \
    -Wpointer-arith -Wformat-nonliteral -Winit-self \
    -Wwrite-strings -Wshadow -Wenum-compare -Wempty-body \
    -Wparentheses -Wcast-align -Wstrict-aliasing \
    -Wno-implicit-function-declaration -Wno-missing-braces -Wno-missing-field-initializers \
	-undefined dynamic_lookup

CC_OPTIONS := -DPB_BUFFER_ONLY=1 -DPB_NO_STATIC_ASSERT=1

C_ := "-DINSTALL_PATH=\"unknown\""

ENTRYPOINT_FILES := libinject.c main_tests.c
LIB_FILES := $(filter-out $(ENTRYPOINT_FILES), $(wildcard ./*.c))

configurable_list.pb.c: configurable_list.proto
	$(PROTOC) $(PROTOC_OPTS) --nanopb_out=. configurable_list.proto

tests: main_tests.c $(LIB_FILES)


launcher.preload.so: libinject.c $(LIB_FILES)
	gcc -std=c99 -shared -fPIC -o $@ $^ -I$(NANOPB_DIR) -fvisibility=hidden ${C_BUILD_OPTIONS} \
	 \
    
