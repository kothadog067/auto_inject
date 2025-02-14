#!/bin/bash

set -e

DEV_CONTAINER_NAME="agent-dev"

eval "$(minikube docker-env)"
docker start ${DEV_CONTAINER_NAME} || docker run -d \
  --name ${DEV_CONTAINER_NAME} \
  --init \
  --privileged \
  --platform linux/arm64 \
  --restart unless-stopped \
  --network host \
  -v /var/run/docker.sock:/var/run/docker.sock \
  -v /home/docker/go:/home/datadog/go \
  registry.ddbuild.io/ci/datadog-agent-devenv:1-arm64
docker exec -i -u root ${DEV_CONTAINER_NAME} chmod 666 /var/run/docker.sock
docker exec -i ${DEV_CONTAINER_NAME} /bin/bash -c "git config --global --add safe.directory /home/datadog/go/src/github.com/DataDog/datadog-agent"
docker exec -i ${DEV_CONTAINER_NAME} /bin/bash -c "cd ~/go/src/github.com/DataDog/datadog-agent && invoke install-tools"