all: protobuf


protobuf_c_version=1.5.0

protobuf-c-$(protobuf_c_version).tar.gz:
	curl -L -O https://github.com/protobuf-c/protobuf-c/releases/download/v$(protobuf_c_version)/protobuf-c-$(protobuf_c_version).tar.gz


protobuf: protobuf-c-$(protobuf_c_version).tar.gz
	#rm -Rf protobuf-c-$(protobuf_c_version)
	tar -xzf protobuf-c-$(protobuf_c_version).tar.gz
	cd protobuf-c-$(protobuf_c_version) && CFLAGS="-fpic" ./configure && make
	cp protobuf-c-$(protobuf_c_version)/protobuf-c/.libs/libprotobuf-c.a .
	mkdir -p include/protobuf-c
	cp protobuf-c-$(protobuf_c_version)/protobuf-c/protobuf-c.h include/protobuf-c

clean:
	-@rm *.a
	-@rm -Rf include
	-@rm -Rf protobuf-c-$(protobuf_c_version)
