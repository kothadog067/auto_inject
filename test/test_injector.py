import pytest


@pytest.mark.parametrize("shell", ["/bin/bash", "/bin/sh"])
@pytest.mark.parametrize(
    "base_image",
    [
        "ubuntu:20.04",
        "ubuntu:22.04",
        "centos:8",
        "debian:10",
        "debian:12",
        "fedora:37",
        "fedora:40",
    ],
)
def test_disabled(base_image, build_base, shell):
    logs = build_base.run(
        [
            shell,
            "-c",
            "ls home",
        ],
        env={
            "DD_INSTRUMENT_SERVICE_WITH_APM": "false",
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
        },
    )
    assert logs.decode().startswith("debug enabled\nflag set, not injecting\n")


def test_calls_processor(base_image, build_base):
    logs = build_base.run(
        [
            "/bin/bash",
            "-c",
            "ls home",
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
        },
    )
    logs = logs.decode()
    assert "calling go processor\n" in logs
