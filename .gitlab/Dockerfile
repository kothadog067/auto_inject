#----------------------------------------------------#
# Versions
#----------------------------------------------------#

# https://alpinelinux.org/downloads/
FROM registry.ddbuild.io/images/mirror/alpine:3.23.0

# https://go.dev/dl/
ARG GO_VER="1.25.6"
# https://curl.se/download.html
ARG LIBCURL_VER="8.17.0"
# https://github.com/cesanta/mjson/releases
ARG LIBMJSON_VER="1.2.7"
# https://github.com/DataDog/dd-policy-engine
ARG DD_POLICIES_VER=v0.1.7

#----------------------------------------------------#

RUN apk update && apk add musl-dev gcc make python3 patchelf bash clang18-extra-tools ruff perl \
	# AddressSanitizer (ASan) dependencies
	llvm clang lld compiler-rt llvm-libunwind \
	# PCRE2 for regex matching in tests
	pcre2-dev

# for some reason clang-format installation dir is not included in PATH
ENV PATH="$PATH:/usr/lib/llvm18/bin/"
ARG TARGETARCH
RUN echo "Running on: '${TARGETARCH}'"

# Download & Install GO
RUN wget https://go.dev/dl/go$GO_VER.linux-$TARGETARCH.tar.gz
RUN tar -C /usr/local -xzf ./go$GO_VER.linux-$TARGETARCH.tar.gz
ENV PATH="$PATH:/usr/local/go/bin"
# verify go installed succesfully (othwerwise the docker build will fail)
RUN go version

# Install go
ENV GOPATH=/go/path GOCACHE=/go/cache GOBIN=/go/bin
RUN go install golang.org/x/tools/cmd/goimports@latest
RUN go install honnef.co/go/tools/cmd/staticcheck@latest
RUN go install github.com/matryer/moq@latest
RUN CGO_ENABLED=0 go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.4.0

COPY ../preload_go/go.mod ../preload_go/go.sum ./
RUN go mod download
ENV PATH="$PATH:/go/bin/"

# Make sure all "make" commands won't try to run a new Docker container
ENV IN_DOCKER=true

# Add libcurl
ARG CURL_SRC_FILE=curl-$LIBCURL_VER
ARG CURL_TARBALL=$CURL_SRC_FILE.tar.gz
ARG CURL_DOWNLOAD_URL=https://curl.se/download/$CURL_TARBALL
ARG CURL_CONFIGURE_FLAGS="--disable-shared --enable-static \
	--prefix=/usr \
	--disable-curldebug --disable-ares --disable-rt --disable-httpsrr \
	--disable-ech --disable-dependency-tracking --disable-largefile \
	--disable-ftp --disable-file --disable-ipfs --disable-ldap \
	--disable-ldaps --disable-rtsp --disable-proxy --disable-dict \
	--disable-telnet --disable-tftp --disable-pop3 --disable-imap \
	--disable-smb --disable-smtp --disable-gopher --disable-mqtt \
	--disable-manual --disable-docs --disable-http-auth \
	--disable-tls-srp --disable-cookies --disable-doh --disable-mime \
	--disable-form-api --disable-dateparse --disable-netrc --disable-sha512-256 \
	--disable-dnsshuffle --disable-alt-svc --disable-hsts --disable-websockets \
	--disable-threaded-resolver --disable-libcurl-option --disable-pthreads \
	--disable-get-easy-options --disable-http2 --disable-multi --disable-progress-meter \
	--disable-verbose --disable-versioned-symbols \
	--without-ssl --without-zlib --without-brotli --without-zstd --without-ca-bundle \
	--without-ca-embed --without-libpsl --without-libgsasl --without-librtmp \
	--without-winidn --without-apple-idn --without-libidn2 \
	--without-ngtcp2 --without-openssl-quic --without-nghttp3 --without-quiche \
	--without-msh3 --without-libuv --without-ca-path"

# This was a workaround for older GCC
# NO_OUTLINE_ATOMICS := $(shell if echo "" | gcc -mno-outline-atomics -x c -c -o /dev/null - 2>/dev/null; then \
#     echo "-mno-outline-atomics"; \
#   else \
#     echo ""; \
#   fi)
ARG CURL_CFLAGS="-std=c23 -fPIC -Os -ffunction-sections -fdata-sections"
WORKDIR /tmp
RUN wget $CURL_DOWNLOAD_URL
RUN tar -xvf $CURL_TARBALL

RUN cd $CURL_SRC_FILE && ./configure $CURL_CONFIGURE_FLAGS CFLAGS="$CURL_CFLAGS" && \
	make -j$(nproc) && \
	make install && \
	cd ..

# libcurl.a should now be located at /usr/lib/libcurl.a
# verify libcurl installed succesfully (othwerwise the docker build will fail)
RUN ls -al /usr/lib/libcurl.a
ENV LIBS_BASE_PATH="/usr/lib/"

## Add mjson
ARG MJSON_CFLAGS="-std=c23 -fPIC -Os -include alloca.h -fvisibility=hidden"
RUN wget https://github.com/cesanta/mjson/archive/refs/tags/${LIBMJSON_VER}.tar.gz
RUN tar -xvf ${LIBMJSON_VER}.tar.gz
RUN cd mjson-${LIBMJSON_VER}/src \
	&& gcc -c mjson.c -o mjson.o ${MJSON_CFLAGS} \
	&& ar rcs libmjson.a mjson.o \
	&& cp libmjson.a /usr/lib/ \
	&& cp mjson.h /usr/include/

# add dd-policies-engine
ARG DD_POLICIES_TAR=libpolicies-linux-$TARGETARCH.tar.gz
ARG DD_POLICIES_LIB="https://github.com/DataDog/dd-policy-engine/releases/download/${DD_POLICIES_VER}/${DD_POLICIES_TAR}"
RUN wget ${DD_POLICIES_LIB} && \
	tar -xvf ./${DD_POLICIES_TAR} && \
	install -d /usr/local/include /usr/local/lib && cp -a /tmp/libpolicies/include/* /usr/local/include/ && cp -a /tmp/libpolicies/lib/* /usr/local/lib/


# add datadog-package to build OCI package
COPY --from=registry.ddbuild.io/ci/datadog-packages/artifact@sha256:6e746724c68841b49456f69675f8cd45812097b332d6ca94133ce79729e32211 /datadog-package /usr/local/bin/
