#!/bin/bash

set -eo pipefail

if [ -z "${ARCH}" ]; then
  echo "ARCH not available as an environment variable"
  exit 1
fi

verify_checksum() {
  local file="$1"
  local expected="$2"
  local actual=$(shasum -a 256 "$file" | awk '{print $1}')

  if [ "$actual" != "$expected" ]; then
    echo "ERROR: Checksum mismatch for $file"
    echo "  Expected: $expected"
    echo "  Got:      $actual"
    exit 1
  fi
  echo "  ✓ $file"
}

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

  mkdir -p sources/driver
  mkdir -p sources/dlls
  mkdir -p sources/bin

  cp ../version sources/

  cp ../dist-signed-x64/bin/ddinjector_x64.dll sources/dlls/ddinjector_x64.dll
  cp ../dist-signed-x64/bin/manifest_64.bin sources/dlls/manifest_64.bin
  cp ../dist-signed-x64/bin/telemetry_forwarder.exe sources/bin/telemetry_forwarder.exe
  cp ../src/policies/windows/default-skiplist.yaml sources/default-skiplist.yaml

  # Download and verify driver zip from S3
  DRIVER_VERSION="0.3.0"
  DRIVER_ZIP_URL="https://dd-windowsfilter.s3.us-east-1.amazonaws.com/builds/ddinjector-${DRIVER_VERSION}.zip"
  EXPECTED_ZIP_SHA256="99fdf218beacf4c05e1d870e220d90b45c3b58d2749d5c9c9aa52c94f7500b89"

  curl -fsSL "${DRIVER_ZIP_URL}" -o ddinjector.zip
  verify_checksum "ddinjector.zip" "$EXPECTED_ZIP_SHA256"

  unzip ddinjector.zip -d zip-extract

  mv zip-extract/ddinjector.cat sources/driver/ddinjector.cat
  mv zip-extract/ddinjector.sys sources/driver/ddinjector.sys
  mv zip-extract/ddinjector.inf sources/driver/ddinjector.inf
  mv zip-extract/ddinjector-installer.exe sources/ddinjector-installer.exe

  rm -rf zip-extract
  rm ddinjector.zip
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
