import platform
import pytest

from .common import parse_docker_base_image


def php54():
    return """
FROM centos:7
# Fix yum config, as centos 7 is EOL and mirrorlist.centos.org does not resolve anymore
# https://serverfault.com/a/1161847
RUN sed -i s/mirror.centos.org/vault.centos.org/g /etc/yum.repos.d/*.repo \\
    && sed -i s/^#.*baseurl=http/baseurl=http/g /etc/yum.repos.d/*.repo \\
    && sed -i s/^mirrorlist=http/#mirrorlist=http/g /etc/yum.repos.d/*.repo
RUN yum install -y php
"""

def php55():
    return """
FROM php:5.5
"""

@pytest.mark.parametrize("library_dockerfile", [php54()], ids=parse_docker_base_image)
def test_php54_is_not_injected(build_library_image, library_dockerfile):
    _, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            "export LD_PRELOAD=/opt/datadog/apm/inject/launcher.preload.so; export DD_APM_INSTRUMENTATION_DEBUG=true; php -v",
        ]
    )
    assert "PHP <= 5.4 detected, not injecting" in stderr
    assert "php processor matched" not in stderr


@pytest.mark.parametrize("library_dockerfile", [php55()], ids=parse_docker_base_image)
@pytest.mark.skipif("x86_64" not  in platform.platform(), reason="the php55 image is amd64 only so this test fails on mac M1/2")
def test_php_is_injected(build_library_image, library_dockerfile):
    _, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            "export LD_PRELOAD=/opt/datadog/apm/inject/launcher.preload.so; export DD_APM_INSTRUMENTATION_DEBUG=true; php -v",
        ]
    )
    assert "PHP <= 5.4 detected, not injecting" not in stderr
    assert "php processor matched" in stderr
