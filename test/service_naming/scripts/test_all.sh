#!/bin/bash

set -e

for dir in containers/* ; do
test=${dir##*/}
  echo "Testing $test with service name generation"
  TEST_GENERATE_DD_SERVICE=true TEST_APP=$test docker compose up -d
  scripts/request_and_test.sh $test
  docker compose down
  echo "Testing $test without service name generation"
  TEST_GENERATE_DD_SERVICE=false TEST_APP=$test docker compose up -d
  scripts/request_and_test.sh $test
  docker compose down
done
