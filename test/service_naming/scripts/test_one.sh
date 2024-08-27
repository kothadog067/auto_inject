#!/bin/bash

set -e

test=$1
app_port=$2
test_tracer_default=$3

echo "Building containers for $test"
TEST_GENERATE_DD_SERVICE=true TEST_APP=$test APP_PORT=$app_port docker compose build
echo "Testing $test with service name generation"
TEST_GENERATE_DD_SERVICE=true TEST_APP=$test APP_PORT=$app_port docker compose up -d
# print container logs in background (will be terminated when docker compose down is called)
docker compose logs -f &
APP_PORT=$app_port scripts/request_and_test.sh $test
docker compose down
if $test_tracer_default; then
  echo "Testing $test without service name generation"
  TEST_GENERATE_DD_SERVICE=false TEST_APP=$test APP_PORT=$app_port docker compose up -d
  # print container logs in background (will be terminated when docker compose down is called)
  docker compose logs -f &
  APP_PORT=$app_port scripts/request_and_test.sh $test
  docker compose down
else
  echo "Skipping $test without service name generation"
fi