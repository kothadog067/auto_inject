#!/bin/bash

source common_build_functions.sh

if [ -z "${ALL_PACKAGE_VERSION}" ]; then
  if echo "$CI_COMMIT_TAG" | grep -E "^all-" ; then
    ALL_PACKAGE_VERSION="${CI_COMMIT_TAG#*-}"
  else
    echo "ALL_PACKAGE_VERSION not available as an environment variable or as a commit tag"
    exit_error
  fi
fi

echo -n "$ALL_PACKAGE_VERSION" > auto_inject-all.version

get_current_package_version datadog-apm-library-java CURRENT_JAVA_VERSION
get_current_package_version datadog-apm-library-js CURRENT_JS_VERSION
get_current_package_version datadog-apm-library-dotnet CURRENT_DOTNET_VERSION
get_current_package_version datadog-apm-library-python CURRENT_PYTHON_VERSION
get_current_package_version datadog-apm-library-ruby CURRENT_RUBY_VERSION

PACKAGE_INFO=$(apt-cache show datadog-apm-library-all)

EXISTING_JAVA_VERSION=$(echo "$PACKAGE_INFO" | grep --only-matching -P "datadog-apm-library-java \K[^\)]*" | head -n1 | cut -c 5-)
EXISTING_JS_VERSION=$(echo "$PACKAGE_INFO" | grep --only-matching -P "datadog-apm-library-js \K[^\)]*" | head -n1 | cut -c 5-)
EXISTING_DOTNET_VERSION=$(echo "$PACKAGE_INFO" | grep --only-matching -P "datadog-apm-library-dotnet \K[^\)]*" | head -n1 | cut -c 5-)
EXISTING_PYTHON_VERSION=$(echo "$PACKAGE_INFO" | grep --only-matching -P "datadog-apm-library-python \K[^\)]*" | head -n1 | cut -c 5-)
EXISTING_RUBY_VERSION=$(echo "$PACKAGE_INFO" | grep --only-matching -P "datadog-apm-library-ruby \K[^\)]*" | head -n1 | cut -c 5-)

echo "java version: $EXISTING_JAVA_VERSION -> $CURRENT_JAVA_VERSION"
echo "js version: $EXISTING_JS_VERSION -> $CURRENT_JS_VERSION"
echo "dotnet version: $EXISTING_DOTNET_VERSION -> $CURRENT_DOTNET_VERSION"
echo "python version: $EXISTING_PYTHON_VERSION -> $CURRENT_PYTHON_VERSION"
echo "ruby version: $EXISTING_RUBY_VERSION -> $CURRENT_RUBY_VERSION"

fpm_wrapper "datadog-apm-library-all" "$ALL_PACKAGE_VERSION" \
    --input-type empty \
    --url "https://docs.datadoghq.com/tracing/trace_collection/library_injection_local/" \
    --description "Datadog APM client libraries" \
    --depends "datadog-apm-library-java >= $CURRENT_JAVA_VERSION" \
    --depends "datadog-apm-library-js >= $CURRENT_JS_VERSION" \
    --depends "datadog-apm-library-dotnet >= $CURRENT_DOTNET_VERSION" \
    --depends "datadog-apm-library-python >= $CURRENT_PYTHON_VERSION" \
    --depends "datadog-apm-library-ruby >= $CURRENT_RUBY_VERSION"
