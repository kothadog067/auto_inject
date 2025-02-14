#!/bin/bash

set -e

CONTAINER_NAME="datadog-operator-test"
CONTAINER_TAG=$(uuidgen)
CONTAINER_IMAGE="${CONTAINER_NAME}:${CONTAINER_TAG}"
CONTAINER_CHECK_IMAGE="${CONTAINER_NAME}-check:${CONTAINER_TAG}"

# Build and push the operator.
eval "$(minikube docker-env)"
pushd "${INJECTOR_DEV_ROOT}/datadog-operator"
make IMG="${CONTAINER_IMAGE}" IMG_CHECK="${CONTAINER_CHECK_IMAGE}" docker-build
make IMG="${CONTAINER_IMAGE}" IMG_CHECK="${CONTAINER_CHECK_IMAGE}" deploy 
popd
