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

  cp ../src/policies/windows/default-skiplist.yaml sources/default-skiplist.yaml

  # Download and verify driver zip from S3
  DRIVER_VERSION="0.2.1-2"
  DRIVER_ZIP_URL="https://dd-windowsfilter.s3.us-east-1.amazonaws.com/builds/ddinjector-${DRIVER_VERSION}.zip"
  EXPECTED_ZIP_SHA256="ce481449214a50e2969b4968905b3ab2443aad6bec78339cf85bb72fcbcfc2eb"

  curl -fsSL "${DRIVER_ZIP_URL}" -o ddinjector.zip
  verify_checksum "ddinjector.zip" "$EXPECTED_ZIP_SHA256"

  unzip ddinjector.zip -d zip-extract

  EXTRACTED_DIR="zip-extract/ddinjector-0.2.1"
  
  cp "$EXTRACTED_DIR/test_dll_64.dll" sources/dlls/ddinjector_x64.dll
  cp "$EXTRACTED_DIR/manifest_64.bin" sources/dlls/manifest_64.bin
  
  # Copy driver files
  mv "$EXTRACTED_DIR/ddinjector.cat" sources/driver/ddinjector.cat
  mv "$EXTRACTED_DIR/ddinjector.sys" sources/driver/ddinjector.sys
  mv "$EXTRACTED_DIR/ddinjector.inf" sources/driver/ddinjector.inf
  mv "$EXTRACTED_DIR/ddinjector-installer.exe" sources/ddinjector-installer.exe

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
