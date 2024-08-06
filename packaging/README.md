# Packaging

Packaging and publishing of `datadog-apm-inject`, `datadog-apm-library-all`, and all of the language specific packages (`datadog-apm-library-*`) is accomplished by the scripts in this folder, the files in `/gitlab`, and `.gitlab-ci.yml`

At a high level, each package release consists of the following steps:
1. Triggering a new release
2. Building and packaging the release
3. Publishing the release

To make things consistent and easy, all of these steps are defined in `.gitlab/template/packaging.xml` as a gitlab template.

## Creating a new package pipeline
### 1. Make a builder script
The builder script runs in a docker container defined by `Dockerfile.gitlab`. It includes the packaging scripts from this repo

```bash
#!/bin/bash

if [ -n "$CI_COMMIT_TAG" ] && [ -z "$PACKAGE_VERSION" ]; then
  PACKAGE_VERSION=${CI_COMMIT_TAG##v}
fi

# version file is used by both gitlab and should be in the final package
echo -n $PACKAGE_VERSION > auto_inject-someproduct.version 

source common_build_functions.sh #import build functions

# build the package with FPM. This is specific to the exact package being built. see dd-trace-java, dd-trace-js, dd-trace-py for examples
fpm_wrapper ...

```
### 2. Include the packaging template
In `.gitlab-ci.yml`
```yaml
include:
  - remote: https://gitlab-templates.ddbuild.io/apm/packaging.yml
```

### 3. Define the package job
In `.gitlab-ci.yml`
```yaml
package:
  extends: .package
  rules:
    - if: $PACKAGE_VERSION # Trigger if this variable is defined
      when: on_success
    - if: '$CI_COMMIT_TAG =~ /^v.*/' # Trigger if this tag exists
      when: on_success
  script:
    - ../.gitlab/build_deb_rpm.sh # builder script, see below 
```

### 4. Set the product name for the release step
In `.gitlab-ci.yml`
```yaml
.release-package:
  stage: deploy
  variables:
    PRODUCT_NAME: auto_inject-someproduct # this must be the name known to Agent Platform
```

### Testing the new pipeline
After completing the steps above, triggering and building the package should be completely testable. Start a new gitlab pipeline and set the `PACKAGE_VERSION` variable that triggers the package step.

## Releasing a package
Please read [Package Release Guidelines](https://datadoghq.atlassian.net/wiki/spaces/APL/pages/2995520054/Package+Release+Guidelines) before attempting to release a new package. Also, coordinate with the Agent Platform team.

For the first release of a new package, the product name needs to be added into the `agent-release-management` pipeline. The package will be manually released by an Agent Platform team member.

### Determine the correct repo to release
The gitlab template creates three gitlab jobs:
* `release-staging-repo-package`: The staging repo is for internal testing of packages
* `release-prod-beta-repo-package`: The beta repo is for external testing of packages (ie with customers)
* `release-prod-repo-package`: The prod repo

### Run the release publishing job
Click the play button on the appropriate job in the gitlab UI. This will trigger the creation of an `agent-release-management` pipeline. This step is manual to abide by the Package Release Guidelines.

## Updating the build process
**It is not enough to merge changes to the packaging scripts.** Packaging pipelines use the latest *promoted* version of the `Dockerfile.gitlab` container to run scripts. A new docker container needs to be "promoted" for new versions of the scripts to apply to new pipelines. This ensures that work-in-process changes do not affect production releases of other packages.

### Updating the docker container
Whenever any of the docker files are changed, a `build_image [xxx]` job is run in gitlab for that pipeline. If only scripts are changed, the `build_image` job needs to be manually run. After the job successfully completes, and you have verified the changes, you can "promote" the image by clicking the `Promote [xxx]` job in the gitlab ui.

> **WARNING**
> Promoting an image makes it live for ALL packaging pipelines. Please ensure that there is no breakage. Updated packaging scripts should already be merged to the `main` branch

### Updating the Gitlab template
The gitlab templates used by other repos (eg `packaging.yml` and `onboarding_tests.yml`) are automatically published when the `main` branch is built. You can also publish WIP templates using the `publish-WIP-ci-template` job. WIP templates have a different path to not conflict with released templates.

## Quirks of datadog-apm-inject and datadog-apm-library-all
The packages created by this repo have special behavior that is different from others

### Package scripts
`datadog-apm-inject` and `datadog-apm-library-all` use the package scripts of the current branch rather than the package scripts in the promoted gitlab job

Similarly, they use `packaging.yml` of the current branch rather than the published template

### Releasing
#### datadog-apm-inject
There are 2 options to trigger a release build:

* A. Push a git tag of the form `inject-XXX` (where `XXX` is the version to be released)
* B. Run the auto_inject pipeline in Gitlab and set `INJECT_VERSION` as a pipeline variable

#### datadog-apm-inject
* A. Push a git tag of the form `all-XXX` (where `XXX` is the version to be released)
* B. Run the auto_inject pipeline in Gitlab and set `ALL_PACKAGE_VERSION` as a pipeline variable
