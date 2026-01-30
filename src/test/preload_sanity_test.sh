#!/bin/bash
# LD_PRELOAD sanity test script
# Tests that libinject.so can be successfully preloaded into a simple C program

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo "========================================"
echo "LD_PRELOAD Sanity Test"
echo "========================================"

# Get paths from command line arguments
if [ $# -lt 2 ]; then
    echo "Usage: $0 <libinject.so> <test_program>"
    exit 1
fi

LIBINJECT_PATH="$1"
TEST_PROGRAM="$2"

# Resolve symlinks if necessary
if [ -L "$LIBINJECT_PATH" ]; then
    LIBINJECT_PATH=$(readlink -f "$LIBINJECT_PATH")
fi

if [ -L "$TEST_PROGRAM" ]; then
    TEST_PROGRAM=$(readlink -f "$TEST_PROGRAM")
fi

# Check if files exist
if [ ! -f "$LIBINJECT_PATH" ]; then
    echo -e "${RED}ERROR: libinject.so not found at: $LIBINJECT_PATH${NC}"
    exit 1
fi

if [ ! -f "$TEST_PROGRAM" ]; then
    echo -e "${RED}ERROR: Test program not found at: $TEST_PROGRAM${NC}"
    exit 1
fi

# Make test program executable
chmod +x "$TEST_PROGRAM" 2>/dev/null || true

echo ""
echo "Testing library: $LIBINJECT_PATH"
echo "Test program:    $TEST_PROGRAM"
echo ""

# Test 1: Verify library file properties
echo "Test 1: Verify library properties..."
if file "$LIBINJECT_PATH" | grep -q "shared object"; then
    echo -e "${GREEN}✓ PASS${NC}: Library is a shared object"
else
    echo -e "${RED}✗ FAIL${NC}: Library is not a shared object"
    file "$LIBINJECT_PATH"
    exit 1
fi

# Test 2: Check library dependencies
echo ""
echo "Test 2: Verify library dependencies..."
DEPS=$(ldd "$LIBINJECT_PATH" 2>&1 || true)
if echo "$DEPS" | grep -q "not found"; then
    echo -e "${RED}✗ FAIL${NC}: Library has missing dependencies"
    echo "$DEPS"
    exit 1
else
    echo -e "${GREEN}✓ PASS${NC}: All library dependencies satisfied"
fi

# Test 3: Check for dangerous dependencies (should only have libc)
echo ""
echo "Test 3: Verify no external library dependencies..."
EXTERNAL_DEPS=$(echo "$DEPS" | grep "=>" | grep -v "libc.so" | grep -v "ld-linux" | grep -v "libm.so" | grep -v "libpthread.so" || true)
if [ -n "$EXTERNAL_DEPS" ]; then
    echo -e "${YELLOW}⚠ WARNING${NC}: Library has external dependencies:"
    echo "$EXTERNAL_DEPS"
else
    echo -e "${GREEN}✓ PASS${NC}: Library only depends on standard system libraries"
fi

# Test 4: Run program WITHOUT preload (baseline)
echo ""
echo "Test 4: Run test program without LD_PRELOAD (baseline)..."
if "$TEST_PROGRAM" > /tmp/preload_test_baseline.log 2>&1; then
    echo -e "${GREEN}✓ PASS${NC}: Test program runs successfully without preload"
else
    EXIT_CODE=$?
    echo -e "${RED}✗ FAIL${NC}: Test program failed to run (exit code: $EXIT_CODE)"
    cat /tmp/preload_test_baseline.log
    exit 1
fi

# Test 5: Run program WITH preload
echo ""
echo "Test 5: Run test program WITH LD_PRELOAD..."
export LD_PRELOAD="$LIBINJECT_PATH"
if "$TEST_PROGRAM" > /tmp/preload_test_with_preload.log 2>&1; then
    echo -e "${GREEN}✓ PASS${NC}: Test program runs successfully with LD_PRELOAD"

    # Show output
    echo ""
    echo "Program output:"
    echo "----------------------------------------"
    cat /tmp/preload_test_with_preload.log
    echo "----------------------------------------"
else
    EXIT_CODE=$?
    echo -e "${RED}✗ FAIL${NC}: Test program crashed with LD_PRELOAD (exit code: $EXIT_CODE)"
    echo ""
    echo "Program output:"
    echo "----------------------------------------"
    cat /tmp/preload_test_with_preload.log
    echo "----------------------------------------"
    exit 1
fi
unset LD_PRELOAD

# Test 6: Verify no crashes or errors in output
echo ""
echo "Test 6: Verify no crashes or errors in program output..."
if grep -qi "segmentation fault\|core dumped\|abort\|fatal" /tmp/preload_test_with_preload.log; then
    echo -e "${RED}✗ FAIL${NC}: Program output contains crash indicators"
    exit 1
else
    echo -e "${GREEN}✓ PASS${NC}: No crash indicators found in output"
fi

# Cleanup
rm -f /tmp/preload_test_baseline.log /tmp/preload_test_with_preload.log

echo ""
echo "========================================"
echo -e "${GREEN}All LD_PRELOAD sanity tests PASSED!${NC}"
echo "========================================"
exit 0
