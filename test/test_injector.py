import pytest


@pytest.fixture(scope="module")
def build_ubuntu24_04(build_inject_image):
    return build_inject_image(
        "inject-ubuntu24.04",
        """
FROM ubuntu:24.04
RUN apt-get update && apt-get install -y curl python3
""",
    )


def test_disabled(build_ubuntu24_04):
    p = build_ubuntu24_04.run(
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
    assert p.returncode == 0
    assert p.stdout.decode() == "ubuntu\n"
    assert (
        p.stderr.decode()
        == "debug enabled\nflag set, not injecting\n"
    )
