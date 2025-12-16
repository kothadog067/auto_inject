#!/bin/bash
#
# Prepends a prefix to each non-empty line from input and appends to output.
#
# Usage: ./prepend-lines.sh <prefix> <input_file> <output_file>
#
# Example:
#   ./prepend-lines.sh "linux/amd64" platform_scanned digest_scanned
#   # Turns "scanner;data" into "linux/amd64;scanner;data"
#

set -euo pipefail

usage() {
    echo "Usage: $0 <prefix> <input_file> <output_file>" >&2
    echo "" >&2
    echo "Arguments:" >&2
    echo "  prefix       String to prepend to each line" >&2
    echo "  input_file   File to read lines from" >&2
    echo "  output_file  File to append prefixed lines to" >&2
    exit 1
}

if [ $# -lt 3 ]; then
    usage
fi

PREFIX="$1"
INPUT_FILE="$2"
OUTPUT_FILE="$3"

[ -f "$INPUT_FILE" ] || exit 0

while IFS= read -r line; do
    [ -z "$line" ] && continue
    echo "$PREFIX;$line" >> "$OUTPUT_FILE"
done < "$INPUT_FILE"
