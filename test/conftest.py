import base64
import hashlib
import shutil
import socket
import subprocess
import uuid

import pytest

from ddapm_test_agent.client import TestAgentClient
from .docker import get_platform, docker_build, docker_run


@pytest.fixture(scope="session")
def log_dir(tmp_path_factory):
    return tmp_path_factory.mktemp("logs")


@pytest.fixture(scope="session")
def platform():
    """
    Allow overriding the platform used to build and run the tests.
    """
    return get_platform()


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
    """
    Run a test agent for the duration of the test session.
    """
    c = docker_run(
        image="ghcr.io/datadog/dd-apm-test-agent/ddapm-test-agent:v1.17.0",
        environment={
            "DD_APM_RECEIVER_SOCKET": "/var/run/datadog/apm.socket",
            # Still use the network port to communicate with the test suite.
            "PORT": testagent_port,
        },
        volumes=[f"{apm_socket_uds_dir}:/var/run/datadog/"],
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
ADD ./preload_go/make.sh /src/preload_go/
RUN go mod download
RUN make install

# Only copy the source code to cache
ADD ./preload_go /src/preload_go
ENV INJECT_VERSION=0.12.0
RUN make build-go
"""
    dockerfile_path = tmp_path_factory.mktemp("data") / "Dockerfile"
    dockerfile_path.write_text(dockerfile)
    return docker_build("ddinjector", dockerfile_path, ".")


@pytest.fixture(scope="session")
def build_inject_rust(tmp_path_factory):
    # Old version of Ubuntu used since Rust links against the system's libc
    dockerfile = f"""
# Use an old version of Ubuntu to avoid libc conflicts
FROM ubuntu:16.04

WORKDIR /src

# Install Rust
RUN apt-get update && apt-get install -y curl gcc build-essential
RUN curl --proto '=https' --tlsv1.2 -sSf https://sh.rustup.rs | bash -s -- -y
ENV PATH="/root/.cargo/bin:$PATH"

# Cache dependencies to speed up builds
ADD ./Cargo.toml ./Cargo.lock /src/

# Create dummy file to prebuild the dependencies
RUN touch dd_hook.rs
RUN cargo fetch
RUN cargo build

# Add only required files to improve caching
ADD ./preload_go/Makefile /src/preload_go/
ADD ./preload_go/make.sh /src/preload_go/
ADD *.rs /src
ADD *.c /src

WORKDIR /src/preload_go
ENV INJECT_VERSION=0.12.0
RUN make build-rust
RUN make build-c

RUN cp ./launcher.preload.so /launcher.preload.so
RUN cp ./glibc-launcher.preload.so /glibc-launcher.preload.so
"""
    dockerfile_path = tmp_path_factory.mktemp("data") / "Dockerfile"
    dockerfile_path.write_text(dockerfile)
    return docker_build("ddinjector_rust", dockerfile_path, ".")


@pytest.fixture(scope="session")
def build_inject_rust_musl(tmp_path_factory):
    # Old version of Ubuntu used since Rust links against the system's libc
    dockerfile = f"""
# Use an old version of Ubuntu to avoid libc conflicts
FROM rust:alpine

RUN apk add --no-cache musl-dev make

WORKDIR /src

# Cache dependencies to speed up builds
ADD ./Cargo.toml ./Cargo.lock /src/

# Create dummy file to prebuild the dependencies
RUN touch dd_hook.rs
ENV RUSTFLAGS="-C target-feature=-crt-static"
RUN cargo fetch
RUN cargo build

# Add only required files to improve caching
ADD ./preload_go/Makefile /src/preload_go/
ADD ./preload_go/make.sh /src/preload_go/
ADD *.rs /src
ADD *.c /src


WORKDIR /src/preload_go
ENV INJECT_VERSION=0.12.0
RUN make build-rust-musl

RUN cp /src/target/release/libdd_hook.so /libdd_hook_rust_musl.so
"""
    dockerfile_path = tmp_path_factory.mktemp("data") / "Dockerfile"
    dockerfile_path.write_text(dockerfile)
    return docker_build("ddinjector_rust_musl", dockerfile_path, ".")


@pytest.fixture(scope="session")
def build_inject_image(
    build_inject,
    build_inject_rust,
    build_inject_rust_musl,
    tmp_path_factory,
    docker_network,
    apm_socket_uds_dir,
    _test_agent,
):

    def _build_wrapper_inject_image(image, image_contents, log_file_name=None):
        """
        Wraps the given image to install the injector.
        """
        dockerfile = f"""
FROM {build_inject.image} AS base
FROM {build_inject_rust.image} AS base-rust
FROM {build_inject_rust_musl.image} AS base-rust-musl

{image_contents}

COPY --from=base /src/preload_go/process /opt/datadog-packages/datadog-apm-inject/0.12.0/inject/process
COPY --from=base-rust /glibc-launcher.preload.so /opt/datadog-packages/datadog-apm-inject/0.12.0/inject/glibc-launcher.preload.so
COPY --from=base-rust /launcher.preload.so /opt/datadog-packages/datadog-apm-inject/0.12.0/inject/launcher.preload.so
COPY --from=base-rust-musl /libdd_hook_rust_musl.so /opt/datadog-packages/datadog-apm-inject/0.12.0/inject/libdd_hook_rust_musl.so

# Override the stable symlink to point to the current version
RUN ln -s /opt/datadog-packages/datadog-apm-inject/0.12.0 /opt/datadog-packages/datadog-apm-inject/stable
RUN echo "/opt/datadog-packages/datadog-apm-inject/0.12.0/inject/launcher.preload.so" > /etc/ld.so.preload
"""
        dockerfile_path = tmp_path_factory.mktemp("data") / "Dockerfile"
        dockerfile_path.write_text(dockerfile)
        log_file = None
        if log_file_name:
            log_file = open(log_file_name, "wb")

        class _DockerImage:
            def __init__(self, i):
                self.image = i

            def run(self, *args, **kwargs):
                out = self.image.run(*args, **kwargs)
                if log_file:
                    log_file.write(out)
                return out

        return _DockerImage(
            docker_build(
                image,
                dockerfile_path,
                ".",
                default_volumes=[f"{apm_socket_uds_dir}:/var/run/datadog/"],
                default_network=docker_network,
                default_detach=False,
            )
        )

    yield _build_wrapper_inject_image


@pytest.fixture(scope="session")
def docker_network_name():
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
    )


@pytest.fixture(scope="session")
def test_agent_ensure_uds(_test_agent, base_inject_image):
    logs = base_inject_image.run(
        [
            "bash",
            "-c",
            "ls /var/run/datadog",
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
def build_base(build_inject_image, base_image, base_image_dockerfile):
    return build_inject_image(
        f"inject-base-{base_image}",
        f"""
FROM {base_image}
{base_image_dockerfile}
""",
    )


@pytest.fixture
def library_dockerfile():
    return "FROM ubuntu:22.04\n"


@pytest.fixture
def build_library_image(request, build_inject_image, library_dockerfile, log_dir):
    dockerfile_hash = hashlib.md5(library_dockerfile.encode()).hexdigest()[0:8]
    image_name = f"inject-base-library-{dockerfile_hash}"
    test_name = base64.urlsafe_b64encode(request.node.name.encode()).decode()
    log_file_name = log_dir / f"{test_name}.log"
    yield build_inject_image(
        image_name,
        library_dockerfile,
        log_file_name,
    )
    print(f"To debug this test case check the logs in: {log_file_name}")
    print(
        f"To debug inspect test case run:\n docker run -it -e DD_APM_INSTRUMENTATION_DEBUG=true {image_name}"
    )


@pytest.fixture(scope="session")
def build_print_env(tmp_path_factory):
    dockerfile = """
FROM ubuntu:22.04
RUN apt-get update && apt-get install -y build-essential
WORKDIR /src
COPY ./test/print_env.c .
RUN gcc -o print_env print_env.c
"""
    dockerfile_path = tmp_path_factory.mktemp("data") / "Dockerfile"
    dockerfile_path.write_text(dockerfile)

    return docker_build(
        "dd-inject-print-env",
        dockerfile_path,
        ".",
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
    )


@pytest.fixture(scope="function")
def assert_apm_telemetry(test_agent):
    def _assert_apm_telemetry(expected_apm_metrics):
        try:
            test_agent.wait_for_telemetry_event("generate-metrics")
        except AssertionError:
            if len(expected_apm_metrics) == 0:
                # If no metrics are expected, we should not have received any telemetry
                return
            raise
        events = [
            e for e in test_agent.telemetry() if e["request_type"] == "generate-metrics"
        ]
        for m in expected_apm_metrics:
            e = next(
                (e for e in events if e["payload"]["series"][0]["metric"] == m["name"]),
                None,
            )
            assert (
                e is not None
            ), f"Expected metric {m['name']} not found in telemetry, got {events}"

            # Check the service info
            if "application" in m:
                assert e["application"] == m["application"]

            # Check the host info
            if "host" in m:
                assert e["host"] == m["host"]

            # Assert that metric is a count of 1
            assert len(e["payload"]["series"]) == 1
            assert e["payload"]["series"][0]["points"][0][1] == 1
            assert e["payload"]["series"][0]["type"] == "count"

            # Check the tags
            for t in m["tags"]:
                if t.startswith("language_name:"):
                    assert e["application"]["language_name"] == t.split(":")[1]
                    continue

                assert any(
                    t == s for s in e["payload"]["series"][0]["tags"]
                ), f"Expected tag '{t}' not found in telemetry, got tags {e['payload']['series'][0]['tags']}"

    yield _assert_apm_telemetry
