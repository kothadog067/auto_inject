#!/bin/bash

set -e

port_for_app() {
    case $1 in
        'websphere') echo "9080";;
        *) echo "8080";;
    esac
}

test_tracer_default() {
  case $1 in
          'python') echo "false";;
          *) echo "true";;
  esac
}

# defaults to 10 minutes if not explicitly set
test_timeout=${TEST_TIMEOUT:-600}

for dir in containers/* ; do
  test=${dir##*/}
  app_port="$(port_for_app $test)"
  test_tracer_default_naming="$(test_tracer_default $test)"
  echo "Starting the $test test case (timeout $test_timeout seconds)"
  timeout -v -k 5 $test_timeout scripts/test_one.sh $test $app_port $test_tracer_default_naming
  echo "Test case $test completed"
done
