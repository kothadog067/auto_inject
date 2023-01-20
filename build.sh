#!/bin/bash

# build preload library
#cd ld_preload || exit
#gcc -std=c99 -o launcher.preload.so -shared launcher.preload.c -Wall -Wfatal-errors -fPIC -g -ldl
#
#cd ..

mkdir -p apm/inject

# copy over preload library
gh release download latest-go --clobber
tar -xf go_inject.tar
sudo cp go_inject/* apm/inject
#cp ld_preload/launcher.preload.so inject

# copy cover the ld.so.preload file
#cp ld.so.preload inject

cd apm/inject || exit

mkdir -p apm/library/java

# download java tracer
curl -Lo apm/library/java/dd-java-agent.jar https://dtdg.co/latest-java-tracer

# download node tracer
mkdir -p apm/library/nodejs

cd apm/library/nodejs || exit

npm init -y
npm install dd-trace

cd ../../..

# FIXME this package of .net puts the tracer in the incorrect path
# download .net tracer (assume debian/ubuntu x64)
curl -LO https://github.com/DataDog/dd-trace-dotnet/releases/download/v2.12.0/datadog-dotnet-apm_2.12.0_amd64.deb
sudo dpkg -i ./datadog-dotnet-apm_2.12.0_amd64.deb && sudo /opt/datadog/createLogPath.sh

# copy the inject directory to /opt/datadog/apm/inject
sudo rm -rf /opt/datadog/apm
sudo mkdir -p /opt/datadog/apm
sudo cp -r apm /opt/datadog
if id dd-agent &>/dev/null; then
  sudo chown -R dd-agent:dd-agent /opt/datadog/apm
else
  echo 'user dd-agent not present; run "sudo chown -R dd-agent:dd-agent /opt/datadog/apm" when it is'
fi

# build updated datadog-agent docker image
# first copy the contents of /opt/datadog into ddog/
# copy back here instead of using the inject directory because of .net tracer
cd docker_image || exit
sudo rm -rf ddog
sudo cp -r /opt/datadog ddog
docker build -f Dockerfile.agent -t public.ecr.aws/b1o7r7e0/jonbodner:dd-agent-inject .
