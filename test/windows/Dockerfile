ARG BASE_IMAGE
FROM ${BASE_IMAGE}

COPY apps apps

# Install ddog packages
RUN & datadog-installer install "oci://install.datadoghq.com/apm-library-java-package:latest"

RUN scoop bucket add java
RUN scoop install java/openjdk

# Build sample apps
RUN cd C:\\apps\\java; javac HelloWorld.java
RUN cd C:\\apps\\java; javac kafka\\tools\\FakeClass.java
