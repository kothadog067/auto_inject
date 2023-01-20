#!/bin/bash

source common_build_functions.sh

if [ -z "${META_PACKAGE_VERSION}" ]; then
  ## TODO determine next version from repo metadata
  META_PACKAGE_VERSION=0.1
fi

JAVA_PACKAGE_VERSION=$(<java.version)
NODEJS_PACKAGE_VERSION=$(<nodejs.version)
DOTNET_PACKAGE_VERSION=$(<dotnet.version)

fpm_wrapper "datadog-apm-library-all" "$META_PACKAGE_VERSION" \
    --input-type empty \
    --depends "datadog-apm-library-java >= $JAVA_PACKAGE_VERSION" \
    --depends "datadog-apm-library-nodejs >= $NODEJS_PACKAGE_VERSION" \
    --depends "datadog-apm-library-dotnet >= $DOTNET_PACKAGE_VERSION"
