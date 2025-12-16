#!/bin/bash
#
# Scans nginx binary for version information
#
# Environment:
#   DEP_ELF_SCANNER_TOOL - path to the elf scanner tool binary
#
# Usage: ./nginx_file_scanner.sh <contents_path> [file_paths...]
#
# Example: ./nginx_file_scanner.sh ./file_abc123/contents /usr/sbin/nginx /usr/bin/nginx
#

set -euo pipefail

CONTENTS_PATH="${1:-}"
shift || true

if [[ -z "$CONTENTS_PATH" ]]; then
    echo "Usage: $0 <contents_path> [file_paths...]" >&2
    exit 1
fi

if [[ -z "${DEP_ELF_SCANNER_TOOL:-}" ]]; then
    echo "ERROR: DEP_ELF_SCANNER_TOOL environment variable not set" >&2
    exit 1
fi

exec "$DEP_ELF_SCANNER_TOOL" "$CONTENTS_PATH" -p 'nginx/[0-9]+\.[0-9]+\.[0-9]+' -s '.rodata'
