#!/bin/bash

set -e

CONTAINER_NAME="clusteragent-test"
CONTAINER_TAG=$(uuidgen)
CONTAINER_IMAGE="${CONTAINER_NAME}:${CONTAINER_TAG}"
DEV_CONTAINER_NAME="agent-dev"
CONFIG_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && cd ../configs && pwd)"

# Build and push the cluster agent
eval "$(minikube docker-env)"
docker start ${DEV_CONTAINER_NAME}
docker exec -i ${DEV_CONTAINER_NAME} /bin/bash -c "cd ~/go/src/github.com/DataDog/datadog-agent && invoke cluster-agent.hacky-dev-image-build --target-image=${CONTAINER_IMAGE}"
docker stop ${DEV_CONTAINER_NAME}

# Update helm deployment
helm upgrade -n system datadog-agent -f "${CONFIG_DIR}/datadog-values.yaml" --set clusterAgent.image.repository=${CONTAINER_NAME} --set clusterAgent.image.tag=${CONTAINER_TAG}  datadog/datadog


# Print
echo "Cluster Agent image updated to ${CONTAINER_IMAGE}"
echo "This has been applied to helm already, but if you want to change other values, run:"
echo "helm upgrade -n system datadog-agent -f ${CONFIG_DIR}/datadog-values.yaml --set clusterAgent.image.repository=${CONTAINER_NAME} --set clusterAgent.image.tag=${CONTAINER_TAG}  datadog/datadog"