#!/bin/bash

# shellcheck source=common_build_functions.sh
source common_build_functions.sh

if [ -z "${INJECT_VERSION}" ]; then
  if echo "$CI_COMMIT_TAG" | grep -E "^inject-" ; then
    INJECT_VERSION="${CI_COMMIT_TAG#*-}"
  else
    echo "INJECT_VERSION not available as an environment variable or as a commit tag"
    exit_error
  fi
fi

echo -n "$INJECT_VERSION" > auto_inject.version

BASE_APM_PATH="/opt/datadog-packages/datadog-apm-inject/$INJECT_VERSION"
BINARY_INSTALL_PATH="$BASE_APM_PATH/inject"
UNIX_DOMAIN_SOCKET_PATH_DIR="$BINARY_INSTALL_PATH/run"
# shellcheck disable=SC2034
UNIX_DOMAIN_SOCKET_PATH="$UNIX_DOMAIN_SOCKET_PATH_DIR/apm.socket"
# shellcheck disable=SC2034
DOGSTATSD_SOCKET_PATH="$UNIX_DOMAIN_SOCKET_PATH_DIR/dsd.socket"
./render_templates.sh


# Move all files to the sources location
mkdir -p sources
mkdir -p sources/inject
mkdir -p sources/run # Empty run dir, used for sockets

cp auto_inject.version sources/
cp ../preload_go/auto_inject_runc sources/inject/auto_inject_runc
cp ../preload_go/launcher.preload.so sources/inject/launcher.preload.so
cp ../preload_go/musl-launcher.preload.so sources/inject/musl-launcher.preload.so
cp ../preload_go/process sources/inject/process
cp generated/ld.so.preload sources/
cp generated/daemon.json sources/
cp daemon-cleanup.json sources/
chmod -R o-w ./sources
chmod -R g-w ./sources

datadog-package create \
    --version="$INJECT_VERSION" \
    --package="datadog-apm-inject" \
    --os="$PLATFORM" \
    --arch="$ARCH" \
    --archive=true \
    --archive-path="datadog-apm-inject-$INJECT_VERSION-$PLATFORM-$ARCH.tar" \
    ./sources
