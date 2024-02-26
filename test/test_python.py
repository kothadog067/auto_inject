import pytest


@pytest.fixture
def build_ubuntu(build_inject_image):
    return build_inject_image(
        "inject-python-ubuntu22.04",
        """
FROM ubuntu:22.04
RUN apt-get update && apt-get install -y curl python3

# Add the Datadog apt repo but don't install anything
RUN DD_INSTALL_ONLY=true DD_NO_AGENT_INSTALL=true bash -c "$(curl -L https://s3.amazonaws.com/dd-agent/scripts/install_script_agent7.sh)"
# Install the Python APM library
RUN apt-get install -y datadog-apm-library-python
""",
    )


def test_library_injected(build_ubuntu):
    logs = build_ubuntu.run(
        [
            "bash",
            "-c",
            "python3 -c 'import ddtrace'",
        ],
    )
    assert logs == b""


def test_library_traces(build_ubuntu, test_agent):
    logs = build_ubuntu.run(
        [
            "bash",
            "-c",
            "python3 -c 'import ddtrace; ddtrace.tracer.trace(\"test\").finish()'",
        ],
    )
    assert logs == b""
    span = test_agent.wait_for_num_traces(1)[0][0]
    assert span["name"] == "test"
