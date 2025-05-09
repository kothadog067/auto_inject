#!/bin/bash

set -e


CONFIG_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && cd ../configs && pwd)"

# Install operator.
helm repo add datadog https://helm.datadoghq.com
helm repo update
kubectl apply -f "${CONFIG_DIR}/namespaces.yaml"
kubectl -n system create secret generic datadog-secret --from-literal api-key=${DATADOG_API_KEY}
helm install -n system datadog-operator datadog/datadog-operator

# Install the agent.
kubectl -n system apply -f "${CONFIG_DIR}/datadog-operator-agent.yaml"

# Install app.
pushd "${GOPATH}/src/github.com/DataDog/k8s-ssi-v2-testing"
sh run-app.sh apps/python.yaml
popd