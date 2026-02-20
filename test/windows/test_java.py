import os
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


@pytest.mark.windows
def test_tomcat_service_exe(with_dll, test_app_path):
    """Test that tomcat9.exe (Tomcat Windows service) triggers Java injection."""
    cwd = test_app_path("java")
    classpath = os.path.abspath(cwd)
    service_name = "DDInjectTomcatTest"

    try:
        # Install the test service using tomcat9.exe
        install_cmd = (
            f"tomcat9.exe //IS//{service_name} "
            f"--Jvm auto "
            f'--Classpath "{classpath}" '
            f"--StartMode Java --StartClass HelloWorld "
            f"--StopMode Java --StopClass HelloWorld"
        )
        subprocess.run(install_cmd, shell=True, capture_output=True)

        # Run tomcat9.exe with //TS (test service mode)
        cmd = f"tomcat9.exe //TS//{service_name}"
        out, _ = run_json(with_dll(cmd), cwd)
        assert out["datadog_tracer"] == "loaded"
        assert "DD_TELEMETRY_FORWARDER_PATH" in out
    finally:
        # Cleanup: delete the service
        delete_cmd = f"tomcat9.exe //DS//{service_name}"
        subprocess.run(delete_cmd, shell=True, capture_output=True)


@pytest.mark.windows
@pytest.mark.skip_on_x86  # Procrun download provides only amd64 binaries
def test_procrun_service_exe(with_dll, test_app_path):
    """Test that prunsrv.exe (Apache Commons Daemon) triggers Java injection."""
    cwd = test_app_path("java")
    classpath = os.path.abspath(cwd)
    service_name = "DDInjectProcrunTest"

    try:
        # Install the test service using prunsrv.exe
        install_cmd = (
            f"prunsrv.exe //IS//{service_name} "
            f"--Jvm auto "
            f'--Classpath "{classpath}" '
            f"--StartMode Java --StartClass HelloWorld "
            f"--StopMode Java --StopClass HelloWorld"
        )
        subprocess.run(install_cmd, shell=True, capture_output=True)

        # Run prunsrv.exe with //TS (test service mode)
        cmd = f"prunsrv.exe //TS//{service_name}"
        out, _ = run_json(with_dll(cmd), cwd)
        assert out["datadog_tracer"] == "loaded"
        assert "DD_TELEMETRY_FORWARDER_PATH" in out
    finally:
        # Cleanup: delete the service
        delete_cmd = f"prunsrv.exe //DS//{service_name}"
        subprocess.run(delete_cmd, shell=True, capture_output=True)
