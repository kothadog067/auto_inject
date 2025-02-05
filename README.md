# Auto-injection

This repo is dedicated to inject tracers in new processes runtime on linux hosts.

## Setup

### With datadog-installer

Install on linux
```bash
# setup datadog-installer
DD_NO_AGENT_INSTALL=true DD_INSTALLER=true DD_API_KEY=deadbeef DD_SITE="datadoghq.com"  bash -c "$(curl -L https://s3.amazonaws.com/dd-agent/scripts/install_script_agent7.sh)" 
# install datadog-agent (required)
sudo datadog-installer install "oci://gcr.io/datadoghq/agent-package:latest"
# install and injector instruments host and docker by default
sudo datadog-installer install "oci://gcr.io/datadoghq/apm-inject-package:latest"
# install java tracer
sudo datadog-installer install "oci://gcr.io/datadoghq/apm-library-java-package:latest"
```

| Variable       | Context             | Values                                                                                     |
|----------------|---------------------|--------------------------------------------------------------------------------------------|
| `$PACKAGE`     | prod release        | agent-package, apm-inject-package, apm-library-java-package, apm-library-dotnet-package,   |
|                |                     | apm-library-ruby-package, apm-library-python-package, apm-library-js-package               |
| `$PACKAGE`     | staging release     | installer-package-dev                                                                      |
| `$REPOSITORY`  | public              | public.ecr.aws/datadog, docker.io/datadog, gcr.io/datadoghq                                |
| `$REPOSITORY`  | internal            | registry.ddbuild.io/ci/remote-updates, 669783387624.dkr.ecr.us-east-1.amazonaws.com        |

Discover available packages on a repository
```bash
# install crane with `brew install crane`
# crane ls $REPOSITORY:$PACKAGE
crane ls gcr.io/datadoghq/apm-inject-package
```

Download an OCI on your machine
```bash
# install datadog-packages cli with `go install github.com/DataDog/datadog-packages/cmd/datadog-package`
datadog-package decompose --os linux $REPOSITORY/$PACKAGE_NAME:$IMAGE_TAG ./decompose_oci
```
Instrument, uninstrument with datadog-installer cli
```bash
sudo datadog-installer apm
Interact with the APM auto-injector

Usage:
  datadog-installer apm [command]

Available Commands:
  instrument   Instrument APM auto-injection for a host or docker. Defaults to both.
  uninstrument Uninstrument APM auto-injection for a host or docker. Defaults to both.
```

### With DEB/RPM packages

```bash
# install deb/rpm gpg signing keys, agent (required) and injector instruments execve and docker
DD_APM_INSTRUMENTATION_ENABLED=all DD_API_KEY=deadbeef DD_SITE="datadoghq.com" bash -c "$(curl -L https://s3.amazonaws.com/dd-agent/scripts/install_script_agent7.sh)" 

# install tracers (deb)
sudo apt-get install -y datadog-apm-library-java
# sudo apt-get install -y datadog-apm-library-(java|js|python|dotnet|ruby) 

# install tracers (rpm)
# sudo yum -y install datadog-apm-library-java
# sudo yum -y install datadog-apm-library-(java|js|python|dotnet|ruby) 
```

## Building locally

It is recommended that you specify both `INSTALL_PATH` and `INJECT_VERSION`.  
If you don't set either `INSTALL_PATH` or `INJECT_VERSION`, the build fails.  
If you set only `INSTALL_PATH`, the Go processor will report the version as "unknown".  
If you set only `INJECT_VERSION`, `INSTALL_PATH` will be initialized to `/opt/datadog-packages/datadog-apm-inject/${INJECT_VERSION}-1`

```bash
export INSTALL_PATH="~/dd/auto_inject/preload_go"
export INJECT_VERSION="1.2.3-dev"
make
```

## Unit Tests

There are unit tests in `./preload_go` for the go portion of the injector and unit tests in `./src` for the C portion.
C unit tests use the following single header library [utest.h](https://github.com/sheredom/utest.h/tree/25c4a9d78df0fb12e6c5364bc811f7f675e9dcb3) 

To run the tests, you can run `make test`


### C Unit Tests

To run just the C tests, run `make test` in `./src`.
This will produce a test binary (under `src/tests/test_bin`) that will be run.

```
# Run all tests
make test

# run a subset of tests starting with version.
make test FILTER='version.*'

# list all tests
make list-tests
```

## Integration tests

To run the integration tests locally you just need:

- Docker
- Pytest (Python 3.11+ recommended)

### Setup

```bash
python3 -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt
# Reload venv
deactivate && source .venv/bin/activate
```

### Formatting the tests

```bash
source .venv/bin/activate
make fmt_python
```

### Running the tests

```bash
# run all tests
make integration_test

# run particular tests matching test_java*
pytest -vv -k test_java
# run particular parameterized test
pytest -vv -k test_injection -k java_default_config-ubuntu
```

## Releasing

[Link to instructions](https://datadoghq.atlassian.net/wiki/spaces/AO/pages/4059923178/Releasing+the+Injector)


## GitLab CI

GitLab CI is responsible for creating packages and launching automated integration tests (system-tests onboarding).
Each commit will generate oci package and lauch the system-tests/OnBoarding tests.R.

There is a main pipeline (.gitlab-ci.yml) that compute the actions that the CI should do for every event in the repository.
The script ".gitlab/compute_gitlab_build_jobs.sh" will check the source of the event and generate the second pipeline that will be fired.
This script ".gitlab/compute_gitlab_build_jobs.sh" the actions needed for the current event in the gitlab pipeline.


## Release notes
This project follows semver. Bug fixes, breaking changes, new features, etc must be accompanied by a release note. To generate a release note:

```
pip install reno
reno new <short-description-of-change>
```

Document the changes in the generated file, remove the irrelevant sections and commit the release note with the change.
