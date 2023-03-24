#!/bin/bash

source common_build_functions.sh

if [ -z "${PYTHON_PACKAGE_VERSION}" ]; then
  PYTHON_PACKAGE_VERSION=$(curl https://pypi.org/pypi/ddtrace/json | jq --raw-output .info.version)
fi


echo -n $PYTHON_PACKAGE_VERSION > python.version

# Download the megawheel
mkdir -p dd-trace.dir/lib

# Install known compatible pip as default version shipped in Ubuntu (20.0.2)
# does not work.

OUTPUT_DIR=dd-trace.dir DDTRACE_VERSION=$PYTHON_PACKAGE_VERSION ../python/dl_megawheel.sh
# ../python/dl_wheels.py \
#   --python-version=3.11 \
#   --python-version=3.10 \
#   --python-version=3.9 \
#   --python-version=3.8 \
#   --python-version=3.7 \
#   --ddtrace-version=$PYTHON_PACKAGE_VERSION \
#   --arch x86_64 \
#   --platform musllinux_1_1 \
#   --platform manylinux2014 \
#   --output-dir dd-trace.dir/lib \
#   --verbose

cp python.version dd-trace.dir/lib/version

fpm_wrapper "datadog-apm-library-python" "$PYTHON_PACKAGE_VERSION" \
  --input-type dir \
  --chdir=dd-trace.dir/lib \
  --prefix "$LIBRARIES_INSTALL_BASE/python" \
  .=.
