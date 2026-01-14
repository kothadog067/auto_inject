import os
import subprocess
import pytest
import json


def run(cmd: str, cwd: str, env: dict[str, str] = {}):
    merged_env = os.environ.copy() | env

    p = subprocess.run(
        cmd,
        shell=True,
        capture_output=True,
        cwd=cwd,
        text=True,
        env=merged_env,
    )
    return p.stdout, p.stderr


def read_json(stdout: str):
    beg = stdout.find("{")
    json_str = stdout[beg:]
    return json.loads(json_str)


@pytest.mark.windows
def test_telemetry(with_dll, assert_apm_telemetry, testagent_port, test_app_path):
    stdout, _ = run(
        with_dll("java HelloWorld"),
        test_app_path("java"),
        env={
            "DD_TRACE_AGENT_PORT": testagent_port,
        },
    )

    j = read_json(stdout)
    assert j["datadog_tracer"] == "loaded"

    assert_apm_telemetry([{"name": "inject.success", "type": "count"}])


@pytest.mark.windows
def test_telemetry_disabled(
    with_dll, assert_apm_no_telemetry, testagent_port, test_app_path
):
    stdout, stderr = run(
        with_dll("java HelloWorld"),
        test_app_path("java"),
        env={
            "DD_INJECT_LOG_SINKS": "stderr",
            "DD_INJECT_LOG_LEVEL": "debug",
            "DD_INSTRUMENTATION_TELEMETRY_ENABLED": "false",
            "DD_TRACE_AGENT_PORT": testagent_port,
        },
    )

    j = read_json(stdout)
    assert j["datadog_tracer"] == "loaded"

    assert (
        "telemetry is disabled by environment variable DD_INSTRUMENTATION_TELEMETRY_ENABLED"
        in stderr
    )

    assert_apm_no_telemetry()
