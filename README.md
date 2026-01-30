# Auto-injection

This repo is dedicated to inject tracers in new processes runtime on linux hosts, docker containers and kubernetes containers.

## Setup

### Install artifacts

```bash
# setup datadog-installer
DD_NO_AGENT_INSTALL=true DD_INSTALLER=true DD_API_KEY=deadbeef DD_SITE="datadoghq.com"  bash -c "$(curl -L https://install.datadoghq.com/scripts/install_script_agent7.sh)"
# install datadog-agent (required)
sudo datadog-installer install "oci://install.datadoghq.com/agent-package:latest"
# install and injector instruments host and docker by default
sudo datadog-installer install "oci://install.datadoghq.com/apm-inject-package:latest"
# install java tracer
sudo datadog-installer install "oci://install.datadoghq.com/apm-library-java-package:latest"
```

Artifacts are spread accross multiple repositories and can be downloaded with the following syntax

```bash
sudo datadog-installer install "oci://{$REPOSITORY}/{$PACKAGE}:{LABEL}
```

| Variable      | Context      | Values                                                                                   |
| ------------- | ------------ | ---------------------------------------------------------------------------------------- |
| `$PACKAGE`    | prod release | agent-package, apm-inject-package, apm-library-java-package, apm-library-dotnet-package, |
|               |              | apm-library-ruby-package, apm-library-python-package, apm-library-js-package             |
| `$REPOSITORY` | testing      | installtesting.datad0g.com                                                               |
|               | staging      | install.datad0g.com                                                                      |
|               | prod         | install.datadoghq.com, gcr.io/datadoghq, public.ecr.aws/datadog, docker.io/datadog       |

Discover available packages on a repository

```bash
# install crane with `brew install crane`
# crane ls $REPOSITORY:$PACKAGE
crane ls gcr.io/datadoghq/apm-inject-package
```

### Install test artifacts

Install artifacts from any gitlab pipeline for 7 days!

```bash
# target with a commit hash
sudo datadog-installer install "oci://installtesting.datad0g.com/apm-inject-package:{COMMIT_HASH}"
# target with a pipeline id
sudo datadog-installer install "oci://installtesting.datad0g.com/apm-library-java-package:pipeline-{GITLAB_PIPELINE_ID}"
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

### Build container shell

To drop into a shell of the latest container build:

```bash
make shell
```

Once you have a working recipe of what you want to do you can copy it to [Dockerfile](https://github.com/DataDog/auto_inject/blob/c467fa9e7abc2a81e5caaad8169bb82283a23fe5/.gitlab/Dockerfile),
and initiate a container build.

To manually initiate a container build:

```bash
make build-container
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
# Install uv if not already installed
# See https://docs.astral.sh/uv/getting-started/installation/
curl -LsSf https://astral.sh/uv/install.sh | sh

# Install dependencies
uv sync
```

### Formatting the tests

```bash
source .venv/bin/activate
make fmt-python
```

### Running the tests

```bash
# run all tests
make integration_test

# run particular tests matching test_java*
uv run pytest -vv -k test_java
# run particular parameterized test
uv run pytest -vv -k test_injection -k java_default_config-ubuntu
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

### Publish release notes on dd-auto-inject

Once the release is out you can run the script in `releasenotes`:

```sh
./releasenotes/publish_release_notes.sh
```

this will copy (& update if needed) the release notes from the `auto_inject` private repository into the public `dd-apm-inject` repository.
