#!/bin/bash

set -e

CONTAINER_NAME="clusteragent-test"
CONTAINER_TAG=$(uuidgen)
CONTAINER_IMAGE="${CONTAINER_NAME}:${CONTAINER_TAG}"
DEV_CONTAINER_NAME="datadog_agent_devcontainer"
CONFIG_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && cd ../configs && pwd)"

# Build and push the cluster agent
devcontainer up --workspace-folder "${GOPATH}/src/github.com/DataDog/datadog-agent" --skip-post-create
docker exec -i -u root ${DEV_CONTAINER_NAME} chmod 666 /var/run/docker.sock
docker exec -i ${DEV_CONTAINER_NAME} /bin/bash -c "git config --global --add safe.directory /workspaces/datadog-agent"

docker exec -i ${DEV_CONTAINER_NAME} /bin/bash -c "invoke cluster-agent.hacky-dev-image-build --target-image=${CONTAINER_IMAGE}"
docker stop ${DEV_CONTAINER_NAME}
minikube image load ${CONTAINER_IMAGE}

# Update helm deployment
helm upgrade -n system datadog-agent -f "${CONFIG_DIR}/datadog-values.yaml" --set clusterAgent.image.repository=${CONTAINER_NAME} --set clusterAgent.image.tag=${CONTAINER_TAG}  datadog/datadog


# Print
echo "Cluster Agent image updated to ${CONTAINER_IMAGE}"
echo "This has been applied to helm already, but if you want to change other values, run:"
echo "helm upgrade -n system datadog-agent -f ${CONFIG_DIR}/datadog-values.yaml --set clusterAgent.image.repository=${CONTAINER_NAME} --set clusterAgent.image.tag=${CONTAINER_TAG}  datadog/datadog"