FROM python:3
WORKDIR /app
COPY apps/python/simple/. /app/test_app/.

ENV DD_INSTALL_ONLY=true
ENV DD_API_KEY=abc
ENV DD_APM_INSTRUMENTATION_ENABLED=host
ENV DD_APM_INSTRUMENTATION_LIBRARIES=python
USER root
RUN /bin/bash -c "$(curl -L https://s3.amazonaws.com/dd-agent/scripts/install_script_agent7.sh)"
COPY scripts/process /opt/datadog-packages/datadog-apm-inject/stable/inject/process

EXPOSE 8080
CMD ["python", "-m", "test_app"]
