import pytest


@pytest.fixture
def build_ubuntu(build_inject_image):
    return build_inject_image(
        "inject-python-ubuntu24.04",
        """
FROM ubuntu:24.04
RUN apt-get update && apt-get install -y curl python3

# Add the Datadog apt repo but don't install anything
RUN DD_INSTALL_ONLY=true DD_NO_AGENT_INSTALL=true  bash -c "$(curl -L https://s3.amazonaws.com/dd-agent/scripts/install_script_agent7.sh)"
# Install the Python APM library
RUN apt-get install -y datadog-apm-library-python
""",
    )


def test_library_injected(build_ubuntu):
    p = build_ubuntu.run(
        [
            "bash",
            "-c",
            "python3 -c 'import ddtrace'",
        ]
    )
    assert p.returncode == 0
