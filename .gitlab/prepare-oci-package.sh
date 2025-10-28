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

  cp ../version sources/

  cp ../dist-signed-x64/bin/ddinjector_x64.dll sources/dlls/ddinjector_x64.dll
  cp ../dist-signed-x64/bin/manifest_64.bin sources/dlls/manifest_64.bin

  # Download and verify driver files from S3
  DRIVER_VERSION="0.2.1"
  DRIVER_BASE_URL="https://dd-windowsfilter.s3.us-east-1.amazonaws.com/builds/ddinjector-${DRIVER_VERSION}"

  EXPECTED_CAT_SHA256="4bb4f5c9e5a73eef0bcf767927673a735efba4dd2684f145cbfcd9a2ad880278"
  EXPECTED_SYS_SHA256="a019136edbf0e854e967e2df05d62fad9a6b565e5095b09162dece56595fdff0"
  EXPECTED_INF_SHA256="4fe093acbf996c4336b5e3d27b698ffe3a9c80930f742a724f4ff2858e8093f4"

  curl -fsSL "${DRIVER_BASE_URL}/ddinjector.cat" -o sources/driver/ddinjector.cat
  curl -fsSL "${DRIVER_BASE_URL}/ddinjector.sys" -o sources/driver/ddinjector.sys
  curl -fsSL "${DRIVER_BASE_URL}/ddinjector.inf" -o sources/driver/ddinjector.inf

  verify_checksum "sources/driver/ddinjector.cat" "$EXPECTED_CAT_SHA256"
  verify_checksum "sources/driver/ddinjector.sys" "$EXPECTED_SYS_SHA256"
  verify_checksum "sources/driver/ddinjector.inf" "$EXPECTED_INF_SHA256"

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
