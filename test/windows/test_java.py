import pytest
import subprocess


def run(cmd: str, cwd: str):
    p = subprocess.run(cmd, shell=True, capture_output=True, cwd=cwd, text=True)
    return p.stdout, p.stderr


@pytest.mark.skip_on_x86
@pytest.mark.windows
def test_java(with_dll, test_app_path):
    cmd = "java HelloWorld"
    cwd = test_app_path("java")
    out, err = run(cmd, cwd)
    assert not err
    assert "Datadog Tracer is NOT available." in out

    out, err = run(with_dll(cmd), cwd)
    assert "Datadog Tracer is available." in out


@pytest.mark.skip_on_x86
@pytest.mark.windows
def test_java_workload_selection_entrypoint_skip(with_dll, test_app_path):
    cmd = "java kafka.tools.FakeClass"
    cwd = test_app_path("java")
    out, err = run(with_dll(cmd), cwd)
    assert "Datadog Tracer is NOT available." in out
