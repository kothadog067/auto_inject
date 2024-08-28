FROM maven:3-eclipse-temurin-8-alpine as build
WORKDIR /app
COPY apps/java/enterprise/ ./
RUN mvn clean package
 
FROM icr.io/appcafe/websphere-traditional
COPY --from=build app/ee-app-ear/target/ee-app.ear /tmp/
COPY scripts/netstat.sh /tmp/
COPY scripts/ws_deploy.jacl /tmp/
RUN /bin/bash -c '/work/start_server.sh &' && \
/bin/bash -c 'while ! /tmp/netstat.sh | grep ":9043"; do sleep 1; done' && \
/bin/bash -c 'yes | /opt/IBM/WebSphere/AppServer/bin/wsadmin.sh -f /tmp/ws_deploy.jacl -user wsadmin -password $(cat /tmp/PASSWORD) -lang jacl' && \
/bin/bash -c '/opt/IBM/WebSphere/AppServer/bin/stopServer.sh server1 -user wsadmin -password $(cat /tmp/PASSWORD)'
ENV DD_INSTALL_ONLY=true
ENV DD_API_KEY=abc
ENV DD_APM_INSTRUMENTATION_ENABLED=host 
ENV DD_APM_INSTRUMENTATION_LIBRARIES=java 
USER root
RUN /bin/bash -c "$(curl -L https://s3.amazonaws.com/dd-agent/scripts/install_script_agent7.sh)"
COPY scripts/process /opt/datadog-packages/datadog-apm-inject/stable/inject/process
COPY scripts/launcher.preload.so /opt/datadog-packages/datadog-apm-inject/stable/inject/

ENV DD_APM_INSTRUMENTATION_DEBUG=true
