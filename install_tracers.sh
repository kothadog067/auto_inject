#!/bin/bash
mkdir -p inject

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
