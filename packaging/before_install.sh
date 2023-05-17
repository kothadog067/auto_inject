#!/bin/bash

BASE_APM_PATH="/opt/datadog/apm"

mkdir -p $BASE_APM_PATH
chown -R root:root $BASE_APM_PATH
chmod -R 755 $BASE_APM_PATH
