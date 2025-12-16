#!/bin/bash
#
# Populates digest directory structure with platform information.
#
# Usage: ./populate-digest-data.sh <tag> <digest> <target_dir>
#
# Environment:
#   SUPPORTED_PLATFORMS  Space-separated list of platforms (default: 'linux/amd64 linux/arm64')
#
# Creates:
#   <target_dir>/_digest_<hash>/digest_tag
#   <target_dir>/_digest_<hash>/digest
#   <target_dir>/_digest_<hash>/platforms
#   <target_dir>/_digest_<hash>/platform_<os_arch>/platform_digest_tag
#

set -euo pipefail

usage() {
    echo "Usage: $0 <tag> <digest> <target_dir>" >&2
    echo "" >&2
    echo "Environment:" >&2
    echo "  SUPPORTED_PLATFORMS  Space-separated list of platforms (default: 'linux/amd64 linux/arm64')" >&2
    echo "" >&2
    echo "Arguments:" >&2
    echo "  tag         Image tag (e.g., 'docker.io/library/nginx:1.24.0')" >&2
    echo "  digest      Image digest (e.g., 'sha256:abc123...')" >&2
    echo "  target_dir  Directory to create digest structure in" >&2
    exit 1
}

if [ $# -lt 3 ]; then
    usage
fi

tag="$1"
digest="$2"
TARGET_DIR="$3"

SUPPORTED_PLATFORMS="${SUPPORTED_PLATFORMS:-linux/amd64 linux/arm64}"

if [ -z "$tag" ]; then
    echo "Error: Tag cannot be empty" >&2
    exit 1
fi

if [ -z "$digest" ]; then
    echo "Error: Digest cannot be empty" >&2
    exit 1
fi

echo "generating digest for: $tag"

sanitized_digest=$(echo "$digest" | tr ':' '_')
digest_dir="${TARGET_DIR}/_digest_${sanitized_digest}"
image_name=$(echo "$tag" | sed 's/:[^:]*$//')
digest_tag="${image_name}@${digest}"

mkdir -p "$digest_dir"
echo "$digest_tag" > "${digest_dir}/digest_tag"
echo "$digest" > "${digest_dir}/digest"

# Get platforms from manifest (multi-arch) or config (single-arch)
manifest=$(crane manifest "$digest_tag" 2>/dev/null || true)
all_platforms=$(echo "$manifest" | jq -r '.manifests[]?.platform | "\(.os)/\(.architecture)"' 2>/dev/null | grep -v '^null/null$' || true)

if [ -z "$all_platforms" ]; then
    all_platforms=$(crane config "$digest_tag" 2>/dev/null | jq -r '"\(.os)/\(.architecture)"' 2>/dev/null || true)
fi

# Filter to supported platforms only
platforms=""
for p in $all_platforms; do
    for sp in $SUPPORTED_PLATFORMS; do
        if [ "$p" = "$sp" ]; then
            platforms="$platforms $p"
        fi
    done
done

echo "$platforms" | tr ' ' '\n' | grep -v '^$' > "${digest_dir}/platforms"

# Create platform directories with digest tags
is_manifest_list=$(echo "$manifest" | jq -e '.manifests' >/dev/null 2>&1 && echo "yes" || echo "no")

for platform in $platforms; do
    platform_dir=$(echo "$platform" | tr '/' '_')
    mkdir -p "${digest_dir}/platform_${platform_dir}"

    if [ "$is_manifest_list" = "yes" ]; then
        platform_os=$(echo "$platform" | cut -d'/' -f1)
        platform_arch=$(echo "$platform" | cut -d'/' -f2)
        platform_digest=$(echo "$manifest" | jq -r ".manifests[] | select(.platform.os == \"$platform_os\" and .platform.architecture == \"$platform_arch\") | .digest")
        echo "${image_name}@${platform_digest}" > "${digest_dir}/platform_${platform_dir}/platform_digest_tag"
    else
        echo "$digest_tag" > "${digest_dir}/platform_${platform_dir}/platform_digest_tag"
    fi
done

# Verify digest hasn't changed
verified_digest=$(crane digest "$digest_tag")
if [ "$digest" != "$verified_digest" ]; then
    echo "ERROR: digest mismatch for $digest_tag" >&2
    exit 1
fi
