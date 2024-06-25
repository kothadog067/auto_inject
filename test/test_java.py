import pytest

from .common import DATADOG_INSTALLER_UBUNTU
from .common import DEBIAN_ADD_DATADOG_REPOSITORY


def ubuntu_java_image(ubuntu_version):
    return f"""
FROM ubuntu:{ubuntu_version}
RUN apt-get update && apt-get install -y curl default-jre
RUN {DEBIAN_ADD_DATADOG_REPOSITORY}
# Test with the latest published version of the Java package
RUN apt-get install -y datadog-apm-library-java
RUN echo "#!/bin/bash\\nenv" > /usr/bin/mvn
RUN chmod +x /usr/bin/mvn
"""


def injector_oci_java_migration(ubuntu_version):
    return f"""
FROM ubuntu:{ubuntu_version}
RUN apt-get update && apt-get install -y default-jre
{DATADOG_INSTALLER_UBUNTU}
RUN apt-get install -y datadog-apm-library-java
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


@pytest.mark.parametrize("library_dockerfile", [injector_oci_java_migration("22.04")])
def test_java_oci_migration(build_library_image, library_dockerfile):
    logs = build_library_image.run(
        [
            "bash",
            "-c",
            "java -verbose:class || true",
        ]
    )
    # Assert datadog classes are loaded
    assert b"datadog.trace" in logs



@pytest.mark.parametrize("library_dockerfile", [ubuntu_java_image("22.04")])
def test_mvn_configuration_default(build_library_image, library_dockerfile):
    logs = build_library_image.run(
        [
            "bash",
            "-c",
            "mvn spring-boot:run",
        ]
    )
    for env in [
        b"DD_TRACE_ENABLED=true",
        b"DD_LOGS_INJECTION=true",
        b"DD_TRACE_HEALTH_METRICS_ENABLED=true",
        b"JAVA_TOOL_OPTIONS=-javaagent:/opt/datadog/apm/library/java/dd-java-agent.jar",
    ]:
        assert env in logs
