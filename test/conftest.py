import base64
import hashlib
import shutil
import socket
import subprocess
import uuid

import pytest

from .client import TestAgentClient, TestAgentConnectionError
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
def apm_socket_docker_volume(apm_socket_uds_dir):
    return f"{apm_socket_uds_dir}:/var/run/datadog/"


@pytest.fixture(scope="session")
def _test_agent(docker_network, testagent_port, apm_socket_docker_volume):
    """
    Run a test agent for the duration of the test session.

    The test agent listens on both a TCP port and a UDS socket so both can be tested.

    A client is returned to interact with the test agent.
    """
    docker_args = dict(
        image="ghcr.io/datadog/dd-apm-test-agent/ddapm-test-agent:v1.17.0",
        environment={
            "DD_APM_RECEIVER_SOCKET": "/var/run/datadog/apm.socket",
            "PORT": testagent_port,
        },
        volumes=[apm_socket_docker_volume],
        ports={testagent_port: testagent_port},
        network=docker_network,
    )

    c = docker_run(**docker_args, detach=True)
    try:
        agent = TestAgentClient(
            base_url="", uds_path="", container_id=c.container_id, port=testagent_port
        )
        try:
            # Wait for the agent to start
            agent.wait_to_start(num_tries=10, delay=0.1)
        except TestAgentConnectionError as e:
            # If the container did start but the agent isn't working then get the logs and reraise.
            if c.is_running():
                raise Exception(
                    f"test agent container started but agent not responsive:\n\n{e}"
                ) from None

            # If the container didn't start then likely there was a bad test agent config in which case
            # we can try to run the container synchronously to get the logs.
            stdout, stderr = docker_run(**docker_args, detach=False)
            raise Exception(
                f"test agent container failed to start, container stderr:\n\n{stderr.decode()}"
            ) from None

        yield agent
    finally:
        if c.is_running():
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
RUN go mod download
RUN make install

# Only copy the source code to cache
ADD ./preload_go /src/preload_go
ENV INSTALL_PATH=/opt/datadog/apm
RUN make build
"""
    dockerfile_path = tmp_path_factory.mktemp("data") / "Dockerfile"
    dockerfile_path.write_text(dockerfile)
    return docker_build("ddinjector", dockerfile_path, ".")


@pytest.fixture(scope="session")
def build_inject_c(tmp_path_factory):
    # Old version of Ubuntu used in order not to link against the system's libc
    dockerfile = """
# Use an old version of Ubuntu to avoid libc conflicts
FROM ubuntu:16.04

WORKDIR /src

RUN apt-get update && apt-get install -y gcc build-essential

# Add only required files to improve caching
ADD ./preload_go/Makefile /src/preload_go/
ADD ./src /src/src

WORKDIR /src/src
ENV INSTALL_PATH=/opt/datadog/apm
RUN pwd
RUN make build

RUN cp ./launcher.preload.so /launcher.preload.so
"""
    dockerfile_path = tmp_path_factory.mktemp("data") / "Dockerfile"
    dockerfile_path.write_text(dockerfile)
    return docker_build("ddinjector_c", dockerfile_path, ".")


@pytest.fixture(scope="session")
def build_inject_image(
    build_inject,
    build_inject_c,
    tmp_path_factory,
    docker_network,
    apm_socket_uds_dir,
    build_print_env,
    _test_agent,
):
    def _build_wrapper_inject_image(image, image_contents, log_file_name=None):
        """
        Wraps the given image to install the injector.
        """
        dockerfile = f"""
FROM {build_inject.image} AS base
FROM {build_inject_c.image} AS base-c

{image_contents}

COPY --from=base /src/preload_go/bin/process /opt/datadog/apm/inject/process
COPY --from=base-c /launcher.preload.so /opt/datadog/apm/inject/launcher.preload.so
USER root
RUN echo "/opt/datadog/apm/inject/launcher.preload.so" >> /etc/ld.so.preload
USER 8000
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
                detach = kwargs.get("detach", False)
                if not detach:
                    out, err = self.image.run(*args, **kwargs)
                    if log_file and not kwargs.get("detach"):
                        log_file.write(out)
                    if isinstance(out, bytes):
                        out = out.decode()
                    if isinstance(err, bytes):
                        err = err.decode()
                    return out, err
                return self.image.run(*args, **kwargs)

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
    out, _ = base_inject_image.run(
        [
            "bash",
            "-c",
            "ls /var/run/datadog",
        ],
        detach=False,
    )
    assert "apm.socket\n" in out


@pytest.fixture(scope="function")
def test_agent(_test_agent, test_agent_ensure_uds):
    """
    We run the test agent once for the entirety of the test suite. So in order to not have conflicts between test cases
    the test agent state is cleared between runs.
    """
    _test_agent.clear()
    yield _test_agent
    _test_agent.clear()


@pytest.fixture(scope="function")
def base_image():
    return "ubuntu:22.04"


@pytest.fixture(scope="function")
def base_image_dockerfile():
    return ""


@pytest.fixture(scope="function")
def build_base(build_inject_image, base_image, base_image_dockerfile):
    return build_inject_image(
        f"inject-base-{base_image}",
        f"""
FROM {base_image}
{base_image_dockerfile}
""",
    )


@pytest.fixture(scope="function")
def library_dockerfile():
    return "FROM ubuntu:22.04\n"


@pytest.fixture(scope="function")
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
COPY ./test/fake_injector.c .
RUN gcc -o print_env print_env.c
RUN gcc -static -o fake_injector fake_injector.c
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
    def _find_series_and_event_for_metric(events, metric_name):
        series = []
        event = None
        for e in events:
            for s in e["payload"]["series"]:
                if s["metric"] == metric_name:
                    series.append(s)
                    event = e

        return (series, event)

    # For each expected metric we look through metrics/payloads to find
    # the right series and event that has that series. We might be
    # sending more than one metric series per payload because batching
    # is good.
    def _assert_series_matches_metric(events, m):
        (series_list, event) = _find_series_and_event_for_metric(events, m["name"])
        if m.get("omitted", False):
            assert (
                len(series_list) == 0
            ), f"Expected metric {m['name']} to not be in telemetry, but it was"
            return

        assert (
            len(series_list) > 0
        ), f"Expected metric {m['name']} not found in telemetry, got {events}"

        # Check the service info
        if "application" in m:
            assert event["application"] == m["application"]

        # Check the host info
        if "host" in m:
            assert event["host"] == m["host"]

        series = series_list[m.get("series_at_idx", 0)]

        if "type" in m:
            assert series["type"] == m["type"], f"Epxected metric type {m['type']}"
        else:
            assert series["type"] == "count"

        if "values" in m:
            for idx, value in enumerate(m["values"]):
                assert series["points"][idx][1] == value
        elif series["type"] == "count":
            assert series["points"][0][1] == 1

        tags = {}
        for tag in series["tags"] or []:
            tags[tag] = True

        # Check the tags
        for t in m.get("tags", []):
            if t.startswith("language_name:"):
                assert event["application"]["language_name"] == t.split(":")[1]
                continue

            assert (
                t in tags
            ), f"Expected tag '{t}' not found in telemetry, got tags {tags}"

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
            _assert_series_matches_metric(events, m)

    yield _assert_apm_telemetry
