#!/bin/bash

# This script manages the actions needed for the current event in the gitlab pipeline.

# The script will create a gitlab-ci-build.yml file with the correct INJECT_VERSION value to be used in the build pipeline:
# - If the INJECT_VERSION is not available, the script will create the gitlab-ci-build.yml file with the default INJECT_VERSION value.
# - If the INJECT_VERSION is available, the script will create the gitlab-ci-build.yml file with the INJECT_VERSION value.
#
set -e

if [ -z "${INJECT_VERSION}" ]; then
if [ -n "$CI_COMMIT_TAG" ]; then
    echo "INJECT_VERSION is available as a commit tag"
    if ! [[ $CI_COMMIT_TAG =~ ^v?[0-9]+\.[0-9]+\.[0-9]+ ]]; then
        echo "INJECT_VERSION should be semver compliant and start with (v)X.Y.Z. Namely, it can't start with 'inject-'"
        exit 1
    fi
    export INJECT_VERSION="${CI_COMMIT_TAG}"
else
    echo "INJECT_VERSION not available as an environment variable or as a commit tag."
    echo " Running patch_dev_version.sh" 
    echo CI_JOB_ID=$CI_JOB_ID
    echo CI_COMMIT_REF_NAME=$CI_COMMIT_REF_NAME
    echo CI_COMMIT_SHA=$CI_COMMIT_SHA
    sh .gitlab/patch_dev_version.sh glci $CI_JOB_ID $CI_COMMIT_REF_NAME $CI_COMMIT_SHA
    source auto_inject.version    
fi
else
    echo "INJECT_VERSION is available as an environment variable"
fi


if [ -z "${INJECT_VERSION}" ]; then
    echo "Running simple build pipeline"
    cp .gitlab/template/gitlab-ci-template.yml gitlab-ci-build.yml
else
    # Inject the version into the gitlab-ci-build.yml file
    echo "Running build pipeline with INJECT_VERSION=${INJECT_VERSION}"
    cp .gitlab/template/gitlab-ci-template.yml gitlab-ci-build.yml
    sed -i "s/INJECT_VERSION:/INJECT_VERSION: $INJECT_VERSION/g" gitlab-ci-build.yml
    sed -i 's/description: "Specify the datadog-apm-inject version"/##/g' gitlab-ci-build.yml
    #Debug cat gitlab-ci-build.yml
fi  
