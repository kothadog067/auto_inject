#!/bin/bash
#
# Lists semver tags from popular nginx Docker repositories
#
# Usage: ./generate_interesting_versions.sh
# Usage: ./generate_interesting_versions.sh --yaml | tee interesting_versions.yaml
#

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SEMVER_PATTERN='^[0-9]+\.[0-9]+\.[0-9]+'

list_tags() {
    "$SCRIPT_DIR/list-tags.sh" "$1" "$2"
}

list_repositories() {
    list_tags "nginx" "$SEMVER_PATTERN"'-alpine-slim$'
    list_tags "nginxinc/nginx-unprivileged" "$SEMVER_PATTERN"'-alpine-slim$'
    list_tags "nginx/nginx-ingress" "$SEMVER_PATTERN"'-alpine$'
}

format_output() {
    if [[ $# -eq 1 && "$1" == "--yaml" ]]; then
        echo "# generated via $0"
        echo "# $(date)"
        echo ""
        echo "images:"
        list_repositories | xargs -I {} echo "- source: {}"
    else
        list_repositories
    fi
}

format_output "$@"
