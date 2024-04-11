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


def ubuntu_updater_java_image(ubuntu_version):
    return f"""
FROM ubuntu:{ubuntu_version}
RUN apt-get update && apt-get install -y curl default-jre
RUN apt-get install -y systemd libcap2-bin
RUN DD_API_KEY=notarealkey DD_INSTALL_UPDATER=true bash -c "$(curl -L https://storage.googleapis.com/updater-dev/install.sh)"
RUN /opt/datadog/updater/bin/updater/updater bootstrap -P datadog-apm-library-java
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


@pytest.mark.parametrize("library_dockerfile", [ubuntu_updater_java_image("22.04")])
def test_library_injected_updater(build_library_image, library_dockerfile):
    logs = build_library_image.run(
        [
            "bash",
            "-c",
            "java -verbose:class || true",
        ]
    )
    # Assert datadog classes are loaded
    assert b"datadog.trace" in logs
