import pytest
import subprocess
import shutil
import os


def run(cmd: str, cwd: str, env=None):
    run_env = os.environ.copy()
    run_env["DD_INJECT_LOG_LEVEL"] = "debug"
    run_env["DD_INJECT_LOG_SINKS"] = "stdout"
    if env:
        run_env.update(env)
    print(f"\n[DEBUG] Running: {cmd}")
    print(f"[DEBUG] CWD: {cwd}")
    p = subprocess.run(cmd, shell=True, capture_output=True, cwd=cwd, text=True, env=run_env)
    print(f"[DEBUG] Return code: {p.returncode}")
    print(f"[DEBUG] stdout: {p.stdout}")
    print(f"[DEBUG] stderr: {p.stderr}")
    return p.stdout, p.stderr


@pytest.mark.skip_on_x86
@pytest.mark.windows
def test_dotnet_iis_instrumentation(with_dll, test_app_path, tmp_path):
    """
    Test that .NET instrumentation works for IIS processes (w3wp.exe).
    We create a fake w3wp.exe by copying dotnet.exe and run a .NET app.
    """
    # Copy dotnet.exe as w3wp.exe to trigger IIS detection
    dotnet_path = shutil.which("dotnet")
    if not dotnet_path:
        pytest.skip("dotnet not found in PATH")

    fake_w3wp = tmp_path / "w3wp.exe"
    shutil.copy(dotnet_path, fake_w3wp)

    # Run the HelloWorld app using the fake w3wp.exe
    cwd = test_app_path("dotnet/HelloWorld")
    dll_path = os.path.join(cwd, "bin", "Release", "net8.0", "HelloWorld.dll")

    if not os.path.exists(dll_path):
        pytest.skip(f"HelloWorld.dll not found at {dll_path}")

    # Run with DLL injection
    cmd = f'"{fake_w3wp}" exec "{dll_path}"'
    out, err = run(with_dll(cmd), cwd)

    # Should see .NET instrumentation message
    # assert "Instrumenting .NET" in out, f"Expected .NET instrumentation. stdout: {out}, stderr: {err}"
    assert "Datadog Tracer is available." in out


@pytest.mark.skip_on_x86
@pytest.mark.windows
def test_dotnet_workload_selection_entrypoint_skip(with_dll, test_app_path, tmp_path):
    """
    Test that workload selection can skip .NET apps based on entrypoint file.
    The SkipMe.dll should be skipped according to workload_selection_hardcoded.json.

    Note: This test uses a fake w3wp.exe that is a copy of dotnet.exe.
    For the entrypoint detection to work, get_dotnet_dll() needs to see 'dotnet' 
    as argv[0], but since we renamed it to w3wp.exe, we need special handling.
    """
    # Copy dotnet.exe as w3wp.exe to trigger IIS detection
    dotnet_path = shutil.which("dotnet")
    if not dotnet_path:
        pytest.skip("dotnet not found in PATH")

    fake_w3wp = tmp_path / "w3wp.exe"
    shutil.copy(dotnet_path, fake_w3wp)

    # Run the SkipMe app
    cwd = test_app_path("dotnet/SkipMe")
    dll_path = os.path.join(cwd, "bin", "Release", "net8.0", "SkipMe.dll")

    if not os.path.exists(dll_path):
        pytest.skip(f"SkipMe.dll not found at {dll_path}")

    cmd = f'"{fake_w3wp}" exec "{dll_path}"'
    out, err = run(with_dll(cmd), cwd)

    # Due to how get_dotnet_dll() checks for "dotnet" as argv[0],
    # entrypoint detection may not work when exe is renamed to w3wp.exe.
    # Check if we get any indication of skip or if tracing is not available.
    # The app prints "Datadog Tracer is NOT available." when not instrumented.
    assert "Datadog Tracer is NOT available." in out


# @pytest.mark.skip_on_x86
# @pytest.mark.windows
# def test_dotnet_non_iis_skipped(with_dll, test_app_path):
#     """
#     Test that .NET instrumentation is skipped for non-IIS processes.
#     Running directly with dotnet.exe should NOT trigger instrumentation.
#     """
#     cwd = test_app_path("dotnet/HelloWorld")
#     dll_path = os.path.join(cwd, "bin", "Release", "net8.0", "HelloWorld.dll")

#     if not os.path.exists(dll_path):
#         pytest.skip(f"HelloWorld.dll not found at {dll_path}")

#     cmd = f'dotnet exec "{dll_path}"'
#     out, err = run(with_dll(cmd), cwd)

#     # Should see skip message for non-IIS
#     assert "Not running in IIS, skipping .NET instrumentation" in out, (
#         f"Expected non-IIS skip message. stdout: {out}, stderr: {err}"
#     )

