#!/bin/bash

set -e

port_for_app() {
    case $1 in
        'websphere') echo "9080";;
        *) echo "8080";;
    esac
}


# defaults to 10 minutes if not explicitly set
test_timeout=${TEST_TIMEOUT:-600}

for dir in containers/* ; do
  test=${dir##*/}
  app_port="$(port_for_app $test)"
  echo "Starting the $test test case (timeout $test_timeout seconds)"
  timeout -v -k 5 $test_timeout scripts/test_one.sh $test $app_port
  echo "Test case $test completed"
done
