#!/bin/bash

set -ex
SCRIPTPATH=$(dirname $(realpath $0))
cd $SCRIPTPATH


docker build -t nginx-versions-analysis -f first.Dockerfile .
docker run --rm -v $SCRIPTPATH/output:/output nginx-versions-analysis
