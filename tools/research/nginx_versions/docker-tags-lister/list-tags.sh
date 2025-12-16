#!/bin/bash
#
# Lists tags from Docker repositories, applies regex filter, outputs repository:tag
#
# Usage: ./list-tags.sh <repository> [regex_pattern]
# Example: ./list-tags.sh nginx '^1\.2[0-9]\.[0-9]+-alpine-slim$'
#

set -euo pipefail

REPO="${1:-}"
PATTERN="${2:-.}"  # Default pattern matches everything

if [[ -z "$REPO" ]]; then
    echo "Usage: $0 <repository> [regex_pattern]" >&2
    echo "" >&2
    echo "Examples:" >&2
    echo "  $0 nginx                           # List all nginx tags" >&2
    echo "  $0 nginx '^1\\.27\\.'               # List tags starting with 1.27." >&2
    echo "  $0 nginx 'alpine-slim$'            # List tags ending with alpine-slim" >&2
    echo "  $0 bitnami/nginx                   # Third-party repository" >&2
    exit 1
fi

# Determine full output name with registry prefix
if [[ "$REPO" =~ ^[^/]+\.[^/]+/ ]] || [[ "$REPO" =~ ^[^/]+\.[^/]+$ ]]; then
    # Already has a registry (e.g., gcr.io/foo, quay.io/bar)
    OUTPUT_PREFIX="$REPO"
elif [[ "$REPO" != */* ]]; then
    # Official image (short name) - prepend docker.io/library/
    OUTPUT_PREFIX="docker.io/library/$REPO"
else
    # Docker Hub user/org repo - prepend docker.io/
    OUTPUT_PREFIX="docker.io/$REPO"
fi

crane ls "$REPO" 2>/dev/null | grep -E "$PATTERN" | sort -V | while read -r tag; do
    echo "${OUTPUT_PREFIX}:${tag}"
done
