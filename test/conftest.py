import pytest
import shutil
import subprocess
from .docker import arch, docker_build, docker_run


@pytest.fixture(scope="session")
def build_inject(tmp_path_factory):
    dockerfile = f"""
FROM ubuntu:24.04

RUN apt-get update && apt-get install -y \
    curl \
    build-essential \
    gcc \
    musl-dev \
    musl-tools \
    uuid-dev
RUN curl -L -o go.tgz https://golang.org/dl/go1.21.6.linux-{arch()}.tar.gz
RUN tar -C /usr/local -xzf go.tgz
ENV PATH="/usr/local/go/bin:/root/go/bin/:$PATH"

# Cache dependencies to speed up builds
WORKDIR /src/preload_go
ADD ./preload_go/go.mod ./preload_go/go.sum /src/preload_go/
ADD ./preload_go/Makefile /src/preload_go/
RUN go mod download
RUN make install

# Only copy the source code to cache
ADD ./preload_go /src/preload_go
ADD ./preload_go_c /src/preload_go_c
RUN make build
"""
    dockerfile_path = tmp_path_factory.mktemp("data") / "Dockerfile"
    dockerfile_path.write_text(dockerfile)
    return docker_build("ddinjector", dockerfile_path, ".")


@pytest.fixture(scope="session")
def build_inject_image(build_inject, tmp_path_factory, docker_network):

    def _build_inject_image(image, image_contents):
        dockerfile = f"""
FROM {build_inject.image} AS base

{image_contents}

# Install the injector
COPY --from=base /src/preload_go/process /opt/datadog/apm/inject/process
COPY --from=base /src/preload_go/launcher.preload.so /opt/datadog/apm/inject/libdd_hook.so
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
