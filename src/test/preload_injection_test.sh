#!/bin/bash
# LD_PRELOAD injection verification test
# Verifies that the library actually initializes and produces debug logs
# (Assumes preload_sanity_test already verified the library loads correctly)

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo "========================================"
echo "LD_PRELOAD Injection Verification Test"
echo "========================================"
echo ""
echo "This test verifies the library is ACTIVE"
echo "(not just loading silently)"
echo ""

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

# Test 1: Run with debug logging and capture stderr
echo "Test 1: Capturing initialization logs..."
export DD_INJECT_LOG_LEVEL=DEBUG
export DD_INJECT_LOG_SINKS=STDERR
export LD_PRELOAD="$LIBINJECT_PATH"

if "$TEST_PROGRAM" > /tmp/injection_stdout.log 2> /tmp/injection_stderr.log; then
    STDERR_LINES=$(wc -l < /tmp/injection_stderr.log)
    echo -e "${GREEN}✓ PASS${NC}: Program executed, captured $STDERR_LINES lines of output"
else
    echo -e "${RED}✗ FAIL${NC}: Program crashed with debug logging"
    cat /tmp/injection_stderr.log
    exit 1
fi

# Test 2: Verify debug logs were actually produced
echo ""
echo "Test 2: Verify initialization logs are present..."
if [ "$STDERR_LINES" -lt 10 ]; then
    echo -e "${RED}✗ FAIL${NC}: Expected debug logs but got only $STDERR_LINES lines"
    echo "Library may not be initializing properly"
    cat /tmp/injection_stderr.log
    exit 1
else
    echo -e "${GREEN}✓ PASS${NC}: Found $STDERR_LINES lines of debug output"
fi

# Test 3: Check for key initialization markers
echo ""
echo "Test 3: Verify key initialization markers..."
MARKERS_FOUND=0

if grep -q "injector version:" /tmp/injection_stderr.log; then
    echo -e "${GREEN}  ✓${NC} Found: injector version"
    MARKERS_FOUND=$((MARKERS_FOUND + 1))
fi

if grep -q "runtime ID:" /tmp/injection_stderr.log; then
    echo -e "${GREEN}  ✓${NC} Found: runtime ID"
    MARKERS_FOUND=$((MARKERS_FOUND + 1))
fi

if grep -q "Workload selection" /tmp/injection_stderr.log; then
    echo -e "${GREEN}  ✓${NC} Found: workload selection"
    MARKERS_FOUND=$((MARKERS_FOUND + 1))
fi

if grep -q "detected language:" /tmp/injection_stderr.log; then
    echo -e "${GREEN}  ✓${NC} Found: language detection"
    MARKERS_FOUND=$((MARKERS_FOUND + 1))
fi

if grep -q "injector finished" /tmp/injection_stderr.log; then
    echo -e "${GREEN}  ✓${NC} Found: clean shutdown"
    MARKERS_FOUND=$((MARKERS_FOUND + 1))
fi

if [ "$MARKERS_FOUND" -lt 3 ]; then
    echo -e "${RED}✗ FAIL${NC}: Expected at least 3 initialization markers, found only $MARKERS_FOUND"
    exit 1
else
    echo -e "${GREEN}✓ PASS${NC}: Found $MARKERS_FOUND/5 initialization markers"
fi

# Test 4: Show sample log output
echo ""
echo "Test 4: Sample initialization logs..."
echo "${BLUE}----------------------------------------${NC}"
grep -E "(injector version:|runtime ID:|Workload selection|detected language:|injector finished)" /tmp/injection_stderr.log | head -10 | sed 's/^/  /'
echo "${BLUE}----------------------------------------${NC}"
echo -e "${GREEN}✓ PASS${NC}: Initialization sequence verified"

unset LD_PRELOAD DD_INJECT_LOG_LEVEL DD_INJECT_LOG_SINKS

# Cleanup
rm -f /tmp/injection_*.log

echo ""
echo "========================================"
echo -e "${GREEN}Injection Verification PASSED!${NC}"
echo "========================================"
echo ""
echo "Summary:"
echo "  ✓ Library produces debug logs ($STDERR_LINES lines)"
echo "  ✓ Initialization markers present ($MARKERS_FOUND/5)"
echo "  ✓ Injection is ACTIVE and working"
echo ""
exit 0
