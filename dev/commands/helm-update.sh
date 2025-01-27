#!/bin/bash

set -e

CONFIG_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && cd ../configs && pwd)"

helm upgrade -n system datadog-agent -f "${CONFIG_DIR}/datadog-values.yaml" datadog/datadog
