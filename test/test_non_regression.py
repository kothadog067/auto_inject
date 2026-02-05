import pytest

from .common import parse_docker_base_image


def aws_on_alpine(version):
    return f"""
FROM registry.ddbuild.io/images/mirror/frolvlad/alpine-glibc:{version}

RUN apk add curl unzip

RUN curl -sL "https://awscli.amazonaws.com/awscli-exe-linux-$(uname -m).zip" -o awscliv2.zip \
    && unzip awscliv2.zip \
    && aws/install \
    && rm -rf \
        awscliv2.zip \
        aws \
        /usr/local/aws-cli/v2/*/dist/aws_completer \
        /usr/local/aws-cli/v2/*/dist/awscli/data/ac.index \
        /usr/local/aws-cli/v2/*/dist/awscli/examples
"""


@pytest.mark.parametrize(
    "library_dockerfile",
    [aws_on_alpine("alpine-3.22_glibc-2.42")],
    ids=parse_docker_base_image,
)
def test_non_regression_aws_glibc_binary_on_alpine(
    build_library_image, library_dockerfile
):
    """
    Ensure that a glibc-linked binary (e.g., "aws") can run on Alpine Linux using a compatibility layer.
    Previously, UUID generation could crash due to libuuid incompatibilities.
    See https://github.com/DataDog/auto_inject/pull/788
    """
    stdout, stderr = build_library_image.run(
        [
            "sh",
            "-c",
            "aws --version && echo aws_exit_code $?",
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
            "LD_PRELOAD": "/opt/datadog/apm/inject/launcher.preload.so",
        },
    )

    assert "injector finished" in stderr

    assert "aws-cli/" in stdout
    assert "aws_exit_code 0" in stdout
