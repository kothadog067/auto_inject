#!/bin/bash

source common_build_functions.sh

if [ -z "${META_PACKAGE_VERSION}" ]; then
  get_next_package_version datadog-apm-library-all META_PACKAGE_VERSION
  META_PACKAGE_VERSION="$META_PACKAGE_VERSION${CI_VERSION_SUFFIX}"
  echo "Next meta package version: $META_PACKAGE_VERSION"
fi

JAVA_PACKAGE_VERSION=$(<java.version)
NODEJS_PACKAGE_VERSION=$(<nodejs.version)
DOTNET_PACKAGE_VERSION=$(<dotnet.version)
PYTHON_PACKAGE_VERSION=$(<python.version)

fpm_wrapper "datadog-apm-library-all" "$META_PACKAGE_VERSION" \
    --input-type empty \
    --depends "datadog-apm-library-java >= $JAVA_PACKAGE_VERSION" \
    --depends "datadog-apm-library-js >= $NODEJS_PACKAGE_VERSION" \
    --depends "datadog-apm-library-dotnet >= $DOTNET_PACKAGE_VERSION" \
    --depends "datadog-apm-library-python >= $PYTHON_PACKAGE_VERSION"
