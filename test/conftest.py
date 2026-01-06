import base64
import hashlib
import subprocess
import sys

import pytest

from .fake_agent import TestAgentClient, TestAgentConnectionError
from .docker import get_platform, docker_build, docker_run
from .conftest_common import (  # noqa: F401
    available_port,
    testagent_port,
    test_agent,
    assert_apm_telemetry,
    assert_apm_no_telemetry,
)


def pytest_runtest_setup(item):
    if "skip_on_arm64" in item.keywords:
        if get_platform() in ("aarch64", "arm64"):
            pytest.skip("Test skipped on arm64 architecture")


def pytest_ignore_collect(collection_path, config):
    """Ignore Windows tests on non-Windows platforms."""
    if sys.platform != "win32" and "test/windows/" in str(collection_path):
        return True
    return False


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
def apm_socket_docker_volume(apm_socket_uds_dir):
    return f"{apm_socket_uds_dir}:/var/run/datadog/"


@pytest.fixture(scope="session")
def _test_agent(testagent_port, apm_socket_docker_volume):  # noqa: F811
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
        network="bridge",
    )

    c = docker_run(**docker_args, detach=True)
    try:
        agent = TestAgentClient(
            base_url="",
            uds_path="",
            container_id=c.container_id,
            port=testagent_port,
            ip=c.ip(),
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
    base = open(".gitlab/Dockerfile", "r").read()
    dockerfile = f"""
# Cache dependencies to speed up builds
{base}
COPY ./tools /auto_inject/tools
COPY ./src /auto_inject/src
COPY ./preload_go /auto_inject/preload_go
COPY ./Makefile* /auto_inject/
WORKDIR /auto_inject
ENV INSTALL_PATH=/opt/datadog/apm
RUN pwd
RUN make
"""
    print("dockerfile: ", dockerfile)
    dockerfile_path = tmp_path_factory.mktemp("data") / "Dockerfile"
    dockerfile_path.write_text(dockerfile)
    return docker_build("ddinjector", dockerfile_path, ".")


@pytest.fixture(scope="session")
def build_inject_image(
    build_inject,
    tmp_path_factory,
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

{image_contents}



COPY  --from=base /auto_inject/preload_go/bin/process /opt/datadog/apm/inject/process
COPY  --from=base /auto_inject/preload_go/bin/telemetry_forwarder /opt/datadog/apm/inject/telemetry_forwarder
COPY  --from=base /auto_inject/src/launcher.preload.so /opt/datadog/apm/inject/launcher.preload.so
RUN echo "/opt/datadog/apm/inject/launcher.preload.so" >> /etc/ld.so.preload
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
                default_network="bridge",
                default_detach=False,
            )
        )

    yield _build_wrapper_inject_image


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
    # Attach metadata to the node so we can surface it reliably in reports
    setattr(request.node, "_lib_image_log_path", str(log_file_name))
    setattr(request.node, "_lib_image_name", image_name)
    yield build_inject_image(
        image_name,
        library_dockerfile,
        log_file_name,
    )


# Ensure debug hints always appear in the test report (esp. with xdist)
@pytest.hookimpl(hookwrapper=True)
def pytest_runtest_makereport(item, call):
    outcome = yield
    rep = outcome.get_result()
    if rep.when != "call":
        return
    # Attach our section once per phase; show most importantly on failures
    log_path = getattr(item, "_lib_image_log_path", None)
    img = getattr(item, "_lib_image_name", None)
    if not log_path:
        return
    hints = [
        f"Logging container output to: {log_path}",
        "To debug inspect run:",
        f"  docker run -it -e DD_APM_INSTRUMENTATION_DEBUG=true {img}",
    ]
    rep.sections.append(("build_library_image", "\n".join(hints)))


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


def assert_injection(stderr, new_injection_mode):
    if new_injection_mode:
        assert "setting envs using new injection mode" in stderr
    else:
        assert "injection configs match!" in stderr


def assert_no_injection(stderr, new_injection_mode):
    if new_injection_mode:
        assert "setting envs using new injection mode" not in stderr
    else:
        assert "injection configs match!" not in stderr
