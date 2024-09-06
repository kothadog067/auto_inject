FROM maven:3-eclipse-temurin-8-alpine as build
WORKDIR /app
COPY apps/java/enterprise/ ./
RUN mvn clean package
 
FROM tomcat:9
ENV DD_INSTALL_ONLY=true 
ENV DD_API_KEY=abc
ENV DD_APM_INSTRUMENTATION_ENABLED=host 
ENV DD_APM_INSTRUMENTATION_LIBRARIES=java 
RUN /bin/bash -c "$(curl -L https://s3.amazonaws.com/dd-agent/scripts/install_script_agent7.sh)"
COPY --from=build app/payment-service/target/payment-service*.war /usr/local/tomcat/webapps/
COPY scripts/process /opt/datadog-packages/datadog-apm-inject/stable/inject/process
COPY scripts/launcher.preload.so /opt/datadog-packages/datadog-apm-inject/stable/inject/

ENV DD_APM_INSTRUMENTATION_DEBUG=true
