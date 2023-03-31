#!/bin/bash

source common_build_functions.sh

if [ -z "${PYTHON_PACKAGE_VERSION}" ]; then
  PYTHON_PACKAGE_VERSION=$(curl https://pypi.org/pypi/ddtrace/json | jq --raw-output .info.version)
fi


echo -n $PYTHON_PACKAGE_VERSION > auto_inject-python.version

# Download the megawheel
mkdir -p dd-trace.dir/lib

# Install known compatible pip as default version shipped in Ubuntu (20.0.2)
# does not work.
python3 -m pip install -U "pip>=22.0"
python3 -m pip install packaging
OUTPUT_DIR=dd-trace.dir/lib DDTRACE_VERSION=$PYTHON_PACKAGE_VERSION ./dl_megawheel.sh
cp sitecustomize.py dd-trace.dir/lib/

cp auto_inject-python.version dd-trace.dir/lib/version

fpm_wrapper "datadog-apm-library-python" "$PYTHON_PACKAGE_VERSION" \
  --input-type dir \
  --chdir=dd-trace.dir/lib \
  --prefix "$LIBRARIES_INSTALL_BASE/python" \
  .=.
