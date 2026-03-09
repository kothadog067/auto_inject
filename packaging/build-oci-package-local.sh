#!/bin/bash

set -eo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

echo "=== Local OCI Package Builder (Linux) ==="
echo ""

# Check for required environment variables
ARCH="${ARCH:-$(uname -m | sed 's/x86_64/amd64/g' | sed 's/aarch64/arm64/g')}"
OS="linux"
OCI_PACKAGE_NAME="${OCI_PACKAGE_NAME:-datadog-apm-inject}"

echo "Building OCI package for:"
echo "  ARCH: $ARCH"
echo "  OS:   $OS"
echo "  Package: $OCI_PACKAGE_NAME"
echo ""

# Use INSTALL_DIR from environment, or default to ../tmp
INSTALL_DIR="${INSTALL_DIR:-$REPO_ROOT/tmp}"
echo "Using install directory: $INSTALL_DIR"

if [ ! -d "$INSTALL_DIR/inject" ]; then
  echo "ERROR: Install directory not found: $INSTALL_DIR/inject"
  echo "Please run 'make install' first"
  exit 1
fi

# Get version from INSTALL_DIR (should have been created by 'make install')
if [ -z "$VERSION" ]; then
  if [ ! -f "$INSTALL_DIR/version" ]; then
    echo "ERROR: Version file not found: $INSTALL_DIR/version"
    echo "Please run 'make install' first"
    exit 1
  fi
  VERSION=$(<"$INSTALL_DIR/version")
fi
echo "Version: $VERSION"
echo ""

echo ""
echo "=== Running prepare-oci-package.sh ==="
cd "$SCRIPT_DIR"
INSTALL_DIR="$INSTALL_DIR" ARCH="$ARCH" OS="$OS" bash ../.gitlab/prepare-oci-package.sh

if [ ! -d "sources" ] || [ -z "$(find sources -mindepth 1 -maxdepth 1)" ]; then
  echo "ERROR: No sources generated. Skipping package creation"
  exit 0
fi

echo ""
echo "=== Setting permissions (CI-style) ==="
# Enforce permissions like CI does. Everyone should be able to read
# the files, but only root should be able to write them
chmod -R +r sources
chmod -R o-w sources
chmod -R g-w sources

echo ""
echo "=== Creating OCI package with Docker ==="
cd "$SCRIPT_DIR"

echo "Building OCI package"
datadog-package create \
  --version="${VERSION}" \
  --package="datadog-apm-inject" \
  --arch="${ARCH}" \
  --os="${OS}" \
  ./sources

oci_package="${OCI_PACKAGE_NAME}-${VERSION}-${OS}-${ARCH}.tar"
if [ ! -f "$oci_package" ]; then
  echo "ERROR: No .tar file was created"
  exit 1
fi

echo "Created package: $oci_package"

echo ""
echo "=== Build Complete ==="
echo "Package:  $oci_package"
echo "Location: $SCRIPT_DIR/$oci_package"
echo ""

echo "Package built successfully!"
