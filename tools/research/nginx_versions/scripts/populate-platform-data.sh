#!/bin/bash
#
# Populates platform directory with tag info and extracted files.
#
# Usage: ./populate-platform-data.sh <digest_tag> <tag> <platform> <platform_dir> <file_extractor>
#
# Creates:
#   <platform_dir>/platform_digest_tag   - the platform digest tag
#   <platform_dir>/tag                   - the image tag
#   <platform_dir>/platform              - the platform string
#   <platform_dir>/file_<sha1>/contents  - extracted file
#   <platform_dir>/file_<sha1>/paths     - list of paths pointing to this file
#

set -euo pipefail

usage() {
    echo "Usage: $0 <digest_tag> <tag> <platform> <platform_dir> <file_extractor>" >&2
    echo "" >&2
    echo "Arguments:" >&2
    echo "  digest_tag      Platform digest tag (e.g., 'docker.io/library/nginx@sha256:abc123')" >&2
    echo "  tag             Image tag (e.g., 'docker.io/library/nginx:1.24.0')" >&2
    echo "  platform        Platform string (e.g., 'linux/amd64')" >&2
    echo "  platform_dir    Directory to create and store data" >&2
    echo "  file_extractor  Script to extract files from the image" >&2
    exit 1
}

if [ $# -lt 5 ]; then
    usage
fi

digest_tag="$1"
tag="$2"
platform="$3"
platform_dir="$4"
FILE_EXTRACTOR="$5"

if [ -z "$digest_tag" ]; then
    echo "Error: digest_tag cannot be empty" >&2
    exit 1
fi

if [ -z "$tag" ]; then
    echo "Error: tag cannot be empty" >&2
    exit 1
fi

if [ -z "$platform" ]; then
    echo "Error: platform cannot be empty" >&2
    exit 1
fi

if [ ! -x "$FILE_EXTRACTOR" ]; then
    echo "Error: File extractor not found or not executable: $FILE_EXTRACTOR" >&2
    exit 1
fi

echo "Extracting: $tag ($platform)"

# Create platform directory and write tag info
mkdir -p "$platform_dir"
echo "$digest_tag" > "$platform_dir/platform_digest_tag"
echo "$tag" > "$platform_dir/tag"
echo "$platform" > "$platform_dir/platform"

# Clean previous extractions
rm -rf "$platform_dir"/file_*

# Extract to temp directory
tmp_dir=$(mktemp -d)
trap "rm -rf $tmp_dir" EXIT

paths=$($FILE_EXTRACTOR "$digest_tag" "$tmp_dir") || exit 1

# Process each extracted file
for path in $paths; do
    file="$tmp_dir/$path"
    [ -f "$file" ] || [ -L "$file" ] || continue

    sha1=$(shasum -a 1 "$file" | cut -d' ' -f1)
    file_dir="$platform_dir/file_$sha1"

    mkdir -p "$file_dir"
    cp "$file" "$file_dir/contents"

    # Add path if not already present
    grep -qxF "/$path" "$file_dir/paths" 2>/dev/null || echo "/$path" >> "$file_dir/paths"
done
