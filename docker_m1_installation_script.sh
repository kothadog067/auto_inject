/bin/bash

# building for arm64/linux and running in a docker container 
# This script is for running for with host injection inside of a docker container on an M1 Mac
# It does NOT support docker injection (docker injection will NOT work on a Mac)

# on an M1 Mac:
# docker run -it ubuntu:20.04

# install what you need
apt update
apt upgrade
apt install git
apt install make
apt install gcc
apt install vim
apt install curl
apt-get install uuid-dev
curl -LO https://go.dev/dl/go1.19.4.linux-arm64.tar.gz
tar -xzf go1.19.4.linux-arm64.tar.gz 
export PATH=$PATH:$HOME/go/bin

# setup gh so you can download the source code
curl -fsSL https://cli.github.com/packages/githubcli-archive-keyring.gpg | dd of=/usr/share/keyrings/githubcli-archive-keyring.gpg \
&& chmod go+r /usr/share/keyrings/githubcli-archive-keyring.gpg \
&& echo "deb [arch=$(dpkg --print-architecture) signed-by=/usr/share/keyrings/githubcli-archive-keyring.gpg] https://cli.github.com/packages stable main" | tee /etc/apt/sources.list.d/github-cli.list > /dev/null \
&& apt update \
&& apt install gh -y

# auth with gh
gh auth login

# select: 
# ? What account do you want to log into? GitHub.com
# ? What is your preferred protocol for Git operations? HTTPS
# ? Authenticate Git with your GitHub credentials? Yes
# ? How would you like to authenticate GitHub CLI? Login with a web browser

# download source and build
gh repo clone DataDog/auto_inject
cd auto_inject/preload_go
make

# create the distribution
mkdir go_inject
mv process auto_inject_runc launcher.preload.so go_inject/
cp ../ld.so.preload go_inject/
cp docker/daemon.json go_inject/
cp docker/install.sh go_inject/
tar -cf go_inject.tar go_inject
mv go_inject.tar ~

# finish the installation
apt install openjdk-17-jdk -y
curl -sL https://deb.nodesource.com/setup_16.x | bash -
apt install nodejs -y
tar -xf go_inject.tar 
mv go_inject inject
cd inject || exit
curl -Lo dd-java-agent.jar https://dtdg.co/latest-java-tracer
npm init -y
npm install dd-trace
cd ..
curl -LO https://github.com/DataDog/dd-trace-dotnet/releases/download/v2.12.0/datadog-dotnet-apm_2.12.0_arm64.deb
dpkg -i ./datadog-dotnet-apm_2.12.0_arm64.deb && /opt/datadog/createLogPath.sh
rm -rf /opt/datadog/inject
mkdir -p /opt/datadog/inject
cp -r inject /opt/datadog

# install DD-AGENT WITH YOUR API KEY!!!
DD_AGENT_MAJOR_VERSION=7 DD_API_KEY=${DD_API_KEY} DD_SITE="datadoghq.com" bash -c "$(curl -L https://s3.amazonaws.com/dd-agent/scripts/install_script.sh)"

# enable UDS for DD-Agent
chown -R dd-agent:dd-agent /opt/datadog
cp /etc/datadog-agent/datadog.yaml datadog.yaml
cat << END >> datadog.yaml
apm_config:
 enabled: true
 receiver_socket: /opt/datadog/inject/apm.socket
END
cp datadog.yaml /etc/datadog-agent/datadog.yaml
service datadog-agent restart

# clean up some temp files
rm datadog-dotnet-apm_2.12.0_arm64.deb 
rm datadog.yaml 
rm ddagent-install.log 
rm go_inject.tar 
rm -rf inject

# launch a bash shell with the injection library loaded
LD_PRELOAD=/opt/datadog/inject/launcher.preload.so bash

# instrument some stuff (but test other things!)
gh repo clone DataDog/launcher_sample_host_apps
cd launcher_sample_host_apps/
cd notes/
./mvnw package
cd ../calendar/
./mvnw package
cd ../node-notes-app/
npm install
cd ../notes/
DD_CONFIG_SOURCES=BASIC java -jar target/notes-0.0.1-SNAPSHOT.jar &
cd ../calendar/
DD_CONFIG_SOURCES=BASIC java -jar target/calendar-0.0.1-SNAPSHOT.jar &
cd ../node-notes-app/
DD_CONFIG_SOURCES=BASIC node index.js &

# run some commands 
curl localhost:4000/api/notes
curl -X POST 'localhost:4000/api/notes?desc=asdf&add_date=y’
curl localhost:4000/api/notes

# go look in DD UI
