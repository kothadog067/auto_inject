import re
import pytest

from .common import (
    oci_package_language,
    DATADOG_INSTALLER_UBUNTU,
    DATADOG_INSTALLER_FEDORA,
)


def php54():
    return f"""
FROM centos:7

# Fix yum config, as centos 7 is EOL and mirrorlist.centos.org does not resolve anymore
# https://serverfault.com/a/1161847
RUN sed -i s/mirror.centos.org/vault.centos.org/g /etc/yum.repos.d/*.repo \\
    && sed -i s/^#.*baseurl=http/baseurl=http/g /etc/yum.repos.d/*.repo \\
    && sed -i s/^mirrorlist=http/#mirrorlist=http/g /etc/yum.repos.d/*.repo
RUN yum install -y php

{DATADOG_INSTALLER_FEDORA}
{oci_package_language("apm-library-php-package", "latest")}
"""


def php55():
    return f"""
FROM registry.ddbuild.io/images/mirror/php:5.5

# Fix EOL Debian Jessie
RUN echo "deb http://archive.debian.org/debian/ jessie-backports main" > /etc/apt/sources.list && \\
    echo "deb-src http://archive.debian.org/debian/ jessie-backports main" >> /etc/apt/sources.list && \\
    echo "deb http://archive.debian.org/debian/ jessie main contrib non-free" >> /etc/apt/sources.list && \\
    echo "deb-src http://archive.debian.org/debian/ jessie main contrib non-free" >> /etc/apt/sources.list && \\
    echo "APT::Get::force-yes "true";" > /etc/apt/apt.conf.d/99datadog

{DATADOG_INSTALLER_UBUNTU}
{oci_package_language("apm-library-php-package", "latest")}
"""


def php56():
    return f"""
FROM registry.ddbuild.io/images/mirror/ubuntu:24.04

RUN apt update && apt install --yes software-properties-common
RUN add-apt-repository ppa:ondrej/php
RUN apt update && apt install --yes php5.6-cli

# Hack!
# The requirements.json file provided by PHP prevents PHP 5 from being injected.
RUN mv /usr/bin/php5.6 /usr/bin/php

{DATADOG_INSTALLER_UBUNTU}
{oci_package_language("apm-library-php-package", "latest")}
"""


def php70():
    return f"""
FROM registry.ddbuild.io/images/mirror/ubuntu:24.04

RUN apt update && apt install --yes software-properties-common
RUN add-apt-repository ppa:ondrej/php
RUN apt update && apt install --yes php7.0-cli

{DATADOG_INSTALLER_UBUNTU}
{oci_package_language("apm-library-php-package", "latest")}
"""


def php74():
    return f"""
FROM registry.ddbuild.io/images/mirror/ubuntu:24.04

RUN apt update && apt install --yes software-properties-common
RUN add-apt-repository ppa:ondrej/php
RUN apt update && apt install --yes php7.4-cli

{DATADOG_INSTALLER_UBUNTU}
{oci_package_language("apm-library-php-package", "latest")}
"""


def php80():
    return f"""
FROM registry.ddbuild.io/images/mirror/ubuntu:24.04

RUN apt update && apt install --yes software-properties-common
RUN add-apt-repository ppa:ondrej/php
RUN apt update && apt install --yes php8.0-cli

{DATADOG_INSTALLER_UBUNTU}
{oci_package_language("apm-library-php-package", "latest")}
"""


def php84():
    return f"""
FROM registry.ddbuild.io/images/mirror/ubuntu:24.04

RUN apt update && apt install --yes software-properties-common
RUN add-apt-repository ppa:ondrej/php
RUN apt update && apt install --yes php8.4-cli

{DATADOG_INSTALLER_UBUNTU}
{oci_package_language("apm-library-php-package", "latest")}
"""


def apache():
    return f"""
FROM registry.ddbuild.io/images/mirror/ubuntu:24.04

RUN apt update && apt install --yes apache2

{DATADOG_INSTALLER_UBUNTU}
{oci_package_language("apm-library-php-package", "latest")}
"""


@pytest.mark.skip_on_arm64
@pytest.mark.parametrize(
    "library_dockerfile",
    [php54(), php55(), php56()],
    ids=["PHP 5.4", "PHP 5.5", "PHP 5.6"],
)
@pytest.mark.parametrize(
    "new_injection_mode",
    [True, False],
    ids=["new_injection_mode", "old_injection_mode"],
)
def test_php5_is_not_injected(
    build_library_image,
    library_dockerfile,
    request,
    assert_apm_telemetry,
    new_injection_mode,
):
    stdout, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            "export LD_PRELOAD=/opt/datadog/apm/inject/launcher.preload.so; export DD_APM_INSTRUMENTATION_DEBUG=true; php -v",
        ],
        env={
            "DD_NEW_INJECTION_MODE": "1" if new_injection_mode else "0",
        },
    )

    php_version = re.escape(request.node.callspec._idlist[1])
    pattern = f"{php_version}\\.[0-9a-z.+-]+ \\(cli\\)"
    assert re.match(pattern, stdout) is not None

    assert "detected language: 'php'" in stderr
    assert "detected language version: '5'" in stderr
    assert "skip injection: php5 is not supported" in stderr

    assert_apm_telemetry(
        [
            {
                "name": "inject.skip",
                "tags": [
                    "language_name:php",
                    "reason:unsupported_php5",
                ],
            },
        ]
    )


