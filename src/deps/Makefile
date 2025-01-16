all: artifacts artifacts/usr/lib/libcurl.a artifacts/usr/lib/libprotobuf-c.a
destdir=$(shell pwd)/artifacts

artifacts:
	mkdir artifacts

## libcurl
libcurl_version=8.11.1
curl_tarball=curl-$(libcurl_version).tar.gz
curl_src=curl-$(libcurl_version)
curl_configure_flags= --disable-shared --enable-static \
	--prefix=/usr \
	--disable-curldebug --disable-ares --disable-rt --disable-httpsrr \
	--disable-ech --disable-dependency-tracking --disable-largefile \
	--disable-ftp --disable-file --disable-ipfs --disable-ldap \
	--disable-ldaps --disable-rtsp --disable-proxy --disable-dict \
	--disable-telnet --disable-tftp --disable-pop3 --disable-imap \
	--disable-smb --disable-smtp --disable-gopher --disable-mqtt \
	--disable-manual --disable-docs --disable-pthreads --disable-basic-auth \
	--disable-bearer-auth --disable-digest-auth --disable-kerberos-auth \
	--disable-negotiate-auth --disable-aws --disable-ntlm --disable-tls-srp \
	--disable-cookies --disable-http-auth --disable-doh --disable-mime \
	--disable-form-api --disable-dateparse --disable-netrc --disable-sha512-256 \
	--disable-dnsshuffle --disable-alt-svc --disable-hsts --disable-websockets \
	--disable-threaded-resolver \
	--without-ssl --without-hyper --without-zlib \
	--without-brotli --without-zstd --without-ca-bundle \
	--without-ca-embed --without-libpsl --without-libgsasl \
	--without-librtmp --without-winidn --without-apple-idn \
	--without-libidn2 --without-nghttp2 --without-ngtcp2 \
	--without-openssl-quic --without-nghttp3 --without-quiche \
	--without-msh3 --without-libuv
curl_CFLAGS=-fPIC

$(curl_tarball):
	curl -L -O https://curl.se/download/curl-$(libcurl_version).tar.gz

$(curl_src): $(curl_tarball)
	tar -xzf $(curl_tarball)


artifacts/usr/lib/libcurl.a: $(curl_src)
	cd $(curl_src) && CFLAGS="$(curl_CFLAGS)" ./configure $(curl_configure_flags)
	cd $(curl_src) && make install DESTDIR=$(destdir)


## protobuf
protobuf_c_version=1.5.0
protobuf_c_tarball=protobuf-c-$(protobuf_c_version).tar.gz
protobuf_c_src=protobuf-c-$(protobuf_c_version)
protobuf_c_configure_flags=--prefix=/usr --enable-shared=no
protobuf_c_CFLAGS=-fPIC

$(protobuf_c_tarball):
	curl -L -O https://github.com/protobuf-c/protobuf-c/releases/download/v$(protobuf_c_version)/protobuf-c-$(protobuf_c_version).tar.gz

$(protobuf_c_src): $(protobuf_c_tarball)
	tar -xzf $(protobuf_c_tarball)

artifacts/usr/lib/libprotobuf-c.a: $(protobuf_c_src)
	cd $(protobuf_c_src) && CFLAGS="$(protobuf_CFLAGS)" ./configure $(protobuf_c_configure_flags)
	cd $(protobuf_c_src) && make install DESTDIR=$(destdir)

clean:
	rm -Rf artifacts
	rm -Rf $(curl_src) $(protobuf_c_src)
