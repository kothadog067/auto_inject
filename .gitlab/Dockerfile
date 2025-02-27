FROM alpine:3.21

RUN apk update && apk add musl-dev gcc make python3 patchelf bash clang18-extra-tools ruff
# for some reason clang-format installation dir is not included in PATH
ENV PATH="$PATH:/usr/lib/llvm18/bin/"
ARG TARGETPLATFORM
RUN echo "TARGETPLATFORM: '$TARGETPLATFORM'"
RUN echo `echo $TARGETPLATFORM | cut -d "/" -f 2 `
ENV GO_VER=1.24.0
RUN wget https://go.dev/dl/go$GO_VER.linux-`echo $TARGETPLATFORM | cut -d "/" -f 2 `.tar.gz
RUN tar -C /usr/local -xzf ./go$GO_VER.linux-`echo $TARGETPLATFORM | cut -d "/" -f 2 `.tar.gz
ENV PATH="$PATH:/usr/local/go/bin"
RUN go version

# Install go
ENV GOPATH=/go/path GOCACHE=/go/cache GOBIN=/go/bin
RUN go install golang.org/x/tools/cmd/goimports@latest
RUN go install honnef.co/go/tools/cmd/staticcheck@latest
RUN go install github.com/matryer/moq@latest

# TODO: copy .mod file and install dependencies
COPY ../preload_go/go.mod ../preload_go/go.sum ./
RUN go mod download
ENV PATH="$PATH:/go/bin/"

# Make sure all "make" commands won't try to run a new Docker container
ENV IN_DOCKER=true
