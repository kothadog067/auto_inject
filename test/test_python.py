import pytest

from .common import DATADOG_INSTALLER_UBUNTU
from .common import DEBIAN_ADD_DATADOG_REPOSITORY


def ubuntu_python_image(ubuntu_version):
    return f"""
FROM ubuntu:{ubuntu_version}
RUN apt-get update && apt-get install -y curl python3
RUN {DEBIAN_ADD_DATADOG_REPOSITORY}
RUN apt-get install -y datadog-apm-library-python
"""


def alpine_python_image(alpine_version):
    return f"""
FROM alpine:{alpine_version}
RUN apk add --no-cache python3 bash
"""


def ubuntu_installer_python_image(ubuntu_version):
    return f"""
FROM ubuntu:{ubuntu_version}
RUN apt-get update && apt-get install -y python3
{DATADOG_INSTALLER_UBUNTU}
RUN /opt/datadog-installer/bin/installer/installer install "oci://docker.io/datadog/apm-library-python-package-dev:2.8.2-dev-1"
"""


@pytest.mark.parametrize("library_dockerfile", [ubuntu_python_image("22.04")])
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
    "library_dockerfile,is_musl",
    [
        [ubuntu_python_image("20.04"), False],
        [ubuntu_python_image("22.04"), False],
        [alpine_python_image("3.14"), True],
    ],
)
def test_library_traces(build_library_image, library_dockerfile, test_agent, is_musl):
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


@pytest.mark.parametrize("library_dockerfile", [ubuntu_installer_python_image("22.04")])
def test_library_injected_installer(
    build_library_image, library_dockerfile, test_agent
):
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
