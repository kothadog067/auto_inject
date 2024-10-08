import pytest

from .common import parse_docker_base_image

def ubuntu(ubuntu_version):
    return f"""
FROM ubuntu:{ubuntu_version}
"""


def alpine(alpine_version):
    return f"""
FROM alpine:{alpine_version}
"""

@pytest.mark.parametrize(
    "library_dockerfile,expected_version",
    [
        (ubuntu("22.04"), b"glibc:2.35"),
        (ubuntu("18.04"), b"glibc:2.27"),
    ]
)
def test_glibc_version(build_library_image, library_dockerfile, expected_version):
    logs = build_library_image.run(
        [
            "ls",
        ],
        env={"DD_APM_INSTRUMENTATION_DEBUG": "true"}
    )
    # Assert datadog classes are loaded
    assert expected_version in logs

@pytest.mark.parametrize(
    "library_dockerfile",
    [alpine("3.14")],
    ids=parse_docker_base_image,
)
def test_musl_detected(build_library_image, library_dockerfile):
    logs = build_library_image.run(
        [
            "ls",
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
            "LD_PRELOAD": "/opt/datadog/apm/inject/launcher.preload.so"
            }
    )
    assert b"musl:" in logs
