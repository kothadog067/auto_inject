#!/bin/bash

set -e

colima start --cpu 4 --memory 4 --disk 500
minikube start --driver=docker \
  --mount-string="${GOPATH}:/home/docker/go" \
  --mount
