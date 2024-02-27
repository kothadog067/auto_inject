import pytest


@pytest.fixture
def build_ubuntu24_04(build_inject_image, injector_version):
    return build_inject_image(
        "inject-ubuntu24.04",
        """
FROM ubuntu:24.04
RUN apt-get update && apt-get install -y curl
""",
        injector_version=injector_version,
    )


@pytest.mark.parametrize("injector_version", ["c", "rust"])
def test_disabled(build_ubuntu24_04, injector_version):
    logs = build_ubuntu24_04.run(
        [
            "bash",
            "-c",
            "ls home",
        ],
        env={
            "DD_INSTRUMENT_SERVICE_WITH_APM": "false",
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
        },
    )
    assert logs.decode() == "debug enabled\nflag set, not injecting\nubuntu\n"
