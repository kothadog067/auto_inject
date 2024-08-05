#!/bin/bash


## ================ Test setup ========================
# Build the runc binary to the test dir (we're assuming docker has been configured to use it under the `dd-shim` name)
docker_runtime="dd-shim"
pushd preload_go > /dev/null || exit
  GOOS=linux go build -o ../test/ddrunc ./cmd/auto_inject_runc
popd > /dev/null || exit

# Create a network for the tests if it doesn't already exist
docker_network="dd-docker-inject-test-network"
if ! docker network inspect "$docker_network" &>/dev/null; then
  docker network create "$docker_network" > /dev/null
fi

# Run the test agent to assert data from test cases
test_agent_container_id=$(docker run --network="$docker_network" -d ghcr.io/datadog/dd-apm-test-agent/ddapm-test-agent:v1.17.0)

function fail() {
  echo "Integration test $CURRENT_TEST failed check logs: $TEST_LOGFILE"
  # Kill test agent
  docker kill "$test_agent_container_id" > /dev/null
  exit 1
}

function logfile() {
  mktemp
}


## ============== Run the integration tests ======================
export DD_APM_INSTRUMENTATION_DEBUG=true


## Test case: python direct command
## Expected: a trace is sent to the agent
CURRENT_TEST="python_direct_command"
TEST_LOGFILE=$(logfile)
docker run \
   --runtime=$docker_runtime \
   --network=$docker_network \
   python:3.11 "python -c 'import ddtrace; ddtrace.tracer.trace(__name__).finish()'"
traces=$(docker exec "$test_agent_container_id" curl -s localhost:8126/test/session/traces)
fail
