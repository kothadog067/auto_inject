#!/bin/bash

set -eo pipefail

if [ -z "${ARCH}" ]; then
  echo "ARCH not available as an environment variable"
  exit 1
fi

export INJECT_VERSION=$(<../version)

export BASE_APM_PATH="/opt/datadog-packages/datadog-apm-inject/$INJECT_VERSION"
export BINARY_INSTALL_PATH="$BASE_APM_PATH/inject"
export UNIX_DOMAIN_SOCKET_PATH_DIR="$BINARY_INSTALL_PATH/run"
# shellcheck disable=SC2034
export UNIX_DOMAIN_SOCKET_PATH="$UNIX_DOMAIN_SOCKET_PATH_DIR/apm.socket"
# shellcheck disable=SC2034
export DOGSTATSD_SOCKET_PATH="$UNIX_DOMAIN_SOCKET_PATH_DIR/dsd.socket"
./render_templates.sh

# Move all files to the sources location
mkdir -p sources
mkdir -p sources/inject
mkdir -p sources/inject/run # Empty run dir, used for sockets

cp ../version sources/
cp ../$ARCH/preload_go/auto_inject_runc sources/inject/auto_inject_runc
cp ../$ARCH/preload_go/launcher.preload.so sources/inject/launcher.preload.so
cp ../$ARCH/preload_go/glibc-launcher.preload.so sources/inject/glibc-launcher.preload.so
cp ../$ARCH/preload_go/musl-launcher.preload.so sources/inject/musl-launcher.preload.so
cp ../$ARCH/preload_go/process sources/inject/process
cp generated/ld.so.preload sources/inject/ld.so.preload
cp generated/daemon.json sources/
cp daemon-cleanup.json sources/
