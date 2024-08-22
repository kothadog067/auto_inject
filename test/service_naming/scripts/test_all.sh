#!/bin/bash

set -e

for dir in containers/* ; do
test=${dir##*/}
  echo "Building containers for $test (timeout 5 minutes)"
  TEST_GENERATE_DD_SERVICE=true TEST_APP=$test timeout -v -k 5 300 docker compose build
  echo "Testing $test with service name generation"
  TEST_GENERATE_DD_SERVICE=true TEST_APP=$test docker compose up -d
  # print container logs in background (will be terminated when docker compose down is called)
  docker compose logs -f &
  timeout -v -k 5 120 scripts/request_and_test.sh $test
  docker compose down
  echo "Testing $test without service name generation"
  TEST_GENERATE_DD_SERVICE=false TEST_APP=$test docker compose up -d
  # print container logs in background (will be terminated when docker compose down is called)
  docker compose logs -f &
  timeout -v -k 5 120 scripts/request_and_test.sh $test
  docker compose down
done
