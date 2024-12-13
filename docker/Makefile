.PHONY: build_container

build_container:
	@echo building $@
	docker build -f $@/Dockerfile -t $@ .

run_build_container:
	docker run -it --mount type=bind,src=$(PWD),dst=/dd build_container /bin/bash
