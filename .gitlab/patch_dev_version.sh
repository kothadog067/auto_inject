#!/bin/bash

# This script is used to calculate the version of the inject for the current build (main branch build or PR build)
#  The version is composed by a set component values:
#       - PRE is `dev` to denote being a development version and act as a categorizer.
#       - BUILD starts with git branch sha for grouping, prefixed by `b`.
#       - BUILD has CI run id for traceability, prefixed by `gha` or `glci` for identification.
#       - BUILD has commit next for traceability, prefixed git-describe style by `g` for identification.
#
# The version is store on the auto_inject.version file and is used by the build pipeline 
# to inject the version into the build artifacts.

set -e

echo CI=$1
echo MONOTONIC_ID=$2
echo GIT_REF=$3
echo GIT_COMMIT_SHA=$4

#Get last tag version/ last release number
git fetch --depth=500
LAST_TAG_VERSION=$(git tag --sort=creatordate --merged=main | grep -E '[0-9]'  | tail -1)
LAST_TAG_VERSION="${LAST_TAG_VERSION#inject-}"
LAST_TAG_VERSION="${LAST_TAG_VERSION#v}"

git_branch="${3#refs/heads/}"
echo git_branch="${git_branch}"
git_branch_hash=$(echo -n "$git_branch" | sha256sum| cut -c1-6)
echo git_branch_hash="${git_branch_hash}"

#Extract first 8 characters of the commit sha
git_short_sha=${4%%${4##????????}}
echo git_short_sha=$git_short_sha

PRE=dev
echo PRE="${PRE}"
BUILD="b${git_branch_hash}.${1}${2}.g${git_short_sha}"
echo BUILD="${BUILD}"
export INJECT_VERSION=${LAST_TAG_VERSION}-$PRE.${BUILD}
echo "INJECT_VERSION calculated value: ${INJECT_VERSION}" 
echo -n "INJECT_VERSION=$INJECT_VERSION" > auto_inject.version
