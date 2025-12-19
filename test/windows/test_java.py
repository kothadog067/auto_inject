import pytest
import subprocess
import os


def run(cmd: str, cwd: str):
    env = os.environ.copy()
    env["DD_INJECT_LOG_LEVEL"] = "debug"
    env["DD_INJECT_LOG_SINKS"] = "stdout"
    p = subprocess.run(
        cmd, shell=True, capture_output=True, cwd=cwd, text=True, env=env
    )
    return p.stdout, p.stderr


@pytest.mark.skip_on_x86
@pytest.mark.windows
def test_java(mock_datadog_env, test_app_path):
    mock_dll, injector = mock_datadog_env
    cmd = "java HelloWorld"
    cwd = test_app_path("java")

    out, err = run(cmd, cwd)
    assert not err
    assert "Datadog Tracer is NOT available." in out

    inject_cmd = f"{injector} {mock_dll} {cmd}"
    out, err = run(inject_cmd, cwd)

    assert "Datadog Tracer is available." in out


@pytest.mark.skip_on_x86
@pytest.mark.windows
def test_java_workload_selection_entrypoint_skip(mock_datadog_env, test_app_path):
    mock_dll, injector = mock_datadog_env
    cmd = "java kafka.tools.FakeClass"
    cwd = test_app_path("java")

    inject_cmd = f"{injector} {mock_dll} {cmd}"
    out, err = run(inject_cmd, cwd)

    assert "Datadog Tracer is NOT available." in out
