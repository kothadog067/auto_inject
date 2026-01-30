#!/bin/bash
# Verification script for Bazel setup

set -e

echo "================================"
echo "Bazel Setup Verification"
echo "================================"
echo ""

# Add bazel to PATH
export PATH="$HOME/.local/bin:$PATH"

# Check Bazel installation
echo "1. Checking Bazel installation..."
bazel version | grep "Build label"
echo "✓ Bazel is installed"
echo ""

# Check workspace
echo "2. Verifying workspace..."
bazel info workspace
echo "✓ Workspace configured"
echo ""

# Check MODULE.bazel
echo "3. Checking Bzlmod configuration..."
bazel mod graph > /dev/null 2>&1
echo "✓ MODULE.bazel is valid"
echo ""

# List all targets
echo "4. Listing build targets..."
echo "C/C++ targets:"
bazel query //src/... 2>/dev/null
echo ""

# Build C/C++ components
echo "5. Building C/C++ components..."
bazel build //src:libinject //src/linux:linux
echo "✓ C/C++ libraries built successfully"
echo ""

# Check Go configuration
echo "6. Checking Go configuration..."
bazel query //preload_go:preload_go > /dev/null 2>&1
echo "✓ Go targets configured"
echo ""

echo "================================"
echo "Verification Complete!"
echo "================================"
echo ""
echo "Core C/C++ build system is working."
echo "Run 'bazel build //src/...' to build all C/C++ components."
echo ""
echo "For Go builds, some packages may need manual fixes."
echo "See BAZEL_SETUP.md for details."
