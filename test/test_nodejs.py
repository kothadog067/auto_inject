import pytest

from .common import (
    oci_package_language,
    parse_docker_base_image,
    DATADOG_INSTALLER_UBUNTU,
)

from .conftest import assert_no_injection, assert_injection


def ubuntu_nodejs_image(ubuntu_version):
    return f"""
FROM ubuntu:{ubuntu_version}
RUN apt-get update && apt-get install -y curl nodejs
{DATADOG_INSTALLER_UBUNTU}
{oci_package_language("apm-library-js-package", "latest")}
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

    assert_injection(stderr, new_injection_mode)


def ubuntu_nodejs_with_ddtrace_in_devdeps(ubuntu_version):
    return f"""
FROM ubuntu:{ubuntu_version}
RUN apt-get update && apt-get install -y curl nodejs npm
{DATADOG_INSTALLER_UBUNTU}
{oci_package_language("apm-library-js-package", "latest")}
WORKDIR /app
RUN echo '{{"name": "test-app", "devDependencies": {{"dd-trace": "^2.0.0"}}}}' > package.json
ENV NODE_ENV=production
RUN npm install
"""


def ubuntu_nodejs_with_ddtrace_installed(ubuntu_version):
    return f"""
FROM ubuntu:{ubuntu_version}
RUN apt-get update && apt-get install -y curl nodejs npm
{DATADOG_INSTALLER_UBUNTU}
{oci_package_language("apm-library-js-package", "latest")}
WORKDIR /app
RUN echo '{{"name": "test-app", "dependencies": {{"dd-trace": "^2.0.0"}}}}' > package.json
ENV NODE_ENV=production
RUN npm install
"""


@pytest.mark.parametrize(
    "library_dockerfile",
    [ubuntu_nodejs_with_ddtrace_in_devdeps("22.04")],
    ids=parse_docker_base_image,
)
@pytest.mark.parametrize(
    "new_injection_mode",
    [True, False],
    ids=["new_injection_mode", "old_injection_mode"],
)
def test_injection_proceeds_when_ddtrace_in_devdeps_only(
    build_library_image, library_dockerfile, new_injection_mode
):
    stdout, stderr = build_library_image.run(
        ["node", "-v"],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
            "DD_NEW_INJECTION_MODE": "1" if new_injection_mode else "0",
        },
    )
    assert "dd-trace already installed" not in stderr
    assert_injection(stderr, new_injection_mode)


@pytest.mark.parametrize(
    "library_dockerfile",
    [ubuntu_nodejs_with_ddtrace_installed("22.04")],
    ids=parse_docker_base_image,
)
@pytest.mark.parametrize(
    "new_injection_mode",
    [True, False],
    ids=["new_injection_mode", "old_injection_mode"],
)
def test_injection_skipped_when_ddtrace_installed(
    build_library_image, library_dockerfile, new_injection_mode
):
    stdout, stderr = build_library_image.run(
        ["node", "-v"],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
            "DD_NEW_INJECTION_MODE": "1" if new_injection_mode else "0",
        },
    )
    assert "dd-trace already installed" in stderr
    assert_no_injection(stderr, new_injection_mode)


def ubuntu_nodejs_with_ddtrace_in_parent(ubuntu_version):
    return f"""
FROM ubuntu:{ubuntu_version}
RUN apt-get update && apt-get install -y curl nodejs npm
{DATADOG_INSTALLER_UBUNTU}
{oci_package_language("apm-library-js-package", "latest")}
WORKDIR /app
RUN echo '{{"name": "test-app", "dependencies": {{"dd-trace": "^2.0.0"}}}}' > package.json
ENV NODE_ENV=production
RUN npm install
RUN mkdir -p /app/src/services
"""


@pytest.mark.parametrize(
    "library_dockerfile",
    [ubuntu_nodejs_with_ddtrace_in_parent("22.04")],
    ids=parse_docker_base_image,
)
@pytest.mark.parametrize(
    "new_injection_mode",
    [True, False],
    ids=["new_injection_mode", "old_injection_mode"],
)
def test_injection_skipped_when_ddtrace_in_parent(
    build_library_image, library_dockerfile, new_injection_mode
):
    """
    Verify that when node_modules/dd-trace exists in a parent directory, injection is skipped.
    This tests the parent directory traversal logic.
    """
    stdout, stderr = build_library_image.run(
        ["bash", "-c", "cd /app/src/services && node -v"],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
            "DD_NEW_INJECTION_MODE": "1" if new_injection_mode else "0",
        },
    )
    assert "dd-trace already installed" in stderr
    assert_no_injection(stderr, new_injection_mode)
