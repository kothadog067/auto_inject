#!/bin/bash

BASE_APM_PATH="/opt/datadog/apm"

# Root user detection
if [[ $UID = "0" ]]; then
    sudo_cmd=''
else
    sudo_cmd='sudo'
fi

$sudo_cmd sh -c "mkdir -p $BASE_APM_PATH"
$sudo_cmd sh -c "chown -R root:root $BASE_APM_PATH"
$sudo_cmd sh -c "chmod -R 755 $BASE_APM_PATH"
