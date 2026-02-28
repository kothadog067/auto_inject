#----------------------------------------------------#
# Versions
#----------------------------------------------------#

# https://alpinelinux.org/downloads/
FROM alpine:3.23.0

# https://go.dev/dl/
ARG GO_VER="1.25.5"
# https://github.com/dvidelabs/flatcc
ARG FLATCC_COMMIT="47af7e601f511e80bcb85f28adf06af27c6a6b00"
# https://github.com/DataDog/dd-policy-engine
ARG DD_POLICIES_VER=v0.1.3

#----------------------------------------------------#

RUN apk update && apk add musl-dev gcc make python3 patchelf bash clang18-extra-tools ruff perl \
	# AddressSanitizer (ASan) dependencies
	llvm clang lld compiler-rt llvm-libunwind \
	# PCRE2 for regex matching in tests
	pcre2-dev \
	# cmake and git are needed to build flatcc compiler
	cmake git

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

COPY ../preload_go/go.mod ../preload_go/go.sum ./
RUN go mod download
ENV PATH="$PATH:/go/bin/"

# Make sure all "make" commands won't try to run a new Docker container
ENV IN_DOCKER=true

# Add flatcc (FlatBuffers C compiler and runtime headers)
# The flatcc runtime objects are already included in libpolicies.a from dd-policy-engine.
# We only need the flatcc compiler binary (for schema codegen) and runtime headers.
WORKDIR /tmp
RUN git clone https://github.com/dvidelabs/flatcc.git /tmp/flatcc && \
	cd /tmp/flatcc && git checkout ${FLATCC_COMMIT} && \
	cmake -DFLATCC_TEST=OFF -DFLATCC_CXX_TEST=OFF -DFLATCC_REFLECTION=OFF . && \
	make -j$(nproc) flatcc && \
	install -m 755 bin/flatcc /usr/local/bin/flatcc && \
	cp -r include/flatcc /usr/local/include/ && \
	rm -rf /tmp/flatcc
# verify flatcc installed successfully
RUN flatcc --version

# add dd-policies-engine
ARG DD_POLICIES_TAR=libpolicies-linux-$TARGETARCH.tar.gz
ARG DD_POLICIES_LIB="https://github.com/DataDog/dd-policy-engine/releases/download/${DD_POLICIES_VER}/${DD_POLICIES_TAR}"
RUN wget ${DD_POLICIES_LIB} && \
	tar -xvf ./${DD_POLICIES_TAR} && \
	install -d /usr/local/include /usr/local/lib && cp -a /tmp/libpolicies/include/* /usr/local/include/ && cp -a /tmp/libpolicies/lib/* /usr/local/lib/

