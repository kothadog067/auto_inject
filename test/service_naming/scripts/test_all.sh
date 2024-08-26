#!/bin/bash

set -e

# defaults to 10 minutes if not explicitly set
test_timeout=${TEST_TIMEOUT:-600}

for dir in containers/* ; do
test=${dir##*/}
  echo "Starting the $test test case (timeout $test_timeout seconds)"
  timeout -v -k 5 $test_timeout scripts/test_one.sh $test
  echo "Test case $test completed"
done
