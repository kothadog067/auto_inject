import re
import pytest

from .common import DATADOG_INSTALLER_UBUNTU, parse_docker_base_image
from .common import DEBIAN_ADD_DATADOG_REPOSITORY


def python_library_version():
    return "2.8.3"


def ubuntu_python_image(ubuntu_version):
    return f"""
FROM ubuntu:{ubuntu_version}
RUN apt-get update && apt-get install -y curl python3
RUN {DEBIAN_ADD_DATADOG_REPOSITORY}
RUN apt-get install -y datadog-apm-library-python={python_library_version()}-1
"""


def injector_oci_python_migration(ubuntu_version):
    return f"""
FROM ubuntu:{ubuntu_version}
RUN apt-get update && apt-get install -y python3
{DATADOG_INSTALLER_UBUNTU}
RUN apt-get install -y datadog-apm-library-python={python_library_version()}-1
"""


@pytest.mark.parametrize(
    "library_dockerfile", [ubuntu_python_image("22.04")], ids=parse_docker_base_image
)
def test_library_injected(build_library_image, library_dockerfile):
    logs = build_library_image.run(
        [
            "bash",
            "-c",
            "python3 -c 'import ddtrace'",
        ],
    )
    assert logs == b""


@pytest.mark.parametrize(
    "library_dockerfile",
    [
        ubuntu_python_image("20.04"),
        ubuntu_python_image("22.04"),
        injector_oci_python_migration("22.04"),
    ],
    ids=parse_docker_base_image,
)
def test_library_traces(build_library_image, library_dockerfile, test_agent):
    logs = build_library_image.run(
        [
            "bash",
            "-c",
            "python3 -c 'import ddtrace; ddtrace.tracer.trace(\"test\").finish()'",
        ],
    )
    assert logs == b""
    span = test_agent.wait_for_num_traces(1)[0][0]
    assert span["name"] == "test"

    telemetry_reqs = test_agent.telemetry()
    assert len(telemetry_reqs) > 0
    assert (
        telemetry_reqs[0]["application"]["tracer_version"] == python_library_version()
    )


def ubuntu_multi_exec_image():
    return f"""
FROM ubuntu:22.04
RUN apt-get update && apt-get install -y python3
{DATADOG_INSTALLER_UBUNTU}
RUN apt-get install -y datadog-apm-library-python={python_library_version()}-1
RUN ln -s /usr/bin/python3 /usr/bin/python
"""


@pytest.mark.parametrize(
    "library_dockerfile", [ubuntu_multi_exec_image()], ids=parse_docker_base_image
)
@pytest.mark.parametrize(
    "exec", ["python", "python3", "python", "python3.10", "/usr/bin/python3"]
)
def test_diff_execs(build_library_image, library_dockerfile, exec, test_agent):
    logs = build_library_image.run(
        ["bash", "-c", f"{exec} -c 'import ddtrace; print(ddtrace)'"],
        env={"DD_APM_RECEIVER_SOCKET": "/var/run/datadog/apm.socket"},
    )
    telemetry_req = test_agent.wait_for_telemetry_event("generate-metrics")
    assert b"<module 'ddtrace'" in logs
    assert telemetry_req["application"]["tracer_version"] == python_library_version()


@pytest.mark.parametrize(
    "library_dockerfile", [ubuntu_multi_exec_image()], ids=parse_docker_base_image
)
def test_injection_with_timeout(build_library_image, library_dockerfile):
    logs = build_library_image.run(
        [
            "/bin/bash",
            "-c",
            """
            cp /opt/datadog-packages/datadog-apm-inject/stable/inject/process /tmp/inject_process
            echo '#!/bin/bash
            /tmp/inject_process "$@"
            sleep 5
            ' > /opt/datadog-packages/datadog-apm-inject/stable/inject/process

            python3 -c 'import ddtrace; print(ddtrace)'
            """,
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
        },
    )
    logs = logs.decode()
    assert re.search(r"Operation took 1\d{3}ms", logs) is not None
    assert "command failed terminated by signal: Some(9)" in logs
    assert "timed out" in logs
    assert "<module 'ddtrace'" in logs
