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
To clean\build both go and c sources:
```bash
make clean
make build
```

To build\clean\install language specific `make <cmd>-<lang>`:
```bash
make build-c # to build the c source
make build-go # to build the go source

make clean-c # to clean the c build
make clean-go # to clean the c build
```


## Integration tests

To run the integration tests locally you just need:

- Docker
- Pytest (Python 3.11+ recommended)

### Test using Makefile:

This will also verify dependencies, and automatically will setup the enviroment

```bash
# Run specific tests
make test TESTS="test_injection java_default_config-ubuntu"

# Run all tests:
make test-all

# Pass command line arguments to pytest (for example -s)
make test PYTEST_CMDLINE_ARGS=-s

# Set verbosity:
make test TEST_VERBOSITY=vvv

```

### Manual:
#### Setup

```bash
python3 -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt
# Reload venv
deactivate && source .venv/bin/activate
```

#### Formatting the tests

```bash
source .venv/bin/activate
cd preload_go
make fmt_python
```

#### Running the tests

```bash
# run all tests
pytest -v -n auto
# run particular tests matching test_java*
pytest -vv -k test_java
# run particular parameterized test
pytest -vv -k test_injection -k java_default_config-ubuntu
```

## Releasing

[Link to instructions](https://datadoghq.atlassian.net/wiki/spaces/AO/pages/4059923178/Releasing+the+Injector)


## GitLab CI

GitLab CI is responsible for creating packages and launching automated integration tests (system-tests onboarding).
Each commit will generate packages (deb, rpm, oci) and lauch the system-tests/OnBoarding tests.R.

There is a main pipeline (.gitlab-ci.yml) that compute the actions that the CI should do for every event in the repository.
The script ".gitlab/compute_gitlab_build_jobs.sh" will check the source of the event and generate the second pipeline that will be fired.
This script ".gitlab/compute_gitlab_build_jobs.sh" the actions needed for the current event in the gitlab pipeline.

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


## Release notes
This project follows semver. Bug fixes, breaking changes, new features, etc must be accompanied by a release note. To generate a release note:

```
pip install reno
reno new <short-description-of-change>
```

document the changes in the generated file, remove the irrelevant sections and commit the release note with the change.
