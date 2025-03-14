FROM injector-build-container:1 AS build

ARG INJECT_VERSION
RUN test -n "$INJECT_VERSION" || (echo "INJECT_VERSION not set" && false)

COPY . /auto_inject

WORKDIR /auto_inject
RUN make build

WORKDIR /opt/datadog-packages/datadog-apm-inject/${INJECT_VERSION}/inject
RUN cp /auto_inject/src/launcher.preload.so launcher.preload.so
RUN cp /auto_inject/preload_go/bin/process process
RUN echo "/opt/datadog-packages/datadog-apm-inject/${INJECT_VERSION}/inject/launcher.preload.so" > ld.so.preload

WORKDIR /
RUN chmod -R o-w /opt/datadog-packages/datadog-apm-inject/${INJECT_VERSION}
RUN chmod -R g-w /opt/datadog-packages/datadog-apm-inject/${INJECT_VERSION}
RUN ln -s /opt/datadog-packages/datadog-apm-inject/${INJECT_VERSION} /opt/datadog-packages/datadog-apm-inject/stable

FROM public.ecr.aws/docker/library/alpine:latest
ARG UID=10000
RUN addgroup -g 10000 -S datadog && \
    adduser -u ${UID} -S datadog -G datadog
USER ${UID}
COPY --from=build --chown="datadog:datadog" /opt/datadog-packages /opt/datadog-packages
