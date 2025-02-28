#!/bin/bash

set -e

CONFIG_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && cd ../configs && pwd)"
kubectl delete -f "${CONFIG_DIR}/namespaces.yaml"

minikube stop
colima stop
