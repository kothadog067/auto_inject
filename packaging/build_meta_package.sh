#!/bin/bash

source common_build_functions.sh

if [ -z "${META_PACKAGE_VERSION}" ]; then
  get_next_package_version datadog-apm-library-all META_PACKAGE_VERSION
  META_PACKAGE_VERSION="$META_PACKAGE_VERSION${CI_VERSION_SUFFIX}"
  echo "Next meta package version: $META_PACKAGE_VERSION"
fi

echo -n $META_PACKAGE_VERSION > auto_inject-all.version

get_current_package_version datadog-apm-library-java CURRENT_JAVA_VERSION
get_current_package_version datadog-apm-library-js CURRENT_JS_VERSION
get_current_package_version datadog-apm-library-dotnet CURRENT_DOTNET_VERSION
get_current_package_version datadog-apm-library-python CURRENT_PYTHON_VERSION

PACKAGE_INFO=$(apt-cache show datadog-apm-library-all)

EXISTING_JAVA_VERSION=$(echo $PACKAGE_INFO | grep --only-matching -P "datadog-apm-library-java \K[^\)]*" | cut -c 5-)
EXISTING_JS_VERSION=$(echo $PACKAGE_INFO | grep --only-matching -P "datadog-apm-library-js \K[^\)]*" | cut -c 5-)
EXISTING_DOTNET_VERSION=$(echo $PACKAGE_INFO | grep --only-matching -P "datadog-apm-library-dotnet \K[^\)]*" | cut -c 5-)
EXISTING_PYTHON_VERSION=$(echo $PACKAGE_INFO | grep --only-matching -P "datadog-apm-library-python \K[^\)]*" | cut -c 5-)

echo "Current Java version: $CURRENT_JAVA_VERSION"
echo "Java version in library-all package $EXISTING_JAVA_VERSION"
echo "Current js version: $CURRENT_JS_VERSION"
echo "JS version in library-all package $EXISTING_JS_VERSION"
echo "Current dotnet version: $CURRENT_DOTNET_VERSION"
echo "Dotnet version in library-all package $EXISTING_DOTNET_VERSION"
echo "Current python version: $CURRENT_PYTHON_VERSION"
echo "Python version in library-all package $EXISTING_PYTHON_VERSION"

if [ $CURRENT_JAVA_VERSION != $EXISTING_JAVA_VERSION ] || \
  [ $CURRENT_JS_VERSION != $EXISTING_JS_VERSION ] || \
  [ $CURRENT_DOTNET_VERSION != $EXISTING_DOTNET_VERSION ] || \
  [ $CURRENT_PYTHON_VERSION != $EXISTING_PYTHON_VERSION ]
then
  fpm_wrapper "datadog-apm-library-all" "$META_PACKAGE_VERSION" \
      --input-type empty \
      --depends "datadog-apm-library-java >= $CURRENT_JAVA_VERSION" \
      --depends "datadog-apm-library-js >= $CURRENT_JS_VERSION" \
      --depends "datadog-apm-library-dotnet >= $CURRENT_DOTNET_VERSION" \
      --depends "datadog-apm-library-python >= $CURRENT_PYTHON_VERSION"
else
  echo "All versions are unchanged. Not creating a new package"
fi
