#!/bin/bash

# build preload library
cd ld_preload || exit
gcc -std=c99 -o launcher.preload.so -shared launcher.preload.c -Wall -Wfatal-errors -fPIC -g -ldl

cd ..

mkdir -p inject

# copy over preload library
cp ld_preload/launcher.preload.so inject

# copy cover the ld.so.preload file
cp ld.so.preload inject

cd inject || exit

# download java tracer
wget -O dd-java-agent.jar https://dtdg.co/latest-java-tracer

# download node tracer
npm init -y
npm install dd-trace

# copy the inject directory to /opt/datadog/inject
cd ..

sudo rm -rf /opt/datadog/inject
sudo mkdir -p /opt/datadog/inject
sudo cp -r inject /opt/datadog
if id dd-agent &>/dev/null; then
  sudo chown -R dd-agent:dd-agent /opt/datadog
else
  echo 'user dd-agent not present; run "sudo chown -R dd-agent:dd-agent /opt/datadog" when it is'
fi