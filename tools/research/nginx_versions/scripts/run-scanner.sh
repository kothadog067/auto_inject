#!/bin/bash
#
# Runs a scanner on all extracted files in a platform directory.
#
# Usage: DEP_ELF_SCANNER_TOOL=<path> ./run-scanner.sh <platform_dir> <scanner_name> <scanner_script>
#
# Environment:
#   DEP_ELF_SCANNER_TOOL  Path to ELF scanner tool binary
#
# Creates:
#   <platform_dir>/scanned_<scanner_name>
#
# Output format (CSV with ; separator):
#   <file_sha1>;<paths>;<scanner_output_line>
#

set -euo pipefail

usage() {
    echo "Usage: $0 <platform_dir> <scanner_name> <scanner_script>" >&2
    echo "" >&2
    echo "Environment:" >&2
    echo "  DEP_ELF_SCANNER_TOOL  Path to ELF scanner tool binary" >&2
    echo "" >&2
    echo "Arguments:" >&2
    echo "  platform_dir    Directory containing extracted platform files" >&2
    echo "  scanner_name    Name identifier for this scanner" >&2
    echo "  scanner_script  Script to run the scanner" >&2
    exit 1
}

if [ $# -lt 3 ]; then
    usage
fi

PLATFORM_DIR="$1"
SCANNER_NAME="$2"
SCANNER_SCRIPT="$3"

if [ -z "${DEP_ELF_SCANNER_TOOL:-}" ]; then
    echo "Error: DEP_ELF_SCANNER_TOOL environment variable not set" >&2
    exit 1
fi

if [ ! -d "$PLATFORM_DIR" ]; then
    echo "Error: Platform directory not found: $PLATFORM_DIR" >&2
    exit 1
fi

if [ ! -x "$SCANNER_SCRIPT" ]; then
    echo "Error: Scanner script not found or not executable: $SCANNER_SCRIPT" >&2
    exit 1
fi

OUTPUT_FILE="$PLATFORM_DIR/scanned_$SCANNER_NAME"
> "$OUTPUT_FILE"

for file_dir in "$PLATFORM_DIR"/file_*; do
    [ -d "$file_dir" ] || continue

    contents="$file_dir/contents"
    paths_file="$file_dir/paths"
    [ -f "$contents" ] || continue

    file_sha1=$(basename "$file_dir" | sed 's/file_//')
    paths=$(sort -u "$paths_file" 2>/dev/null | tr '\n' ',' | sed 's/,$//')

    # Run scanner (DEP_ELF_SCANNER_TOOL is already in environment)
    "$SCANNER_SCRIPT" "$contents" $paths > "$file_dir/${SCANNER_NAME}_results.txt" 2>&1 || true

    # Collect results with file info prepended
    while IFS= read -r line; do
        [ -z "$line" ] && continue
        echo "$file_sha1;$paths;$line" >> "$OUTPUT_FILE"
    done < "$file_dir/${SCANNER_NAME}_results.txt"
done
