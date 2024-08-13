FROM public.ecr.aws/docker/library/alpine:latest

ARG INJECT_VERSION

RUN mkdir -p /opt/datadog-packages/datadog-apm-inject/${INJECT_VERSION}
RUN mkdir -p /tmp/sources

COPY ./decomposed/contents/inject/launcher.preload.so /tmp/sources/inject/launcher.preload.so
COPY ./decomposed/contents/inject/glibc-launcher.preload.so /tmp/sources/inject/glibc-launcher.preload.so
COPY ./decomposed/contents/inject/musl-launcher.preload.so /tmp/sources/inject/musl-launcher.preload.so
COPY ./decomposed/contents/inject/process /tmp/sources/inject/process
COPY ./decomposed/contents/inject/ld.so.preload /tmp/sources/inject/ld.so.preload

RUN mv /tmp/sources/* /opt/datadog-packages/datadog-apm-inject/${INJECT_VERSION}
RUN chmod -R o-w ./opt/datadog-packages/datadog-apm-inject/${INJECT_VERSION}
RUN chmod -R g-w ./opt/datadog-packages/datadog-apm-inject/${INJECT_VERSION}
RUN ln -s /opt/datadog-packages/datadog-apm-inject/${INJECT_VERSION} /opt/datadog-packages/datadog-apm-inject/stable

FROM public.ecr.aws/docker/library/alpine:latest
COPY --from=0 /opt/datadog-packages /opt/datadog-packages
