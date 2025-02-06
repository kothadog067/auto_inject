# Kubernetes Development
Beyond building the auto injection library itself, our team typically needs to build and deploy several other Datadog components, especially when working in a Kubernetes environment.

## Installation
Below is the additional installation instructions assuming you've already completed the [Laptop Setup](https://datadoghq.atlassian.net/wiki/spaces/EE1/pages/3334047646/Setting+up+your+Datadog+Laptop).

### Install Dependencies
```sh
brew install colima
brew install minikube
brew install devcontainer
```

### Clone Repos
In order to make all of this work, these repos need to be cloned into your `GOPATH`:
```sh
git clone git@github.com:DataDog/helm-charts.git
git clone git@github.com:DataDog/datadog-agent.git
git clone git@github.com:DataDog/datadog-operator.git
git clone git@github.com:DataDog/k8s-ssi-v2-testing.git
```

### Setup Agent Development
In the `datadog-agent` repository, run the following command:
```sh
python -m venv venv
source venv/bin/activate
pip install -r requirements.txt
invoke  devcontainer.setup --image "registry.ddbuild.io/ci/datadog-agent-devenv:1-amd64"
```

Once complete, turn on the devcontainer. Note, this will take some time on the first run:
```sh
devcontainer up --workspace-folder .
```

### Setup Shell
Add the following to the end of your bash/zsh RC file:
```sh
export PATH=$PATH:$GOPATH/src/github.com/DataDog/auto_inject/dev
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