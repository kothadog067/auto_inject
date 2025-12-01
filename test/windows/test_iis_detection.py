import pytest
import subprocess
import shutil
import os


def run(cmd: str, cwd: str):
    env = os.environ.copy()
    env["DD_INJECT_LOG_LEVEL"] = "debug"
    env["DD_INJECT_LOG_SINKS"] = "stdout"
    p = subprocess.run(
        cmd, shell=True, capture_output=True, cwd=cwd, text=True, env=env
    )
    return p.stdout, p.stderr


@pytest.mark.windows
@pytest.mark.skip_on_x86
@pytest.mark.parametrize(
    "exe_name,expected_msg",
    [
        ("dotnet.exe", "Not running in IIS, skipping .NET instrumentation"),
        ("MyApp.exe", "Not running in IIS, skipping .NET instrumentation"),
        ("w3wp.exe", "Instrumenting .NET"),
        ("iisexpress.exe", "Instrumenting .NET"),
        ("W3WP.EXE", "Instrumenting .NET"),
        ("java.exe", "Not running in IIS, skipping .NET instrumentation"),
    ],
)
def test_dotnet_iis_detection(with_dll, tmp_path, exe_name, expected_msg):
    """Test that .NET instrumentation only happens in IIS processes"""
    # Create a fake executable
    exe_path = tmp_path / exe_name
    shutil.copy("C:\\Windows\\System32\\cmd.exe", exe_path)

    # Run with DLL injection
    cmd = f'"{str(exe_path)}" /c echo Test'
    out, err = run(with_dll(cmd), os.getcwd())

    assert expected_msg in out
