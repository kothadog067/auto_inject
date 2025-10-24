#!/bin/bash

set -eo pipefail

if [ -z "${ARCH}" ]; then
  echo "ARCH not available as an environment variable"
  exit 1
fi

linux_setup() {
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
  cp ../$ARCH/preload_go/process sources/inject/process
  cp generated/ld.so.preload sources/inject/ld.so.preload
}

windows_setup() {
  if [ -n "$CI_COMMIT_TAG" ]; then
    echo "Creating public release, skipping Windows artifacts"
    exit 0
  fi
  if [ "$ARCH" != "amd64" ]; then
    echo "Unsupported architecture: win-$ARCH"
    exit 0
  fi

  mkdir -p sources/dll

  cp ../version sources/
  cp ../dist-signed-x64/bin/ddinjector_x64.dll sources/dll/ddinjector_x64.dll
  cp ../dist-signed-x64/bin/ddinjector_x64.dll.manifest sources/dll/ddinjector_x64.dll.manifest
}

main() {
  if [ "$OS" = "linux" ]; then
    linux_setup
  elif [ "$OS" = "windows" ]; then
    windows_setup
  else
    echo "Unsupported OS. Exiting."
    exit 0
  fi
}

main
