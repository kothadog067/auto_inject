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

3. Clone this repo if not done already:

```bash
    cd ~
    git clone https://github.com/DataDog/auto_inject.git
```

4. Build the preload library:
```bash
    # build preload library
    cd ld_preload || exit
    gcc -std=c99 -o launcher.preload.so -shared launcher.preload.c -Wall -Wfatal-errors -fPIC -g -ldl
    cd ..
```

5. Create an inject directory and copy over the shared library and the ld.so.preload file we're going to use to point to our shared library:

```bash
    mkdir -p inject
    
    # copy over preload library
    cp ld_preload/launcher.preload.so inject
    
    # copy cover the ld.so.preload file
    cp ld.so.preload inject
    
    cd inject || exit
```

6. Download the Java tracer:

```bash
    curl -Lo dd-java-agent.jar https://dtdg.co/latest-java-tracer
```

7. Download the node tracer:

```bash
    npm init -y
    npm install dd-trace
```

If node is not installed, you'll need to do the following:

```shell
    curl -sL https://deb.nodesource.com/setup_16.x | sudo -E bash -
    sudo apt install nodejs
```

8. Download the .net tracer:
    1. Go to https://github.com/DataDog/dd-trace-dotnet/releases and download the appropriate installer for your platform
    2. Run the installation process for your platform:
        - Debian or Ubuntu:
          `sudo dpkg -i ./datadog-dotnet-apm_<TRACER_VERSION>_amd64.deb && /opt/datadog/createLogPath.sh`
        - CentOS or Fedora: `sudo rpm -Uvh datadog-dotnet-apm<TRACER_VERSION>-1.x86_64.rpm && /opt/datadog/createLogPath.sh`
        - Alpine or other musl-based distributions: `sudo tar -C /opt/datadog -xzf datadog-dotnet-apm<TRACER_VERSION>-musl.tar.gz && sh /opt/datadog/createLogPath.sh`
        - Other distributions: `sudo tar -C /opt/datadog -xzf datadog-dotnet-apm<TRACER_VERSION>-tar.gz && /opt/datadog/createLogPath.sh`

9. Make the directory where the tracer library will be injected from:

```bash 
    cd ..
    
    sudo rm -rf /opt/datadog/inject
    sudo mkdir -p /opt/datadog/inject
```

10. Copy over our inject directory and fix the permissions on it so that it's owned by dd-agent:

```bash
      sudo cp -r inject /opt/datadog
      if id dd-agent &>/dev/null; then
        sudo chown -R dd-agent:dd-agent /opt/datadog
      else
        echo 'user dd-agent not present; run "sudo chown -R dd-agent:dd-agent /opt/datadog" when it is'
      fi
```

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

### Local Service support ###
*If* you want to instrument Java, Node, or .NET apps running directly on this host, copy the `/opt/datadog/inject/ld.so.preload` file to `/etc/ld.so.preload`:

```shell
    sudo cp /opt/datadog/inject/ld.so.preload /etc/ld.so.preload
```

Then log out and log back in again. You can now run any Java or Node apps directly on this host and they will be automatically instrumented with tracing.

As a test, `ls` is also automatically instrumented. The launcher adds a `-l` parameter to `ls`.

Automatic instrumentation is disabled by setting the environment variable `DD_AUTO_INSTRUMENT=N` . Other
valid values to disable automatic instrumentation are `n`, `FALSE`, `false`, and `0`.

### Docker support ###

*If* you want to automatically instrument apps running within docker containers on the same host as the agent, you need to 
mount two things when the images are launched. 

For docker-compose, add the following lines to each service:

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
1. Enable/disable shared lib stderr output via an environment variable.
2. Write a Makefile.
3. Add additional languages/configurations
4. Figure out how to integrate this with the datadog agent so the .so is installed by it.
5. Port to Windows.
6. Confirm/fix on Mac OS.
7. See if these techniques work with ECS.
8. See if we can get these techniques to work with the datadog-agent in a docker container.


## Integration tests

To run the integration tests locally you just need:

- Docker
- Pytest (Python 3.11+ recommended)

### Setup

```bash
$ python3 -m venv .venv
$ source .venv/bin/activate
$ pip install -r requirements.txt
```


### Running the tests

```bash
$ pytest -v -n auto
```

## GitLab CI

GitLab CI is responsible for creating packages and launching automated integration tests (system-tests onboarding).
You can generate the packages (deb and rpm) and lauch the system-tests/OnBoarding tests from your PR, adding the label "run_onboarding_tests" to your PR.

There is a main pipeline (.gitlab-ci.yml) that compute the actions that the CI should do for every event in the repository.
The script "gitlab/compute_gitlab_build_jobs.sh" will check the source of the event and generate the second pipeline that will be fired.
This script "gitlab/compute_gitlab_build_jobs.sh" the actions needed for the current event in the gitlab pipeline.

Diferent actions are taken depending on the event:
 - If the event is a commit on the main branch, the script will run the patch_dev_version.sh script to calculate the version of the inject.
 - If the event is a commit on a PR, the script will check:
   * if the PR contains the label 'run_onboarding_tests'. If the label is present, the script will run the patch_dev_version.sh script to calculate the version of the inject.
   * if the PR doesn't contain the label 'run_onboarding_tests', the script will not run the patch_dev_version.sh script and will not crete the deb/rpm packages (only compiles).
 - If the event is a commit on a tag, the script will extract the version from the tag and will use it as the INJECT_VERSION.
 
The script will create a gitlab-ci-build.yml file with the correct INJECT_VERSION value to be used in the build pipeline:
 - If the INJECT_VERSION is not available, the script will create the gitlab-ci-build.yml file with the default INJECT_VERSION value.
 - If the INJECT_VERSION is available, the script will create the gitlab-ci-build.yml file with the INJECT_VERSION value.

## Algorithms for service name detection

A detailed description is available [here](service_name_detection.md)
