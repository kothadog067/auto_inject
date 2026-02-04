FROM registry.ddbuild.io/images/mirror/busybox:1.37.0

LABEL org.opencontainers.image.vendor="Datadog"

ARG LIBRARY_VERSION
ARG TARGETARCH

RUN test -n "$LIBRARY_VERSION" || (echo "INJECT_VERSION not set" && false)

RUN mkdir -p /opt/datadog-packages/datadog-apm-inject/${LIBRARY_VERSION}
RUN mkdir -p /tmp/sources

COPY ./decomposed-${TARGETARCH}/contents/inject/launcher.preload.so /tmp/sources/inject/launcher.preload.so
COPY ./decomposed-${TARGETARCH}/contents/inject/process /tmp/sources/inject/process
COPY ./decomposed-${TARGETARCH}/contents/inject/ld.so.preload /tmp/sources/inject/ld.so.preload

RUN mv /tmp/sources/* /opt/datadog-packages/datadog-apm-inject/${LIBRARY_VERSION}
RUN chmod -R o-w ./opt/datadog-packages/datadog-apm-inject/${LIBRARY_VERSION}
RUN chmod -R g-w ./opt/datadog-packages/datadog-apm-inject/${LIBRARY_VERSION}
RUN ln -s /opt/datadog-packages/datadog-apm-inject/${LIBRARY_VERSION} /opt/datadog-packages/datadog-apm-inject/stable

# Used for system tests
RUN echo "${LIBRARY_VERSION}" > /opt/datadog-packages/datadog-apm-inject/version

FROM registry.ddbuild.io/images/mirror/busybox:1.37.0

ARG UID=10000
RUN addgroup -g 10000 -S datadog && \
    adduser -u ${UID} -S datadog -G datadog
USER ${UID}

COPY --from=0 --chown="datadog:datadog" /opt/datadog-packages /opt/datadog-packages
