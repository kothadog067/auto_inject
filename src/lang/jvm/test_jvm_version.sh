#!/usr/bin/env bash
set -euo pipefail

# JVM Version Detection Test
# Tests JVM version detection via release file and ELF .rodata section scanning

OUT_DIR="${OUT_DIR:-results}"
MAX_WORKERS="${MAX_WORKERS:-12}"
mkdir -p "$OUT_DIR"

# Images to test (customize as needed)
IMAGES=(
  "eclipse-temurin:8-jdk" "eclipse-temurin:11-jdk" "eclipse-temurin:17-jdk" "eclipse-temurin:21-jdk" "eclipse-temurin:25-jdk"
  "amazoncorretto:8" "amazoncorretto:11" "amazoncorretto:17" "amazoncorretto:21" "amazoncorretto:25"
  "azul/zulu-openjdk:8" "azul/zulu-openjdk:11" "azul/zulu-openjdk:17" "azul/zulu-openjdk:21" "azul/zulu-openjdk:25"
  "bellsoft/liberica-openjdk-alpine:8" "bellsoft/liberica-openjdk-alpine:11" "bellsoft/liberica-openjdk-alpine:17" "bellsoft/liberica-openjdk-alpine:21" "bellsoft/liberica-openjdk-alpine:25"
  "mcr.microsoft.com/openjdk/jdk:11-ubuntu" "mcr.microsoft.com/openjdk/jdk:17-ubuntu" "mcr.microsoft.com/openjdk/jdk:21-ubuntu" "mcr.microsoft.com/openjdk/jdk:25-ubuntu"
  "ghcr.io/graalvm/jdk-community:21" "ghcr.io/graalvm/jdk-community:25"
  "ibm-semeru-runtimes:open-8-jdk" "ibm-semeru-runtimes:open-11-jdk" "ibm-semeru-runtimes:open-17-jdk" "ibm-semeru-runtimes:open-21-jdk"
  "azul/prime:8" "azul/prime:11" "azul/prime:17" "azul/prime:21"
  "sapmachine:11" "sapmachine:17" "sapmachine:21"
  "ibmjava:latest" "ibmjava:8"
)

ARCHES=("linux/amd64" "linux/arm64")

echo "Testing ${#IMAGES[@]} images × ${#ARCHES[@]} architectures = $((${#IMAGES[@]} * ${#ARCHES[@]})) tests"
echo "Parallel workers: $MAX_WORKERS"
echo "Output directory: $OUT_DIR/"
echo

# Container script
read -r -d '' CONTAINER_SCRIPT <<'EOF' || true
set -eu

# Install binutils if needed
if ! command -v strings >/dev/null 2>&1 || ! command -v readelf >/dev/null 2>&1; then
  if command -v apk >/dev/null 2>&1; then
    apk add --no-cache binutils >/dev/null 2>&1
  elif command -v apt-get >/dev/null 2>&1; then
    apt-get update -y >/dev/null 2>&1 && DEBIAN_FRONTEND=noninteractive apt-get install -y binutils >/dev/null 2>&1
  elif command -v microdnf >/dev/null 2>&1; then
    microdnf install -y binutils >/dev/null 2>&1
  elif command -v dnf >/dev/null 2>&1; then
    dnf install -y binutils >/dev/null 2>&1
  elif command -v yum >/dev/null 2>&1; then
    yum install -y binutils >/dev/null 2>&1
  fi
fi

JAVA_BIN="$(command -v java)"
JAVA_REAL="$(readlink -f "$JAVA_BIN")"

echo "=== JVM Version Detection Test ==="
echo "Java binary: $JAVA_REAL"
echo

# Method 1: Release file
echo "--- Method 1: Release File ---"
FOUND=0
for rel_path in "$(dirname "$JAVA_REAL")/../release" "$(dirname "$JAVA_REAL")/../../release" "/proc/self/exe/../release" "/proc/self/exe/../../release"; do
  if [ -f "$rel_path" ]; then
    echo "Found: $(readlink -f "$rel_path")"
    grep -E '^(JAVA_VERSION|JAVA_RUNTIME_VERSION|IMPLEMENTOR|JVM_VARIANT)=' "$rel_path" 2>/dev/null || cat "$rel_path"
    FOUND=1
    break
  fi
done
[ $FOUND -eq 0 ] && echo "No release file found"
echo

