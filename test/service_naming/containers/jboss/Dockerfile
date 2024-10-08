FROM maven:3-eclipse-temurin-8-alpine as build
WORKDIR /app
COPY apps/java/enterprise/ ./
RUN mvn clean package
 
FROM quay.io/wildfly/wildfly:26.1.2.Final
COPY --from=build app/ee-app-ear/target/ee-app.ear /tmp/
COPY scripts/netstat.sh /tmp/
RUN /bin/bash -c '$JBOSS_HOME/bin/standalone.sh &' && \ 
/bin/bash -c 'while ! /tmp/netstat.sh | grep "127.0.0.1:9990"; do sleep 1; done' && \
/bin/bash -c '$JBOSS_HOME/bin/jboss-cli.sh --connect --command="deploy /tmp/ee-app.ear"' && \
/bin/bash -c '$JBOSS_HOME/bin/jboss-cli.sh --connect --command=":shutdown"'
ENV DD_INSTALL_ONLY=true 
ENV DD_API_KEY=abc
ENV DD_APM_INSTRUMENTATION_ENABLED=host 
ENV DD_APM_INSTRUMENTATION_LIBRARIES=java 
USER root
RUN /bin/bash -c "$(curl -L https://s3.amazonaws.com/dd-agent/scripts/install_script_agent7.sh)"
COPY scripts/process /opt/datadog-packages/datadog-apm-inject/stable/inject/
COPY scripts/launcher.preload.so /opt/datadog-packages/datadog-apm-inject/stable/inject/

ENV DD_APM_INSTRUMENTATION_DEBUG=true
