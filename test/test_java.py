import os

import pytest

from .common import DEBIAN_ADD_DATADOG_REPOSITORY


if os.getenv("INJECTOR_VERSION") == "rust":
    pytest.skip(
        "Rust implementation doesn't support injection yet", allow_module_level=True
    )


def ubuntu_java_image(ubuntu_version):
    return f"""
FROM ubuntu:{ubuntu_version}
RUN apt-get update && apt-get install -y curl default-jre
RUN {DEBIAN_ADD_DATADOG_REPOSITORY}
# Test with the latest published version of the Java package
RUN apt-get install -y datadog-apm-library-java
"""


def ubuntu_installer_java_image(ubuntu_version):
    return f"""
FROM ubuntu:{ubuntu_version}
RUN apt-get update && apt-get install -y curl default-jre

# Work around for the installer requiring an agent installation
RUN mkdir -p /etc/datadog-agent/
RUN touch /etc/datadog-agent/system-probe.yaml.example
RUN touch /etc/datadog-agent/security-agent.yaml.example
RUN touch /etc/datadog-agent/datadog.yaml

RUN DD_NO_AGENT_INSTALL=true bash -c "$(curl -L https://s3.amazonaws.com/dd-agent/scripts/install_script_agent7.sh)"
RUN apt-get install -y datadog-installer
RUN /opt/datadog-installer/bin/installer/installer bootstrap --package apm-library-java
"""


@pytest.mark.parametrize("library_dockerfile", [ubuntu_java_image("22.04")])
def test_library_injected(build_library_image, library_dockerfile):
    # Java commands without a jar or module fail with an exit code of 1
    logs = build_library_image.run(
        [
            "bash",
            "-c",
            "java -verbose:class || true",
        ]
    )
    # Assert datadog classes are loaded
    assert b"datadog.trace" in logs


@pytest.mark.parametrize("library_dockerfile", [ubuntu_installer_java_image("22.04")])
def test_library_injected_installer(build_library_image, library_dockerfile):
    logs = build_library_image.run(
        [
            "bash",
            "-c",
            "java -verbose:class || true",
        ]
    )
    # Assert datadog classes are loaded
    assert b"datadog.trace" in logs
