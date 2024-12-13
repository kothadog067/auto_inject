include ./Makefile.env

RUNTIME_DUMMY := dd-runtime.so
CODE_VARS += "-DRUNTIME_DUMMY=\"$(RUNTIME_DUMMY)\""
INCLUDES := -I$(MAKEFILE_PWD)include/
SO_TO_RM += $(RUNTIME_DUMMY)

.PHONY: runtime-dummy

runtime-dummy:
	@echo ""
	@echo -n "[i] compiling into $(RUNTIME_DUMMY): "
	@gcc -shared -fPIC $(MAKEFILE_PWD)detect-runtime-dummy/dd-runtime.c -o ./dd-runtime.so $(INCLUDES)
	@echo ${GREEN}DONE$(NC)
