#!/bin/bash

# install java (to run java apps)
sudo apt install openjdk-17-jdk -y

# install node 16 (to run node apps and install node tracer)
curl -sL https://deb.nodesource.com/setup_16.x | sudo -E bash -
sudo apt install nodejs -y

# install github cli (gh)
curl -fsSL https://cli.github.com/packages/githubcli-archive-keyring.gpg | sudo dd of=/usr/share/keyrings/githubcli-archive-keyring.gpg \
&& sudo chmod go+r /usr/share/keyrings/githubcli-archive-keyring.gpg \
&& echo "deb [arch=$(dpkg --print-architecture) signed-by=/usr/share/keyrings/githubcli-archive-keyring.gpg] https://cli.github.com/packages stable main" | sudo tee /etc/apt/sources.list.d/github-cli.list > /dev/null \
&& sudo apt update \
&& sudo apt install gh -y

#login to github via web browser (may have to paste in URL https://github.com/login/device)
gh auth login

gh release -R DataDog/auto_inject download latest-go
tar -xf go_inject.tar
mv go_inject inject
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

# enable UDS support to the agent
sudo cp /etc/datadog-agent/datadog.yaml datadog.yaml
sudo chown ubuntu:ubuntu datadog.yaml

cat << END >> datadog.yaml
apm_config:
 enabled: true
 receiver_socket: /opt/datadog/inject/apm.socket
END

sudo cp datadog.yaml /etc/datadog-agent/datadog.yaml

# bounce the agent
sudo service datadog-agent restart

# enable docker (if docker is installed)
sudo cp /opt/datadog/inject/auto_inject_runc /usr/local/bin
sudo cp /opt/datadog/inject/daemon.json /etc/docker
sudo systemctl reload docker

# clean up
rm datadog-dotnet-apm_2.12.0_amd64.deb
rm datadog.yaml
rm ddagent-install.log
rm go_inject.tar 
rm -rf inject

# enable preload
sudo cp /opt/datadog/inject/ld.so.preload /etc/ld.so.preload

# exit the shell and log back in again
