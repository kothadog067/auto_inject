import pytest


def ubuntu_python_image(ubuntu_version):
    return f"""
FROM ubuntu:{ubuntu_version}
RUN apt-get update && apt-get install -y curl python3
RUN DD_INSTALL_ONLY=true DD_NO_AGENT_INSTALL=true bash -c "$(curl -L https://s3.amazonaws.com/dd-agent/scripts/install_script_agent7.sh)"
# Test with the latest published version of the Python package
RUN apt-get install -y datadog-apm-library-python
"""


@pytest.mark.parametrize("library_dockerfile", [ubuntu_python_image("22.04")])
def test_library_injected(build_library_image, library_dockerfile):
    logs = build_library_image.run(
        [
            "bash",
            "-c",
            "python3 -c 'import ddtrace'",
        ],
    )
    assert logs == b""


@pytest.mark.parametrize(
    "library_dockerfile",
    [
        ubuntu_python_image("22.04"),
        ubuntu_python_image("20.04"),
    ],
)
def test_library_traces(build_library_image, library_dockerfile, test_agent):
    logs = build_library_image.run(
        [
            "bash",
            "-c",
            "python3 -c 'import ddtrace; ddtrace.tracer.trace(\"test\").finish()'",
        ],
    )
    assert logs == b""
    span = test_agent.wait_for_num_traces(1)[0][0]
    assert span["name"] == "test"
