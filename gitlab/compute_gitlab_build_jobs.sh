#!/bin/bash

# This script manages the actions needed for the current event in the gitlab pipeline.

# Diferent actions are taken depending on the event:
# - If the event is a commit on the main branch, the script will run the patch_dev_version.sh script to calculate the version of the inject.
# - If the event is a commit on a PR, the script will check:
#   * if the PR contains the label 'run_onboarding_tests'. If the label is present, the script will run the patch_dev_version.sh script to calculate the version of the inject.
#   * if the PR doesn't contain the label 'run_onboarding_tests', the script will not run the patch_dev_version.sh script and will not crete the deb/rpm packages (only compiles).
# - If the event is a commit on a tag, the script will extract the version from the tag and will use it as the INJECT_VERSION.
# 
# The script will create a gitlab-ci-build.yml file with the correct INJECT_VERSION value to be used in the build pipeline:
# - If the INJECT_VERSION is not available, the script will create the gitlab-ci-build.yml file with the default INJECT_VERSION value.
# - If the INJECT_VERSION is available, the script will create the gitlab-ci-build.yml file with the INJECT_VERSION value.
#
set -e

if [ -z "${INJECT_VERSION}" ]; then
if echo "$CI_COMMIT_TAG" | grep -E "^inject-" ; then
    echo "INJECT_VERSION is available as a commit tag"
    export INJECT_VERSION="${CI_COMMIT_TAG#*-}"
else
    echo "INJECT_VERSION not available as an environment variable or as a commit tag."
    echo "Check if is either a commit on main branch or a commit on a pr with the label 'run_onboarding_tests'"
    if [ "$CI_COMMIT_BRANCH" != "main" ]; then
        echo "Checking if the PR contains the label 'run_onboarding_tests'"
        github_response=$(curl -L \
            -H "Accept: application/vnd.github+json" \
            -H "Authorization: Bearer $GH_TOKEN" \
            -H "X-GitHub-Api-Version: 2022-11-28" \
            "https://api.github.com/search/issues?q=$CI_COMMIT_SHA")
        #Debug: echo "github_response=$github_response"
        gh_response_num_items=$(echo $github_response|jq '.total_count')
        if [ $gh_response_num_items -gt 0 ]; then
            # This commit belong to a PR, check the PR labels
            PR_NUMBER=$(echo $github_response|jq '.items' | jq -r '.[0]'|jq -c '.number')
            is_run_onboarding=$(echo $github_response|jq '.items' | jq -r '.[0]'|jq -c '.labels[] | select(.name | contains("run_onboarding_tests"))')
            if [ -z "$is_run_onboarding" ]
            then
                echo "The PR $PR_NUMBER doesn't contain the 'run_onboarding_tests' label "
                SHOULD_RUN_PACKAGING="false"
            else
                echo "The PR $PR_NUMBER contains the 'run_onboarding_tests' label. Launching the onboarding tests..."
                SHOULD_RUN_PACKAGING="true"
            fi 
        else
            echo "The PR doesn't exist."
            SHOULD_RUN_PACKAGING="false"
        fi    
    fi
    if [[ "$CI_COMMIT_BRANCH" == "main"  || $SHOULD_RUN_PACKAGING == "true" ]]; then
        echo " Running patch_dev_version.sh" 
        echo CI_JOB_ID=$CI_JOB_ID
        echo CI_COMMIT_REF_NAME=$CI_COMMIT_REF_NAME
        echo CI_COMMIT_SHA=$CI_COMMIT_SHA
        sh gitlab/patch_dev_version.sh glci $CI_JOB_ID $CI_COMMIT_REF_NAME $CI_COMMIT_SHA
        source auto_inject.version
    else
        echo "This commits doesn't require to build deb/rpm packages!!!"
    fi         
fi
else
    echo "INJECT_VERSION is available as an environment variable"
fi


if [ -z "${INJECT_VERSION}" ]; then
    echo "Running simple build pipeline"
    cp gitlab/template/gitlab-ci-template.yml gitlab-ci-build.yml
else
    # Inject the version into the gitlab-ci-build.yml file
    echo "Running build pipeline with INJECT_VERSION=${INJECT_VERSION}"
    cp gitlab/template/gitlab-ci-template.yml gitlab-ci-build.yml
    sed -i "s/INJECT_VERSION:/INJECT_VERSION: $INJECT_VERSION/g" gitlab-ci-build.yml
    sed -i 's/description: "Specify the datadog-apm-inject version"/##/g' gitlab-ci-build.yml
    #Debug cat gitlab-ci-build.yml
fi  
