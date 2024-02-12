import pytest
import shutil
import subprocess
from .docker import arch, docker_build, docker_run


@pytest.fixture(scope="session")
def build_inject_go(tmp_path_factory):
    dockerfile = f"""
FROM ubuntu:24.04

RUN apt-get update && apt-get install -y curl
RUN curl -L -o go.tgz https://golang.org/dl/go1.21.6.linux-{arch()}.tar.gz
RUN tar -C /usr/local -xzf go.tgz
ENV PATH="/usr/local/go/bin:$PATH"

# Cache dependencies to speed up builds
RUN mkdir -p /src/preload_go
ADD ./preload_go/go.mod ./preload_go/go.sum /src/preload_go/
RUN cd /src/preload_go && go mod download

ADD ./preload_go /src
WORKDIR /src
RUN go build -o /process ./cmd/process
"""
    dockerfile_path = tmp_path_factory.mktemp("data") / "Dockerfile"
    dockerfile_path.write_text(dockerfile)
    return docker_build("ddinject-go", dockerfile_path, ".")


@pytest.fixture(scope="session")
def build_inject_c(tmp_path_factory):
    dockerfile = f"""
FROM ubuntu:24.04

RUN apt-get update && apt-get install -y \
    curl \
    gcc \
    uuid-dev

ADD . /src
RUN gcc -std=c99 -o /libdd_hook.so -shared /src/preload_go_c/preload.c -Wall -Wfatal-errors -fPIC -g -ldl -luuid
"""
    dockerfile_path = tmp_path_factory.mktemp("data") / "Dockerfile"
    dockerfile_path.write_text(dockerfile)
    return docker_build("ddinject-c", dockerfile_path, ".")


@pytest.fixture(scope="session")
def build_inject_image(build_inject_go, build_inject_c, tmp_path_factory, docker_network):

    def _build_inject_image(image, image_contents):
        dockerfile = f"""
FROM {build_inject_go.image} AS base-go
FROM {build_inject_c.image} AS base-c

{image_contents}

# Install the injector
COPY --from=base-go /process /opt/datadog/apm/inject/process
COPY --from=base-c /libdd_hook.so /opt/datadog/apm/inject/libdd_hook.so
RUN echo "/opt/datadog/apm/inject/libdd_hook.so" >> /etc/ld.so.preload
"""
        dockerfile_path = tmp_path_factory.mktemp("data") / "Dockerfile"
        dockerfile_path.write_text(dockerfile)
        return docker_build(image, dockerfile_path, ".", default_network=docker_network)

    yield _build_inject_image


@pytest.fixture(scope="session")
def docker_network_name():
    import uuid
    return f"ddinject-{str(uuid.uuid4())[0:8]}"


@pytest.fixture(scope="session")
def docker_network(docker_network_name):
    docker = shutil.which("docker")
    subprocess.run([docker, "network", "create", docker_network_name], check=True)
    yield docker_network_name
    subprocess.run([docker, "network", "rm", docker_network_name], check=True)


@pytest.fixture(scope="session")
def test_agent(docker_network):
    return docker_run(
        "ghcr.io/datadog/dd-apm-test-agent/ddapm-test-agent:1.16.0",
        "test-agent",
        [],
        {},
        [],
        [],
        network=docker_network,
    )
