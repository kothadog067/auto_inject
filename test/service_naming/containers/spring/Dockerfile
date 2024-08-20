FROM maven:3-eclipse-temurin-17-alpine as build
WORKDIR /app
COPY apps/java/spring/ ./
RUN mvn clean package

FROM eclipse-temurin:17
COPY --from=build app/target/test-boot-0.0.1-SNAPSHOT.jar /app/app.jar
ENV DD_INSTALL_ONLY=true
ENV DD_API_KEY=abc
ENV DD_APM_INSTRUMENTATION_ENABLED=host
ENV DD_APM_INSTRUMENTATION_LIBRARIES=java
USER root
RUN /bin/bash -c "$(curl -L https://s3.amazonaws.com/dd-agent/scripts/install_script_agent7.sh)"
COPY scripts/process /opt/datadog-packages/datadog-apm-inject/stable/inject/process
EXPOSE 8080
ENTRYPOINT ["java","-jar","/app/app.jar"]
