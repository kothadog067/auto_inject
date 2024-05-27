import pytest
from . import docker
from .conftest import scrub_logs

@pytest.mark.parametrize(
    ("base_image_dockerfile", "image_prefix"),
    [
        ("RUN apt-get update && apt-get install -y python3\n", "python")
    ]
)
def test_telemetry_sent(build_base: docker.DockerImage):
    """Telemetry should be submitted when instrumentating a language which is supported"""
    logs = build_base.run(
        [
            "/bin/bash",
            "-c",
            "python3 -c 'pass'"
        ],
        {
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
        }
    ).decode()
    logs = scrub_logs(logs)

    assert '{"level":"debug","ts": TIMESTAMP,"caller":"telemetry/client.go:NNN","msg":"submitting telemetry metric","command":"telemetry","name":"host_lib_injection.failure","value":1,"tags":[]}' in logs

def test_telemetry_process_started(build_base: docker.DockerImage):
    logs = build_base.run(
        [
            "/bin/bash",
            "-c",
            "sleep 5"
        ],
        {
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
        }
    ).decode()
    logs = scrub_logs(logs)
    assert '{"level":"debug","ts": TIMESTAMP,"caller":"process/main.go:NNN","msg":"starting process","command":"telemetry"}' in logs
    assert '{"level":"debug","ts": TIMESTAMP,"caller":"process/main.go:NNN","msg":"exiting process","command":"telemetry"}' in logs



def test_telemetry_not_sent(build_base: docker.DockerImage):
    """Telemetry should not be sent when the command is on the deny list"""
    logs = build_base.run(
        [
            "/bin/bash",
            "-c",
            "sleep 5"
        ],
        {
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
        }
    ).decode()
    logs = scrub_logs(logs)

    assert '"msg":"not injecting; on deny list"' in logs
    assert '"submitting telemetry metric"' not in logs
