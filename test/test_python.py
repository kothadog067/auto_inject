import os

import pytest

from .common import (
    oci_package_language,
    parse_docker_base_image,
    DATADOG_INSTALLER_UBUNTU,
)


def python_library_version():
    """
    Get the Python library version for telemetry assertions.

    Can be overridden via DD_TRACE_PY_VERSION environment variable.
    This should match the actual version reported by the tracer, regardless
    of the OCI image tag used (which may be a pipeline ID).

    Returns:
        str: Expected Python tracer version for test assertions
    """
    return os.environ.get("DD_TRACE_PY_VERSION", "2.12.2")


def ubuntu_python_image(ubuntu_version):
    return f"""
FROM ubuntu:{ubuntu_version}
RUN apt-get update && apt-get install -y curl python3
{DATADOG_INSTALLER_UBUNTU}
{oci_package_language("apm-library-python-package", python_library_version())}
"""


@pytest.mark.parametrize(
    "library_dockerfile", [ubuntu_python_image("22.04")], ids=parse_docker_base_image
)
@pytest.mark.parametrize(
    "new_injection_mode",
    [True, False],
    ids=["new_injection_mode", "old_injection_mode"],
)
def test_library_injected(build_library_image, library_dockerfile, new_injection_mode):
    stdout, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            "python3 -c 'import ddtrace'",
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
            "DD_NEW_INJECTION_MODE": "1" if new_injection_mode else "0",
        },
    )

    if new_injection_mode:
        assert "setting envs using new injection mode" in stderr
    else:
        assert "injection configs match!" in stderr

    assert stdout == ""


@pytest.mark.parametrize(
    "library_dockerfile",
    [
        ubuntu_python_image("20.04"),
        ubuntu_python_image("22.04"),
    ],
    ids=parse_docker_base_image,
)
@pytest.mark.parametrize(
    "new_injection_mode",
    [True, False],
    ids=["new_injection_mode", "old_injection_mode"],
)
def test_library_traces(
    build_library_image, library_dockerfile, test_agent, new_injection_mode
):
    stdout, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            "python3 -c 'import ddtrace; ddtrace.tracer.trace(\"test\").finish()'",
        ],
        env={
            "DD_APM_RECEIVER_SOCKET": "/var/run/datadog/apm.socket",
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
            "DD_NEW_INJECTION_MODE": "1" if new_injection_mode else "0",
        },
    )
    assert stdout == ""

    if new_injection_mode:
        assert "setting envs using new injection mode" in stderr
    else:
        assert "injection configs match!" in stderr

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
{oci_package_language("apm-library-python-package", python_library_version())}
RUN ln -s /usr/bin/python3 /usr/bin/python
"""


@pytest.mark.parametrize(
    "library_dockerfile", [ubuntu_multi_exec_image()], ids=parse_docker_base_image
)
@pytest.mark.parametrize(
    "new_injection_mode",
    [True, False],
    ids=["new_injection_mode", "old_injection_mode"],
)
@pytest.mark.parametrize(
    "exec", ["python", "python3", "python", "python3.10", "/usr/bin/python3"]
)
def test_diff_execs(
    build_library_image, library_dockerfile, exec, test_agent, new_injection_mode
):
    stdout, stderr = build_library_image.run(
        ["bash", "-c", f"{exec} -c 'import ddtrace; print(ddtrace)'"],
        env={
            "DD_APM_RECEIVER_SOCKET": "/var/run/datadog/apm.socket",
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
            "DD_NEW_INJECTION_MODE": "1" if new_injection_mode else "0",
        },
    )

    telemetry_req = test_agent.wait_for_telemetry_event("generate-metrics")
    assert "<module 'ddtrace'" in stdout

    assert telemetry_req["application"]["tracer_version"] == python_library_version()

    if new_injection_mode:
        assert "setting envs using new injection mode" in stderr
    else:
        assert "injection configs match!" in stderr
