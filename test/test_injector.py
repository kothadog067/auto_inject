import pytest


@pytest.fixture
def base_image():
    return "ubuntu:24.04"


@pytest.fixture
def base_setup():
    return ""


@pytest.fixture
def build_base(build_inject_image, base_image, base_setup):
    is_musl = False
    if "alpine" in base_image:
        is_musl = True
    return build_inject_image(
        f"inject-base-{base_image}",
        f"""
FROM {base_image}
{base_setup}
""",
        musl=is_musl,
    )


@pytest.mark.parametrize("shell", ["/bin/bash", "/bin/sh"])
@pytest.mark.parametrize("base_image", [
    "ubuntu:24.04",
    "ubuntu:20.04",
    # "alpine:3.19",
    "centos:8",
    "debian:11",
    "fedora:37",
    "fedora:40",
])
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
