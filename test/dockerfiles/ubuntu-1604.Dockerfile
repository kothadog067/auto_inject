FROM ubuntu:16.04

WORKDIR /src
ARG OUT_DIR=output

RUN apt update && apt install -y gcc build-essential curl git make python3
ARG TARGETPLATFORM
RUN echo "TARGETPLATFORM: '$TARGETPLATFORM'"
# get the second part of the target platform (linux/<arch>)
RUN echo "`echo $TARGETPLATFORM | cut -d "/" -f 2 `"

#TODO: Parameterize go version (ARG GO_VER=1.21.7)!
RUN curl -L -o go.tgz https://golang.org/dl/go1.21.7.linux-`echo $TARGETPLATFORM | cut -d "/" -f 2 `.tar.gz
RUN tar -C /usr/local -xzf go.tgz
ENV PATH="/usr/local/go/bin:/root/go/bin/:$PATH"
# Add only required files to improve caching
ADD ./ /src/

WORKDIR /src/
ENV INSTALL_PATH=/opt/datadog/apm
# run make in bash https://github.com/moby/moby/issues/7281#issuecomment-50489361
RUN ["/bin/bash", "-c", "make build OUT_DIR=$OUT_DIR"]
RUN ls -al ./$OUT_DIR

RUN cp ./$OUT_DIR/* /