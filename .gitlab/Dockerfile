#----------------------------------------------------#
# Versions
#----------------------------------------------------#

# https://alpinelinux.org/downloads/
FROM alpine:3.22.1

# https://go.dev/dl/
ARG GO_VER="1.25.1"
# https://curl.se/download.html
ARG LIBCURL_VER="8.16.0"
# https://github.com/cesanta/mjson/releases
ARG LIBMJSON_VER="1.2.7"
# https://www.kernel.org/pub/linux/utils/util-linux/
ARG UTIL_LINUX_VER="2.41"

#----------------------------------------------------#

RUN apk update && apk add musl-dev gcc make python3 patchelf bash clang18-extra-tools ruff perl
# for some reason clang-format installation dir is not included in PATH
ENV PATH="$PATH:/usr/lib/llvm18/bin/"
ARG TARGETPLATFORM
RUN echo "TARGETPLATFORM: '$TARGETPLATFORM'"
RUN echo `echo $TARGETPLATFORM | cut -d "/" -f 2 `

# Download & Install GO
RUN wget https://go.dev/dl/go$GO_VER.linux-`echo $TARGETPLATFORM | cut -d "/" -f 2 `.tar.gz
RUN tar -C /usr/local -xzf ./go$GO_VER.linux-`echo $TARGETPLATFORM | cut -d "/" -f 2 `.tar.gz
ENV PATH="$PATH:/usr/local/go/bin"
# verify go installed succesfully (othwerwise the docker build will fail)
RUN go version

# Install go
ENV GOPATH=/go/path GOCACHE=/go/cache GOBIN=/go/bin
RUN go install golang.org/x/tools/cmd/goimports@latest
RUN go install honnef.co/go/tools/cmd/staticcheck@latest
RUN go install github.com/matryer/moq@latest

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
	--disable-manual --disable-docs --disable-basic-auth \
	--disable-bearer-auth --disable-digest-auth --disable-kerberos-auth \
	--disable-negotiate-auth --disable-aws --disable-ntlm --disable-tls-srp \
	--disable-cookies --disable-http-auth --disable-doh --disable-mime \
	--disable-form-api --disable-dateparse --disable-netrc --disable-sha512-256 \
	--disable-dnsshuffle --disable-alt-svc --disable-hsts --disable-websockets \
	--disable-threaded-resolver \
	--without-ssl --without-zlib \
	--without-brotli --without-zstd --without-ca-bundle \
	--without-ca-embed --without-libpsl --without-libgsasl \
	--without-librtmp --without-winidn --without-apple-idn \
	--without-libidn2 --without-nghttp2 --without-ngtcp2 \
	--without-openssl-quic --without-nghttp3 --without-quiche \
	--without-msh3 --without-libuv \
	--disable-versioned-symbols"

# This was a workaround for older GCC
# NO_OUTLINE_ATOMICS := $(shell if echo "" | gcc -mno-outline-atomics -x c -c -o /dev/null - 2>/dev/null; then \
#     echo "-mno-outline-atomics"; \
#   else \
#     echo ""; \
#   fi)
ARG CURL_CFLAGS="-std=c99 -fPIC -O0"
WORKDIR /tmp
RUN wget $CURL_DOWNLOAD_URL
RUN tar -xvf $CURL_TARBALL

RUN cd $CURL_SRC_FILE && ./configure $CURL_CONFIGURE_FLAGS CFLAGS="$CURL_CFLAGS" && \
	make -j$(nproc) && \
	make install && \
	cd .. && rm -rf $CURL_SRC_FILE $CURL_TARBALL

# libcurl.a should now be located at /usr/lib/libcurl.a
# verify libcurl installed succesfully (othwerwise the docker build will fail)
RUN ls -al /usr/lib/libcurl.a
ENV LIBS_BASE_PATH="/usr/lib/"

## Add mjson
ARG MJSON_CFLAGS="-std=c99 -fPIC -O0 -include alloca.h -fvisibility=hidden"
RUN wget https://github.com/cesanta/mjson/archive/refs/tags/${LIBMJSON_VER}.tar.gz
RUN tar -xvf ${LIBMJSON_VER}.tar.gz
RUN cd mjson-${LIBMJSON_VER}/src \
	&& gcc -c mjson.c -o mjson.o ${MJSON_CFLAGS} \
	&& ar rcs libmjson.a mjson.o \
	&& cp libmjson.a /usr/lib/ \
	&& cp mjson.h /usr/include/

# Add util-linux
RUN apk add linux-headers
ARG UTIL_LINUX_SRC_FILE=util-linux-$UTIL_LINUX_VER
ARG UTIL_LINUX_TARBALL=$UTIL_LINUX_SRC_FILE.tar.xz
ARG UTIL_LINUX_DOWNLOAD_URL=https://www.kernel.org/pub/linux/utils/util-linux/v$UTIL_LINUX_VER/$UTIL_LINUX_TARBALL
ARG UTIL_LINUX_CONFIGURE_FLAGS="--enable-static --disable-shared \
	--disable-all-programs --enable-libuuid"
ARG UTIL_LINUX_CFLAGS="-std=c99 -fPIC -O0 -fvisibility=hidden"
WORKDIR /tmp
RUN wget $UTIL_LINUX_DOWNLOAD_URL
RUN tar -xvf $UTIL_LINUX_TARBALL
RUN cd $UTIL_LINUX_SRC_FILE && ./configure $UTIL_LINUX_CONFIGURE_FLAGS CFLAGS="$UTIL_LINUX_CFLAGS" && \
	sed -i '/#define HAVE_LIBPTHREAD 1/d' config.h && \
	make -j$(nproc) && \
	make install && \
	cd .. && rm -rf $UTIL_LINUX_SRC_FILE $UTIL_LINUX_TARBALL
# verify util-linux installed succesfully (othwerwise the docker build will fail)
RUN ls -al /usr/lib/libuuid.a

# Add flatcc
RUN apk add cmake ninja-build git clang-dev
ARG FLATCC_COMMIT_ID=47af7e6
RUN cd ~ && git clone https://github.com/dvidelabs/flatcc.git && cd flatcc && git reset --hard $FLATCC_COMMIT_ID && scripts/initbuild.sh make-concurrent && ./scripts/build.sh
RUN cp ~/flatcc/bin/flatcc /usr/bin/
RUN cp -r ~/flatcc/include/flatcc /usr/include/

# Add flatbuffers
RUN apk add flatbuffers flatbuffers-dev
