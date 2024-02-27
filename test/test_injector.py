import pytest


@pytest.mark.parametrize("shell", ["/bin/bash", "/bin/sh"])
@pytest.mark.parametrize(
    "base_image",
    [
        "ubuntu:22.04",
        "ubuntu:20.04",
        "centos:8",
        "debian:12",
        "debian:11",
        "debian:10",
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
