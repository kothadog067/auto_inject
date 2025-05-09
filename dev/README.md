# Kubernetes Development
Beyond building the auto injection library itself, our team typically needs to build and deploy several other Datadog components, especially when working in a Kubernetes environment.

## Installation
Below is the additional installation instructions assuming you've already completed the [Laptop Setup](https://datadoghq.atlassian.net/wiki/spaces/EE1/pages/3334047646/Setting+up+your+Datadog+Laptop).

### Install Dependencies
```sh
brew install colima
brew install minikube
```

### Clone Repos
In order to make all of this work, these repos need to be cloned into the same directory. That directory should be set
in `INJECTOR_DEV_ROOT`. For example, the agent should be in `${INJECTOR_DEV_ROOT}/datadog-agent`.
```sh
git clone git@github.com:DataDog/helm-charts.git
git clone git@github.com:DataDog/datadog-agent.git
git clone git@github.com:DataDog/datadog-operator.git
git clone git@github.com:DataDog/k8s-ssi-v2-testing.git
```

### Setup Shell
Add the following to the end of your bash/zsh RC file:
```sh
export PATH=$PATH:$INJECTOR_DEV_ROOT/auto_inject/dev
```

Additionally, add your Datadog API key to your environment:
```sh
export DATADOG_API_KEY=<your-api-key>
```

## Usage

### Cluster Agent
```sh
# Start the development environment
injector-dev start

# Init the Kubernetes cluster with Helm
injector-dev init-k8s-helm

# Setup the dev build container
injector-dev dev-setup

# Apply a custom cluster agent
injector-dev custom-cluster-agent
```

### Datadog Operator
```sh
# Start the development environment
injector-dev start

# Init the Kubernetes cluster with Helm
injector-dev init-k8s-operator

# Apply a custom cluster agent
injector-dev custom-datadog-operator
```

### Reset
This command will delete your Kubernetes cluster and stop everything for a clean slate:
```sh
injector-dev stop
```