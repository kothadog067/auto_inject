#!/bin/bash

set -e

CONTAINER_NAME="datadog-operator-test"
CONTAINER_TAG=$(uuidgen)
CONTAINER_IMAGE="${CONTAINER_NAME}:${CONTAINER_TAG}"
CONTAINER_CHECK_IMAGE="${CONTAINER_NAME}-check:${CONTAINER_TAG}"

# Build and push the operator.
pushd "${GOPATH}/src/github.com/DataDog/datadog-operator"
make IMG="${CONTAINER_IMAGE}" IMG_CHECK="${CONTAINER_CHECK_IMAGE}" docker-build
minikube image load "${CONTAINER_IMAGE}"
minikube image load "${CONTAINER_CHECK_IMAGE}"
make IMG="${CONTAINER_IMAGE}" IMG_CHECK="${CONTAINER_CHECK_IMAGE}" deploy 
popd
