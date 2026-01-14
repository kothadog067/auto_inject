# Dockerfile for Docker Bake - outputs injector artifacts to a local folder
FROM build-container AS builder

ARG INJECT_VERSION="dev"
ARG INSTALL_PATH="/opt/datadog-packages/datadog-apm-inject/dev"

WORKDIR /work
COPY . .

# Build C injector
RUN cd src && \
    OUT_DIR=. make build INJECT_VERSION="${INJECT_VERSION}" INSTALL_PATH="${INSTALL_PATH}"

# Build Go preload
RUN cd preload_go && \
    make build INSTALL_PATH="${INSTALL_PATH}" INJECT_VERSION="${INJECT_VERSION}"

# Create a clean output directory and collect all artifacts
RUN mkdir -p /artifacts && \
    cp src/launcher.preload.so /artifacts/ && \
    cp preload_go/bin/process /artifacts/ && \
    cp preload_go/bin/auto_inject_runc /artifacts/ && \
    cp preload_go/bin/telemetry_forwarder /artifacts/

FROM scratch AS artifacts
COPY --from=builder /artifacts/* /
