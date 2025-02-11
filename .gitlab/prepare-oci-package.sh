#!/bin/bash

set -eo pipefail

if [ -z "${ARCH}" ]; then
  echo "ARCH not available as an environment variable"
  exit 1
fi

linux_setup() {
  export BASE_APM_PATH="/opt/datadog-packages/datadog-apm-inject/$INJECT_VERSION"
  export BINARY_INSTALL_PATH="$BASE_APM_PATH/inject"
  export UNIX_DOMAIN_SOCKET_PATH_DIR="$BINARY_INSTALL_PATH/run"
  # shellcheck disable=SC2034
  export UNIX_DOMAIN_SOCKET_PATH="$UNIX_DOMAIN_SOCKET_PATH_DIR/apm.socket"
  # shellcheck disable=SC2034
  export DOGSTATSD_SOCKET_PATH="$UNIX_DOMAIN_SOCKET_PATH_DIR/dsd.socket"
  ./render_templates.sh

  # Move all files to the sources location
  mkdir -p sources/inject
  mkdir -p sources/inject/run # Empty run dir, used for sockets

  cp ../$ARCH/preload_go/auto_inject_runc sources/inject/auto_inject_runc
  cp ../$ARCH/preload_go/launcher.preload.so sources/inject/launcher.preload.so
  cp ../$ARCH/preload_go/process sources/inject/process
  cp generated/ld.so.preload sources/inject/ld.so.preload
}

windows_setup() {
  if [ "$ARCH" = "x86_64" ] || [ "$ARCH" = "amd64" ]; then
    ARCH="x64"
  fi
  # todo: move to Release build when available
  find ../windowsinjection/bin/x64/Debug -maxdepth 1 -type f -exec cp {} sources \;
}

common() {
  mkdir -p sources
  cp ../version sources/
}

main() {
  common
  if [ "$OS" = "linux" ]; then
    linux_setup
  elif [ "$OS" = "windows" ]; then
    windows_setup
  else
    echo "Unsupported OS. Exiting."
    exit 1
  fi
}

main
