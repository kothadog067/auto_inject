#!/bin/bash

source common_build_functions.sh

if [ -z "${JAVA_PACKAGE_VERSION}" ]; then
  curl --location --fail --output dd-java-agent.jar https://dtdg.co/latest-java-tracer
  JAVA_PACKAGE_VERSION=$(java -jar dd-java-agent.jar | grep --only-matching "^[0-9\.]*")
else
  curl --location --fail \
  --output dd-java-agent.jar \
  "https://repo1.maven.org/maven2/com/datadoghq/dd-java-agent/$JAVA_PACKAGE_VERSION/dd-java-agent-$JAVA_PACKAGE_VERSION.jar"
fi

echo -n $JAVA_PACKAGE_VERSION > auto_inject-java.version

# Build packages
fpm_wrapper "datadog-apm-library-java" "$JAVA_PACKAGE_VERSION" \
    --input-type dir \
    dd-java-agent.jar="$LIBRARIES_INSTALL_BASE/java/dd-java-agent.jar" \
    auto_inject-java.version="$LIBRARIES_INSTALL_BASE/java/version"
