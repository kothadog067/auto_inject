#!/bin/bash

set -e



do_http_request() {
  curl -s -o /dev/null --location "http://${APP_HOST:-localhost}:${APP_PORT:-8080}/payment-service/" --fail
}


test_agent_readiness() {
  curl -s -o /dev/null --location "http://${AGENT_HOST:-localhost}:8126/test/traces" --fail 
}


until test_agent_readiness; do echo "Test Agent not yet ready. Retrying"; sleep 5; done
until do_http_request; do echo "Application not yet ready. Retrying"; sleep 5; done
sleep 2
echo "Creating test session"
curl -s "http://${AGENT_HOST:-localhost}:8126/test/session/start?test_session_token=$1" > /dev/null
echo "Making $1 request"
do_http_request
sleep 2
echo "Verifying the collected traces against the snapshot"
curl -s --fail-with-body "http://${AGENT_HOST:-localhost}:8126/test/session/snapshot?test_session_token=$1&ignores=meta.thread.name,metrics.thread.id,metrics.peer.port,metrics._sampling_priority_v1,meta.http.useragent,meta.component,meta.servlet.path,meta.servlet.context,meta.peer.ipv4,resource,meta.http.url,meta.peer.hostname,meta.env,meta.http.url,meta.http.hostname,metrics.record.queue_time_ms,meta._dd.tracer_host,meta._dd.base_service"
