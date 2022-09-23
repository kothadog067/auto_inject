#!/bin/bash

# build preload library
#cd ld_preload || exit
#gcc -std=c99 -o launcher.preload.so -shared launcher.preload.c -Wall -Wfatal-errors -fPIC -g -ldl
#
#cd ..

mkdir -p inject

# copy over preload library
gh release download latest-go --clobber
tar -xf go_inject.tar
sudo cp go_inject/* inject
#cp ld_preload/launcher.preload.so inject

# copy cover the ld.so.preload file
#cp ld.so.preload inject

cd inject || exit

# download java tracer
curl -Lo dd-java-agent.jar https://dtdg.co/latest-java-tracer

# download node tracer
npm init -y
npm install dd-trace

# download .net tracer (assume debian/ubuntu x64)
cd ..
curl -LO https://github.com/DataDog/dd-trace-dotnet/releases/download/v2.12.0/datadog-dotnet-apm_2.12.0_amd64.deb
sudo dpkg -i ./datadog-dotnet-apm_2.12.0_amd64.deb && sudo /opt/datadog/createLogPath.sh

# copy the inject directory to /opt/datadog/inject
sudo rm -rf /opt/datadog/inject
sudo mkdir -p /opt/datadog/inject
sudo cp -r inject /opt/datadog
if id dd-agent &>/dev/null; then
  sudo chown -R dd-agent:dd-agent /opt/datadog
else
  echo 'user dd-agent not present; run "sudo chown -R dd-agent:dd-agent /opt/datadog" when it is'
fi

# build updated datadog-agent docker image
# first copy the contents of /opt/datadog into ddog/
# copy back here instead of using the inject directory because of .net tracer
cd docker_image || exit
sudo rm -rf ddog
sudo cp -r /opt/datadog ddog
docker build -f Dockerfile.agent -t public.ecr.aws/b1o7r7e0/jonbodner:dd-agent-inject .
