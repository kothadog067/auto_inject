#!/bin/bash
#
# Extracts nginx executables from a container image
#
# Usage: ./nginx_interesting_file_extractor.sh <digest_tag> <output_folder>
#
# Example: ./nginx_interesting_file_extractor.sh docker.io/library/nginx@sha256:abc123 ./output
#
# Extracts files preserving their full path structure under output_folder
#

set -euo pipefail

DIGEST_TAG="${1:-}"
OUTPUT_FOLDER="${2:-}"

if [[ -z "$DIGEST_TAG" || -z "$OUTPUT_FOLDER" ]]; then
    echo "Usage: $0 <digest_tag> <output_folder>" >&2
    exit 1
fi

NGINX_FILES=(
    "usr/sbin/nginx"
    # "usr/sbin/nginx-debug"
    "usr/bin/nginx"
    # "usr/bin/nginx-debug"
    "sbin/nginx"
    # "sbin/nginx-debug"
    "bin/nginx"
    # "bin/nginx-debug"
    "usr/local/sbin/nginx"
    # "usr/local/sbin/nginx-debug"
    "usr/local/bin/nginx"
    # "usr/local/bin/nginx-debug"
    "usr/local/nginx/sbin/nginx"
    # "usr/local/nginx/sbin/nginx-debug"
    "usr/local/openresty/nginx/sbin/nginx"
    # "usr/local/openresty/nginx/sbin/nginx-debug"
)

mkdir -p "$OUTPUT_FOLDER"

crane export "$DIGEST_TAG" - | tar -xf - -C "$OUTPUT_FOLDER" "${NGINX_FILES[@]}" 2>/dev/null || true

extracted=0
for file in "${NGINX_FILES[@]}"; do
    if [[ -f "$OUTPUT_FOLDER/$file" ]] || [[ -L "$OUTPUT_FOLDER/$file" ]]; then
        echo "$file"
        extracted=$((extracted + 1))
    fi
done

if [[ $extracted -eq 0 ]]; then
    echo "ERROR: No nginx files found in $DIGEST_TAG" >&2
    exit 1
fi