# Method 2: ELF .rodata section
echo "--- Method 2: ELF .rodata Scan ---"
SEC_INFO="$(readelf -S --wide "$JAVA_REAL" | grep '\.rodata' | head -1)"
if [ -n "$SEC_INFO" ]; then
  OFFSET="0x$(echo "$SEC_INFO" | tr -s ' ' | cut -d' ' -f5)"
  SIZE="0x$(echo "$SEC_INFO" | tr -s ' ' | cut -d' ' -f6)"
  OFFSET_DEC=$((OFFSET))
  SIZE_DEC=$((SIZE))
  END_DEC=$((OFFSET_DEC + SIZE_DEC))
  
  echo ".rodata section: offset=$OFFSET size=$SIZE (end=$(printf '0x%x' $END_DEC))"
  echo
  echo "Searching for version strings in last 100 bytes:"
  
  strings -t x "$JAVA_REAL" | while read -r line; do
    STR_OFFSET="0x$(echo "$line" | awk '{print $1}')"
    STR_OFFSET_DEC=$((STR_OFFSET))
    STR_VALUE="$(echo "$line" | cut -d' ' -f2-)"
    
    if [ $STR_OFFSET_DEC -ge $OFFSET_DEC ] && [ $STR_OFFSET_DEC -lt $END_DEC ]; then
      DIST_TO_END=$((END_DEC - STR_OFFSET_DEC))
      if [ $DIST_TO_END -le 100 ]; then
        if echo "$STR_VALUE" | grep -qE '^([0-9]{1,2}\.[0-9]+\.[0-9]+[+\-]|1\.[0-9]\.[0-9]_[0-9]+)'; then
          echo "  Version: $STR_VALUE (distance to end: $DIST_TO_END bytes)"
        fi
      fi
    fi
  done
else
  echo "No .rodata section found"
fi
echo

# Reference: java -version
echo "--- Reference: java -version ---"
java -version 2>&1
echo

echo "SUCCESS"
EOF

export CONTAINER_SCRIPT
export OUT_DIR

run_test() {
  local image="$1"
  local arch="$2"
  local safe_name="$(echo "${image}__${arch}" | tr '/:' '_')"
  local report="${OUT_DIR}/${safe_name}.txt"
  
  echo "[$(date +%H:%M:%S)] Starting: $image ($arch)"
  
  {
    echo "Image: $image"
    echo "Arch:  $arch"
    echo "Date:  $(date -u +%Y-%m-%dT%H:%M:%SZ)"
    echo "---"
    echo
    
    local shell="/bin/bash"
    echo "$image" | grep -q "alpine" && shell="/bin/sh"
    
    # Use timeout with kill after grace period
    # Note: timeout may not work perfectly with Docker, so we limit test scope
    if timeout -k 10 180 docker run --rm --platform "$arch" -i "$image" "$shell" -c "$CONTAINER_SCRIPT" 2>&1; then
      :
    else
      exit_code=$?
      if [ $exit_code -eq 124 ] || [ $exit_code -eq 137 ]; then
        echo "ERROR: Test timed out after 180 seconds"
      else
        echo "ERROR: Test failed (exit code: $exit_code)"
      fi
    fi
  } > "$report" 2>&1
  
  echo "[$(date +%H:%M:%S)] Completed: $image ($arch)"
}

export -f run_test

# Generate job list
job_list="$(mktemp)"
for arch in "${ARCHES[@]}"; do
  for image in "${IMAGES[@]}"; do
    echo "$image $arch"
  done
done > "$job_list"

total_jobs=$(wc -l < "$job_list")
echo "Total jobs: $total_jobs"
echo "Parallel workers: $MAX_WORKERS"
echo "Timeout per test: 180 seconds"
echo "Progress updates appear as tests complete..."
echo

# Run tests in parallel
if command -v parallel >/dev/null 2>&1; then
  cat "$job_list" | parallel -j "$MAX_WORKERS" --colsep ' ' run_test {1} {2}
else
  cat "$job_list" | xargs -P "$MAX_WORKERS" -n 2 bash -c 'run_test "$@"' _
fi

rm -f "$job_list"

# Clean up any orphaned containers (safety measure)
echo "Cleaning up any orphaned containers..."
docker ps -q --filter "ancestor=ghcr.io/graalvm/jdk-community:21" --filter "ancestor=registry.access.redhat.com" | xargs -r docker kill 2>/dev/null || true

# Summary
echo
echo "=== Summary ==="
total=$(ls "$OUT_DIR"/*.txt 2>/dev/null | wc -l)
success=$(grep -l "SUCCESS" "$OUT_DIR"/*.txt 2>/dev/null | wc -l)
echo "Total:  $total"
echo "Passed: $success"
echo "Failed: $((total - success))"
echo
echo "Results in: $OUT_DIR/"

