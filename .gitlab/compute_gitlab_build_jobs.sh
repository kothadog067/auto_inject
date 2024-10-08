#!/bin/bash

# This script manages the actions needed for the current event in the gitlab pipeline.

# The script will create a gitlab-ci-build.yml file with the correct INJECT_VERSION value to be used in the build pipeline:
# - If the INJECT_VERSION is not available, the script will create the gitlab-ci-build.yml file with the default INJECT_VERSION value.
# - If the INJECT_VERSION is available, the script will create the gitlab-ci-build.yml file with the INJECT_VERSION value.
#
set -e

if [ -n "$CI_COMMIT_TAG" ]; then
    echo "Extracting version from commit tag"
    if ! [[ $CI_COMMIT_TAG =~ ^v[0-9]+\.[0-9]+\.[0-9]+ ]]; then
        echo "CI_COMMIT_TAG should be semver compliant and of the format vX.Y.Z."
        exit 1
    fi
    echo -n "${CI_COMMIT_TAG##v}" > version
else
    echo "Generating version"
    echo CI_JOB_ID=$CI_JOB_ID
    echo CI_COMMIT_REF_NAME=$CI_COMMIT_REF_NAME
    echo CI_COMMIT_SHA=$CI_COMMIT_SHA
    .gitlab/patch_dev_version.sh glci $CI_JOB_ID $CI_COMMIT_REF_NAME $CI_COMMIT_SHA
fi

echo "INJECT_VERSION: $(<version)"
