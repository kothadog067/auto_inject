#!/bin/bash

set -euo pipefail
SCRIPTPATH=$(dirname $(realpath $0))

local_deps=("${SCRIPTPATH}/src/readelf.Dockerfile" "${SCRIPTPATH}/readelf.sh" "${SCRIPTPATH}/src/extract_version_offset.sh")
combined_sha=$(sha256sum ${local_deps[@]} | sha256sum | awk '{print $1}')

#check if tag exists
if ! docker image inspect readelf:${combined_sha} > /dev/null 2>&1; then
    docker buildx build -f ${SCRIPTPATH}/src/readelf.Dockerfile -t readelf:${combined_sha} ${SCRIPTPATH}/src
fi

# mount pwd where the script is to be executed to /pwd and set it as working directory
docker run --rm -v $(pwd):/pwd -w /pwd readelf:${combined_sha} readelf "$@"
