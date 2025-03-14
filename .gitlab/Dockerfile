# syntax=docker/dockerfile:1
FROM public.ecr.aws/docker/library/alpine:3.21 AS base

ARG TARGETPLATFORM
RUN echo "TARGETPLATFORM: '$TARGETPLATFORM'"
RUN echo `echo $TARGETPLATFORM | cut -d "/" -f 2 `

# Make sure all "make" commands won't try to run a new Docker container
ENV IN_DOCKER=true

RUN apk update && apk add musl-dev gcc make python3 patchelf bash clang18-extra-tools ruff
# for some reason clang-format installation dir is not included in PATH
ENV PATH="$PATH:/usr/lib/llvm18/bin/"

FROM base AS base-libcurl
ARG LIBCURL_VER="8.11.1"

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

FROM base AS base-go
ARG GO_VER="1.24.0"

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

WORKDIR /auto_inject/preload_go
COPY ../preload_go/go.mod ../preload_go/go.sum ./
RUN go mod download

FROM base AS workspace
WORKDIR /auto_inject

COPY --from=base-go /go /go
COPY --from=base-go /usr/local/go /usr/local/go
ENV PATH="$PATH:/go/bin/"
ENV PATH="$PATH:/usr/local/go/bin"
ENV GOPATH=/go/path GOCACHE=/go/cache GOBIN=/go/bin

COPY --from=base-libcurl /usr/lib/libcurl.a /usr/lib/libcurl.a
COPY --from=base-libcurl /usr/include/curl /usr/include/curl

ENV LIBS_BASE_PATH="/usr/lib/"

FROM workspace AS build-lib-init-assets
ARG INJECT_VERSION
RUN test -n "$INJECT_VERSION" || (echo "INJECT_VERSION not set" && false)

COPY . /auto_inject
WORKDIR /auto_inject
RUN make build

WORKDIR /out
RUN cp /auto_inject/src/launcher.preload.so launcher.preload.so
RUN cp /auto_inject/preload_go/bin/process process
RUN echo "/opt/datadog-packages/datadog-apm-inject/${INJECT_VERSION}/inject/launcher.preload.so" > ld.so.preload

FROM build-lib-init-assets AS lib-init-assets
ARG INJECT_VERSION
RUN test -n "$INJECT_VERSION" || (echo "INJECT_VERSION not set" && false)

WORKDIR /opt/datadog-packages/datadog-apm-inject/${INJECT_VERSION}/inject
RUN cp -r /out/* ./

WORKDIR /
RUN chmod -R o-w /opt/datadog-packages/datadog-apm-inject/${INJECT_VERSION}
RUN chmod -R g-w /opt/datadog-packages/datadog-apm-inject/${INJECT_VERSION}
RUN ln -s /opt/datadog-packages/datadog-apm-inject/${INJECT_VERSION} /opt/datadog-packages/datadog-apm-inject/stable
RUN echo "${INJECT_VERSION}" > /opt/datadog-packages/datadog-apm-inject/version

FROM base AS lib-init
ARG UID=10000
RUN addgroup -g 10000 -S datadog && \
    adduser -u ${UID} -S datadog -G datadog
USER ${UID}
COPY --from=lib-init-assets --chown="datadog:datadog" /opt/datadog-packages /opt/datadog-packages

# our default target is just workspace
FROM workspace
