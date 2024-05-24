import hashlib
import os
import shutil
import socket
import subprocess
import re

import pytest

from ddapm_test_agent.client import TestAgentClient
from .docker import get_platform, docker_build, docker_run


@pytest.fixture(scope="session")
def platform():
    """
    Allow overriding the platform used to build and run the tests.
    """
    return get_platform()


@pytest.fixture
def is_musl():
    return False


@pytest.fixture(scope="session")
def apm_socket_uds_dir(tmp_path_factory):
    sock_dir = tmp_path_factory.mktemp("uds")
    yield str(sock_dir)


@pytest.fixture(scope="session")
def available_port() -> str:
    s = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    s.bind(("", 0))  # Bind to a free port provided by the host.
    port = s.getsockname()[1]  # Get the port number assigned.
    s.close()  # Release the socket.
    return str(port)


@pytest.fixture(scope="session")
def testagent_port(available_port):
    return available_port


@pytest.fixture(scope="session")
def _test_agent(docker_network, testagent_port, apm_socket_uds_dir):
    c = docker_run(
        image="ghcr.io/datadog/dd-apm-test-agent/ddapm-test-agent:v1.17.0",
        environment={
            # Unix socket is the default communication method used when injecting the library.
            "DD_APM_RECEIVER_SOCKET": "/opt/datadog/apm/inject/run/apm.socket",
            # Still use the network port to communicate with the test suite.
            "PORT": testagent_port,
        },
        volumes=[f"{apm_socket_uds_dir}:/opt/datadog/apm/inject/run/"],
        ports={testagent_port: testagent_port},
        network=docker_network,
        detach=True,
    )
    agent = TestAgentClient(base_url=f"http://localhost:{testagent_port}")
    try:
        agent.wait_to_start()
    except:
        raise AssertionError(c.logs(stdout=True, stderr=True).decode())
    yield agent
    c.kill()


@pytest.fixture(scope="session")
def injector_version():
    return os.getenv("INJECTOR_VERSION", "rust")


@pytest.fixture(scope="session")
def build_inject(tmp_path_factory, platform):
    dockerfile = f"""
FROM ubuntu:22.04

RUN apt-get update && apt-get install -y \
    curl \
    build-essential \
    musl-dev \
    musl-tools \
    uuid-dev
RUN curl -L -o go.tgz https://golang.org/dl/go1.21.7.linux-{platform}.tar.gz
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
RUN make build-go
"""
    dockerfile_path = tmp_path_factory.mktemp("data") / "Dockerfile"
    dockerfile_path.write_text(dockerfile)
    return docker_build("ddinjector", dockerfile_path, ".")


@pytest.fixture(scope="session")
def build_inject_rust(tmp_path_factory, injector_version):
    # Old version of Ubuntu used since Rust links against the system's libc
    dockerfile = f"""
# Use an old version of Ubuntu to avoid libc conflicts
FROM ubuntu:16.04

WORKDIR /src
ENV INSTALL_PATH=/opt/datadog/apm

# Install Rust
RUN apt-get update && apt-get install -y curl gcc
RUN curl --proto '=https' --tlsv1.2 -sSf https://sh.rustup.rs | bash -s -- -y
ENV PATH="/root/.cargo/bin:$PATH"

# Cache dependencies to speed up builds
ADD ./Cargo.toml ./Cargo.lock /src/

# Create dummy file to prebuild the dependencies
RUN touch dd_hook.rs
RUN cargo fetch
RUN cargo build

# Add only rust files to improve caching
ADD *.rs /src

# TODO: move to the makefile build
RUN cargo build --release
RUN cp /src/target/release/libdd_hook.so /libdd_hook.so
"""
    dockerfile_path = tmp_path_factory.mktemp("data") / "Dockerfile"
    dockerfile_path.write_text(dockerfile)
    return docker_build("ddinjector_rust", dockerfile_path, ".")


