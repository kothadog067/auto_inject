import pytest

from .common import (
    oci_package_language,
    parse_docker_base_image,
    DATADOG_INSTALLER_UBUNTU,
    get_registry,
)


def ubuntu_nodejs_image(ubuntu_version):
    return f"""
FROM {get_registry()}/ubuntu:{ubuntu_version}
RUN apt-get update && apt-get install -y curl nodejs
{DATADOG_INSTALLER_UBUNTU}
{oci_package_language("apm-library-js-package", "latest")}
"""


def ubuntu_nodejs_image_no_sdk(ubuntu_version):
    """Ubuntu with Node.js but no APM JS SDK installed."""
    return f"""
FROM {get_registry()}/ubuntu:{ubuntu_version}
RUN apt-get update && apt-get install -y curl nodejs
"""


def ubuntu_nodejs_image_empty_library(ubuntu_version):
    """Ubuntu with Node.js and the library dir present but empty (no init.js or initialize.mjs)."""
    return f"""
FROM {get_registry()}/ubuntu:{ubuntu_version}
RUN apt-get update && apt-get install -y curl nodejs
# Create library dir so FindInstallationLocation returns it, but no init.js/initialize.mjs
RUN mkdir -p /opt/datadog/apm/library/nodejs
"""


@pytest.mark.parametrize(
    "library_dockerfile", [ubuntu_nodejs_image("22.04")], ids=parse_docker_base_image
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
            "node -v",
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


@pytest.mark.parametrize(
    "library_dockerfile",
    [ubuntu_nodejs_image_no_sdk("22.04")],
    ids=parse_docker_base_image,
)
def test_nodejs_no_sdk_does_not_break(build_library_image, library_dockerfile):
    """
    When the Node.js SDK is not installed, the injector should skip injection.
    """
    stdout, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            "node -v",
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
        },
    )

    # Injector skips when library is not installed
    assert "no language support found" in stderr
    assert "inject process exited with error 55" in stderr

    # Node runs successfully (e.g. prints v20.x.x or similar)
    assert stdout.strip().startswith("v")


@pytest.mark.parametrize(
    "library_dockerfile",
    [ubuntu_nodejs_image_empty_library("22.04")],
    ids=parse_docker_base_image,
)
def test_nodejs_empty_library_does_not_break(build_library_image, library_dockerfile):
    """
    When the Node.js library dir exists (/opt/datadog/apm/library/nodejs) but is empty
    (no init.js or initialize.mjs), the injector should skip injection and node should still run.
    """
    stdout, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            "node -v",
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
        },
    )

    # Injector skips when library files are missing (exit 55)
    assert "inject process exited with error 55" in stderr
    # Either no language support (path not found) or init.js missing (dir exists but empty)
    assert "no language support found" in stderr or "init.js does not exist" in stderr

    # Node runs successfully (e.g. prints v20.x.x or similar)
    assert stdout.strip().startswith("v")
