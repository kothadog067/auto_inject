#!/bin/bash

source common_build_functions.sh

if [ -z "${NODEJS_PACKAGE_VERSION}" ]; then
  NODEJS_PACKAGE_VERSION=$(npm show dd-trace version)
fi

echo -n $NODEJS_PACKAGE_VERSION > auto_inject-node.version

# Extract package to a dir to make changes
fpm --input-type npm \
  --npm-package-name-prefix "" \
  --output-type dir --prefix "" \
  --version "$NODEJS_PACKAGE_VERSION" \
  --name dd-trace dd-trace

cp auto_inject-node.version dd-trace.dir/lib/version

# Build packages
fpm_wrapper "datadog-apm-library-js" "$NODEJS_PACKAGE_VERSION" \
  --input-type dir \
  --chdir=dd-trace.dir/lib \
  --prefix "$LIBRARIES_INSTALL_BASE/nodejs" \
  .=.
