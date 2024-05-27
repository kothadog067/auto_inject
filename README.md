# Auto-injection experiments

This repo is dedicated to inject tracers in new processes runtime on linux hosts.


## Setup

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

### With datadog-installer

```bash
# setup datadog-installer
DD_NO_AGENT_INSTALL=true DD_INSTALLER=true DD_API_KEY=deadbeef DD_SITE="datadoghq.com"  bash -c "$(curl -L https://s3.amazonaws.com/dd-agent/scripts/install_script_agent7.sh)" 
# install datadog-agent (required)
sudo datadog-installer install "oci://gcr.io/datadoghq/agent-package:latest"
# install and injector instruments execve and docker
sudo datadog-installer install "oci://gcr.io/datadoghq/apm-inject-package:latest"
# install java tracer
sudo datadog-installer install "oci://gcr.io/datadoghq/apm-library-java-package:latest"
# install dotnet tracer
sudo datadog-installer install "oci://gcr.io/datadoghq/apm-library-dotnet-package:latest"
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
```


### Running the tests

```bash
# run all tests
pytest -v -n auto
# run particular tests matching test_java*
pytest -vv -k test_java
```

## GitLab CI

GitLab CI is responsible for creating packages and launching automated integration tests (system-tests onboarding).
Each commit will generate packages (deb, rpm, oci) and lauch the system-tests/OnBoarding tests.R.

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