@pytest.fixture(scope="session")
def build_inject_rust_musl(tmp_path_factory, injector_version):
    # Old version of Ubuntu used since Rust links against the system's libc
    dockerfile = f"""
# Use an old version of Ubuntu to avoid libc conflicts
FROM rust:alpine

RUN apk add --no-cache musl-dev
# RUN curl --proto '=https' --tlsv1.2 -sSf https://sh.rustup.rs | bash -s -- -y
# ENV PATH="/root/.cargo/bin:$PATH"
WORKDIR /src
# Cache dependencies to speed up builds
ADD ./Cargo.toml ./Cargo.lock /src/
# Create dummy file to prebuild the dependencies
RUN touch dd_hook.rs
RUN cargo fetch
ENV INSTALL_PATH=/opt/datadog/apm
ENV RUSTFLAGS="-C target-feature=-crt-static"
RUN cargo build
# Add only rust files to improve caching
ADD *.rs /src
RUN cargo build --release
RUN cp /src/target/release/libdd_hook.so /libdd_hook.so
"""
    dockerfile_path = tmp_path_factory.mktemp("data") / "Dockerfile"
    dockerfile_path.write_text(dockerfile)
    return docker_build("ddinjector_rust_musl", dockerfile_path, ".")


@pytest.fixture(scope="session")
def build_inject_image(
    build_inject,
    build_inject_rust,
    build_inject_rust_musl,
    injector_version,
    tmp_path_factory,
    docker_network,
    apm_socket_uds_dir,
    _test_agent,
):

    def _build_inject_image(image, image_contents, is_musl):
        musl_postfix = "_musl" if is_musl else ""
        dockerfile = f"""
FROM {build_inject.image} AS base
FROM {build_inject_rust.image} AS base-rust
FROM {build_inject_rust_musl.image} AS base-rust-musl

{image_contents}

COPY --from=base /src/preload_go/process /opt/datadog/apm/inject/process
COPY --from=base-rust /libdd_hook.so /opt/datadog/apm/inject/libdd_hook_rust.so
COPY --from=base-rust-musl /libdd_hook.so /opt/datadog/apm/inject/libdd_hook_rust_musl.so
RUN echo "/opt/datadog/apm/inject/libdd_hook_{injector_version}{musl_postfix}.so" >> /etc/ld.so.preload
"""
        dockerfile_path = tmp_path_factory.mktemp("data") / "Dockerfile"
        dockerfile_path.write_text(dockerfile)
        return docker_build(
            image,
            dockerfile_path,
            ".",
            default_volumes=[f"{apm_socket_uds_dir}:/opt/datadog/apm/inject/run/"],
            default_network=docker_network,
            default_detach=False,
        )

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
def base_inject_image(build_inject_image):
    return build_inject_image(
        "inject-ubuntu24.04",
        "FROM ubuntu:24.04\n",
        is_musl=False,
    )


@pytest.fixture(scope="session")
def test_agent_ensure_uds(_test_agent, base_inject_image):
    logs = base_inject_image.run(
        [
            "bash",
            "-c",
            "ls /opt/datadog/apm/inject/run",
        ],
        detach=False,
    )
    assert logs == b"apm.socket\n"


@pytest.fixture(scope="function")
def test_agent(_test_agent, test_agent_ensure_uds):
    """
    We run the test agent once for the entirety of the test suite. So in order to not have conflicts between test cases
    the test agent state is cleared between runs.
    """
    yield _test_agent
    _test_agent.clear()


@pytest.fixture
def base_image():
    return "ubuntu:22.04"


@pytest.fixture
def base_image_dockerfile():
    return ""

@pytest.fixture
def image_prefix():
    return ""

@pytest.fixture
def build_base(build_inject_image, base_image, base_image_dockerfile, image_prefix, is_musl):
    image_name = f"inject-base-{base_image}"
    if image_prefix != "":
        image_name += f"-{image_prefix}"

    return build_inject_image(
        image_name,
        f"""
FROM {base_image}
{base_image_dockerfile}
""",
        is_musl,
    )


@pytest.fixture
def library_dockerfile():
    return "FROM ubuntu:22.04\n"


@pytest.fixture
def build_library_image(build_inject_image, library_dockerfile, is_musl):
    dockerfile_hash = hashlib.md5(library_dockerfile.encode()).hexdigest()[0:8]
    image_name = f"inject-base-library-{dockerfile_hash}"
    yield build_inject_image(
        image_name,
        library_dockerfile,
        is_musl,
    )
    print(f"To debug this test case run:\n docker run -it {image_name}")

def scrub_logs(s: str) -> str:
    s = re.sub('"ts":[0-9]+.[0-9]+', '"ts": TIMESTAMP', s)
    s = re.sub(r"([a-z]+)\.go:[0-9]+", r"\1.go:NNN", s)
    return s

def filter_origin_process(s: str):
    return "\n".join((l for l in s.splitlines() if '"command":"telemetry"' not in l))