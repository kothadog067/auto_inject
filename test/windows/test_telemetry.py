import os
import subprocess
import pytest


def run(cmd: str, cwd: str, env: dict[str, str] = None):
    merged_env = os.environ.copy()
    if env:
        merged_env.update(env)

    p = subprocess.run(
        cmd,
        shell=True,
        capture_output=True,
        cwd=cwd,
        text=True,
        env=merged_env,
    )
    return p.stdout, p.stderr


@pytest.mark.skip_on_x86
@pytest.mark.windows
def test_telemetry(
    mock_datadog_env, assert_apm_telemetry, testagent_port, test_app_path
):
    mock_dll, injector = mock_datadog_env
    cmd = f"{injector} {mock_dll} java HelloWorld"

    stdout, stderr = run(
        cmd,
        test_app_path("java"),
        env={
            "DD_TRACE_AGENT_PORT": testagent_port,
        },
    )

    assert "Datadog Tracer is available." in stdout

    assert_apm_telemetry([{"name": "inject.success", "type": "count"}])


@pytest.mark.skip_on_x86
@pytest.mark.windows
def test_telemetry_disabled(
    mock_datadog_env, assert_apm_no_telemetry, testagent_port, test_app_path
):
    mock_dll, injector = mock_datadog_env
    cmd = f"{injector} {mock_dll} java HelloWorld"

    stdout, stderr = run(
        cmd,
        test_app_path("java"),
        env={
            "DD_INJECT_LOG_SINKS": "stderr",
            "DD_INJECT_LOG_LEVEL": "debug",
            "DD_INSTRUMENTATION_TELEMETRY_ENABLED": "false",
            "DD_TRACE_AGENT_PORT": testagent_port,
        },
    )

    assert "Datadog Tracer is available." in stdout

    assert (
        "telemetry is disabled by environment variable DD_INSTRUMENTATION_TELEMETRY_ENABLED"
        in stderr
    )

    assert_apm_no_telemetry()