@pytest.mark.parametrize(
    "library_dockerfile", [php70(), php74()], ids=["PHP 7.0", "PHP 7.4"]
)
@pytest.mark.parametrize(
    "new_injection_mode",
    [True, False],
    ids=["new_injection_mode", "old_injection_mode"],
)
def test_php7_is_injected(
    build_library_image,
    library_dockerfile,
    request,
    assert_apm_telemetry,
    new_injection_mode,
):
    stdout, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            "export LD_PRELOAD=/opt/datadog/apm/inject/launcher.preload.so; export DD_APM_INSTRUMENTATION_DEBUG=true; php -v",
        ],
        env={
            "DD_NEW_INJECTION_MODE": "1" if new_injection_mode else "0",
        },
    )

    php_version = re.escape(request.node.callspec._idlist[1])
    pattern = f"{php_version}\\.[0-9a-z.+-]+ \\(cli\\)"
    assert re.match(pattern, stdout) is not None

    assert "detected language: 'php'" in stderr
    assert "detected language version: '7'" in stderr
    assert "skip injection:" not in stderr
    assert (
        "DD_LOADER_PACKAGE_PATH=/opt/datadog-packages/datadog-apm-library-php/"
        in stderr
    )

    if new_injection_mode:
        assert "setting envs using new injection mode" in stderr
    else:
        assert "injection configs match!" in stderr

    assert_apm_telemetry(
        [
            {
                "name": "inject.success",
                "tags": [
                    "language_name:php",
                ],
            },
        ]
    )


@pytest.mark.parametrize(
    "library_dockerfile", [php80(), php84()], ids=["PHP 8.0", "PHP 8.4"]
)
@pytest.mark.parametrize(
    "new_injection_mode",
    [True, False],
    ids=["new_injection_mode", "old_injection_mode"],
)
def test_php8_is_injected(
    build_library_image,
    library_dockerfile,
    request,
    assert_apm_telemetry,
    new_injection_mode,
):
    stdout, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            "export LD_PRELOAD=/opt/datadog/apm/inject/launcher.preload.so; export DD_APM_INSTRUMENTATION_DEBUG=true; php -v; sleep 1",
        ],
        env={
            "DD_NEW_INJECTION_MODE": "1" if new_injection_mode else "0",
        },
    )

    php_version = re.escape(request.node.callspec._idlist[1])
    pattern = f"{php_version}\\.[0-9a-z.+-]+ \\(cli\\)"
    assert re.match(pattern, stdout) is not None

    assert "detected language: 'php'" in stderr
    assert "detected language version: '8'" in stderr
    assert "skip injection:" not in stderr
    assert (
        "DD_LOADER_PACKAGE_PATH=/opt/datadog-packages/datadog-apm-library-php/"
        in stderr
    )

    if new_injection_mode:
        assert "setting envs using new injection mode" in stderr
    else:
        assert "injection configs match!" in stderr

    assert_apm_telemetry(
        [
            {
                "name": "inject.success",
                "tags": [
                    "language_name:php",
                ],
            },
            {
                "name": "library_entrypoint.start",
                "tags": [
                    "language_name:php",
                ],
            },
            {
                "name": "library_entrypoint.complete",
                "tags": [
                    "language_name:php",
                ],
            },
        ]
    )


@pytest.mark.parametrize("library_dockerfile", [apache()], ids=["apache"])
@pytest.mark.parametrize(
    "new_injection_mode",
    [True, False],
    ids=["new_injection_mode", "old_injection_mode"],
)
def test_php_apache(
    build_library_image,
    library_dockerfile,
    request,
    assert_apm_telemetry,
    new_injection_mode,
):
    stdout, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            "export LD_PRELOAD=/opt/datadog/apm/inject/launcher.preload.so; export DD_APM_INSTRUMENTATION_DEBUG=true; apache2 -v",
        ],
        env={
            "DD_NEW_INJECTION_MODE": "1" if new_injection_mode else "0",
        },
    )

    assert "detected language: 'php'" in stderr
    assert "detected language version: '0'" in stderr
    assert "process potentially uses PHP (e.g. apache2)" in stderr
    assert (
        "DD_LOADER_PACKAGE_PATH=/opt/datadog-packages/datadog-apm-library-php/"
        in stderr
    )

    if new_injection_mode:
        assert "setting envs using new injection mode" in stderr
    else:
        assert "injection configs match!" in stderr

    assert_apm_telemetry(
        [
            {
                "name": "inject.success",
                "tags": [
                    "language_name:php",
                ],
            },
        ]
    )
