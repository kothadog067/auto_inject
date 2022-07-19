# Auto-injection experiments

This repo is for exploring ways to automatically inject tracers into customer processes.

There are two methods being explored in this repo: using eBPF and using LD_PRELOAD. Another approach using binfmt_misc has been proposed by Pawel and an early POC can be found at https://github.com/DataDog/apm-cli-poc .

The eBPF approach is still not-functional. It may never be.

The LD_PRELOAD approach needs testing and review, but is close to an alpha stage. The RFC will be written soon.

Both approaches are Linux-only at this time.

## LD_PRELOAD Set-up

0. Create a Linux instance. You will need to make sure that `gcc`, `docker`, `docker-compose`, `vim`, and maybe some other tools are installed. If a step complains, `apt install`/`yum install` the missing component.
Docker install instructions for Ubuntu (from https://docs.docker.com/engine/install/ubuntu/):

```shell
    sudo apt-get update
    sudo apt-get install \
        ca-certificates \
        curl \
        gnupg \
        lsb-release
    sudo mkdir -p /etc/apt/keyrings
    curl -fsSL https://download.docker.com/linux/ubuntu/gpg | sudo gpg --dearmor -o /etc/apt/keyrings/docker.gpg
    echo \
      "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.gpg] https://download.docker.com/linux/ubuntu \
      $(lsb_release -cs) stable" | sudo tee /etc/apt/sources.list.d/docker.list > /dev/null
    sudo apt-get update
    sudo apt-get install docker-ce docker-ce-cli containerd.io docker-compose-plugin
    sudo groupadd docker
    sudo usermod -aG docker $USER
```
(log in and out to have the docker group addition take hold)

1. Install a datadog agent: 

```bash
    DD_AGENT_MAJOR_VERSION=7 DD_API_KEY=YOUR_API_KEY DD_SITE="datadoghq.com" bash -c $(curl -L https://s3.amazonaws.com/dd-agent/scripts/install_script.sh)
```

2. Edit `/etc/datadog-agent/datadog.yaml` to enable the Unix domain socket for APM:

```yaml
    apm_config:
     enabled: true
     receiver_socket: /opt/datadog/inject/apm.socket
```
3. Make the directory where the tracer library will be injected from:

```bash 
    sudo mkdir -p /opt/datadog/inject && cd /opt/datadog/inject
```
4. Make the directory accessible by the agent by giving it permission. Future calls will need sudo to access the `/opt/datadog/inject` directory for manual installs but it will be accessible by the agent for tracing and more.

```bash
    sudo chown dd-agent -R /opt/datadog/inject 
``` 

5. Download the Java tracer library with `sudo wget -O dd-java-agent.jar https://dtdg.co/latest-java-tracer`
6. Install the node tracer library:

```shell
    sudo npm init -y
    sudo npm install dd-trace
```
If node is not installed, you'll need to do the following:

```shell
    curl -sL https://deb.nodesource.com/setup_16.x | sudo -E bash -
    sudo apt install nodejs
```
7. Install the .net core tracer library:
   1. Go to https://github.com/DataDog/dd-trace-dotnet/releases and download the appropriate installer for your platform
   2. Run the installation process for your platform:
      - Debian or Ubuntu:
        `sudo dpkg -i ./datadog-dotnet-apm_<TRACER_VERSION>_amd64.deb && /opt/datadog/createLogPath.sh`
      - CentOS or Fedora: `sudo rpm -Uvh datadog-dotnet-apm<TRACER_VERSION>-1.x86_64.rpm && /opt/datadog/createLogPath.sh`
      - Alpine or other musl-based distributions: `sudo tar -C /opt/datadog -xzf datadog-dotnet-apm<TRACER_VERSION>-musl.tar.gz && sh /opt/datadog/createLogPath.sh`
      - Other distributions: `sudo tar -C /opt/datadog -xzf datadog-dotnet-apm<TRACER_VERSION>-tar.gz && /opt/datadog/createLogPath.sh`

8. Clone this repo if not done already. Compile library C code and put in inject folder

```shell
    cd ~
    git clone https://github.com/DataDog/auto_inject.git
    cd ld_preload
    gcc -std=c99 -o launcher.preload.so -shared launcher.preload.c -Wall -Wfatal-errors -fPIC -g -ldl
    sudo cp launcher.preload.so /opt/datadog/inject
```

9. Open preload file and add the location of the library (
    `/opt/datadog/inject/launcher.preload.so`) in it.

```shell
    sudo vim /etc/ld.so.preload 
``` 

10. Exit your shell and re-load it
11. Restart datadog agent to see effects

```shell
    sudo service datadog-agent restart
```

If you look in the `/opt/datadog/inject` directory (with permissions) you should now see:

```shell
    apm.socket
    dd-java-agent.jar
    launcher.preload.so
    node_modules
    package-lock.json
    package.json
```

You can now run any Java or Node apps directly on this host and they will be automatically instrumented with tracing.

As a test, `ls` is also automatically instrumented. The launcher adds a `-l` parameter to `ls`.

Automatic instrumentation of Java and Node is disabled by setting the environment variable `DD_AUTO_INSTRUMENT=N` . Other
valid values to disable automatic instrumentation are `n`, `FALSE`, `false`, and `0`.

### Docker support ###

In order to automatically instrument apps running within docker containers on the same host as the agent, you need to 
mount two things when the images are launched. For docker-compose, add the following lines to each service:

```yaml
    volumes: 
      - /opt/datadog/inject/ld.so.preload:/etc/ld.so.preload:ro
      - /opt/datadog:/opt/datadog:ro
```

For example, the configuration for the sample tomcat application (see below) is:

```yaml
  tomcat:
    container_name: tomcat
    build:
      context: .
      dockerfile: Dockerfile.tomcat
    command: /home/apache-tomcat-9.0.63/bin/catalina.sh run
    volumes: 
      - /opt/datadog/inject/ld.so.preload:/etc/ld.so.preload:ro
      - /opt/datadog:/opt/datadog:ro
    ports:
      - "8080:8080"
    depends_on:
      - db
```

and the sample node application is:

```yaml
  node:
    container_name: node
    restart: always
    build:
      context: .
      dockerfile: Dockerfile.node
    volumes: 
      - /opt/datadog/inject/ld.so.preload:/etc/ld.so.preload:ro
      - /opt/datadog:/opt/datadog:ro
    ports:
      - "4000:4000"
    depends_on:
      - db
      - tomcat
```

If you are using docker directly, add -v flags:

```shell
    docker run -v /opt/datadog/inject/ld.so.preload:/etc/ld.so.preload -v /opt/datadog:/opt/datadog
```

### Mac OS support

This is untested, but in theory, you should be able to get this to work by compiling with `clang` and setting the `DYLD_INSERT_LIBRARIES` environment variable:

```shell
    set env DYLD_INSERT_LIBRARIES /opt/datadog/inject/launcher.preload.dylib
```

This is currently untested.

## Sample Applications

The github repo https://github.com/DataDog/launcher_sample_apps has sample Java and node applications, Dockerfiles, and a docker-compose file to
run the sample apps and a small postgres database. You can build and run these apps either directly on the host or in docker.

## TODO
1. Get this C code reviewed and rewritten, maybe in Rust.
2. Enable/disable shared lib stderr output via an environment variable.
3. Write a Makefile.
4. Get an RFC written to gather feedback
   1. RFC written
5. Add additional languages/configurations
6. Figure out how to integrate this with the datadog agent so the .so is installed by it.
7. Figure out why profiling isn't profiling (is this a docker-only problem?). Also no logs.
   1. Profiling is working, logs remains to be investigated
8. Port to Windows.
9. Confirm/fix on Mac OS.
10. See if these techniques work with ECS.
11. See if we can get these techniques to work with the datadog-agent in a docker container.
