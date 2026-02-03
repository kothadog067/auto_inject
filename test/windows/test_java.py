import pytest
import subprocess
import json


def run(cmd: str, cwd: str):
    p = subprocess.run(cmd, shell=True, capture_output=True, cwd=cwd, text=True)
    return p.stdout, p.stderr


def run_json(cmd: str, cwd: str):
    stdout, stderr = run(cmd, cwd)
    beg = stdout.find("{")
    json_str = stdout[beg:]
    return json.loads(json_str), stderr


@pytest.mark.windows
def test_java(with_dll, test_app_path):
    cmd = "java HelloWorld"
    cwd = test_app_path("java")

    out, err = run_json(cmd, cwd)

    assert not err
    assert out["datadog_tracer"] == "missing"
    assert "DD_TELEMETRY_FORWARDER_PATH" not in out

    out, _ = run_json(with_dll(cmd), cwd)
    assert out["datadog_tracer"] == "loaded"
    assert "DD_TELEMETRY_FORWARDER_PATH" in out
    assert "telemetry_forwarder.exe" in out["DD_TELEMETRY_FORWARDER_PATH"]


@pytest.mark.windows
def test_java_workload_selection_entrypoint_skip(with_dll, test_app_path):
    cmd = "java kafka.tools.FakeClass"
    cwd = test_app_path("java")

    out, _ = run(with_dll(cmd), cwd)

    assert "Datadog Tracer is NOT available." in out
