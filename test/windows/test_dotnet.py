import pytest
import subprocess
import shutil
import os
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


def run_json(cmd: str, cwd: str, env: dict[str, str] = {}):
    stdout, stderr = run(cmd, cwd, env)
    beg = stdout.find("{")
    if beg == -1:
        raise ValueError(
            f"No JSON found in stdout.\nCommand: {cmd}\nStdout: {stdout}\nStderr: {stderr}"
        )
    json_str = stdout[beg:]
    return json.loads(json_str), stderr


@pytest.mark.windows
def test_dotnet_instrumentation_non_iis(with_dll, test_app_path, tmp_path):
    """
    Test that .NET instrumentation works for dotnet.exe processes.
    """
    cwd = test_app_path("dotnet/HelloWorld")

    dll_path = os.path.join(cwd, "bin", "Release", "net8.0", "HelloWorld.dll")

    if not os.path.exists(dll_path):
        pytest.fail(
            f"HelloWorld.dll not found at {dll_path}. Build the test app first with: dotnet build -c Release"
        )

    cmd = f'dotnet.exe "{dll_path}"'

    # test without dll injection
    out, err = run_json(cmd, cwd)
    assert not err
    assert out["datadog_tracer"] == "missing"
    assert "DD_TELEMETRY_FORWARDER_PATH" not in out

    # test with dll injection
    # default injection behavior for regular non-IIS .NET apps is DENY
    out, err = run_json(
        with_dll(cmd),
        cwd,
        env={
            "DD_INJECT_LOG_LEVEL": "info",
            "DD_INJECT_LOG_SINKS": "stderr",
        },
    )
    assert out["datadog_tracer"] == "missing"
    assert "DD_TELEMETRY_FORWARDER_PATH" not in out
    assert "Workload selection denied injection" in err


@pytest.mark.windows
def test_dotnet_instrumentation_iis(with_dll, test_app_path, tmp_path):
    """
    Test that .NET instrumentation works for IIS processes.
    """
    cwd = test_app_path("dotnet/HelloWorld")

    dll_path = os.path.join(cwd, "bin", "Release", "net8.0", "HelloWorld.dll")

    if not os.path.exists(dll_path):
        pytest.fail(
            f"HelloWorld.dll not found at {dll_path}. Build the test app first with: dotnet build -c Release"
        )

    # Create mock w3wp.exe by copying HelloWorld.exe
    build_dir = os.path.join(cwd, "bin", "Release", "net8.0")
    mock_w3wp = tmp_path / "w3wp.exe"
    shutil.copy(os.path.join(build_dir, "HelloWorld.exe"), mock_w3wp)
    shutil.copy(os.path.join(build_dir, "HelloWorld.dll"), tmp_path / "HelloWorld.dll")
    shutil.copy(
        os.path.join(build_dir, "HelloWorld.runtimeconfig.json"),
        tmp_path / "HelloWorld.runtimeconfig.json",
    )
    cmd = f'"{mock_w3wp}"'

    # test without dll injection
    out, err = run_json(cmd, str(tmp_path))
    assert not err
    assert out["datadog_tracer"] == "missing"
    assert "DD_TELEMETRY_FORWARDER_PATH" not in out

    # test with dll injection
    # default injection behavior for IIS .NET apps is ALLOW
    out, _ = run_json(with_dll(cmd), str(tmp_path))
    assert out["datadog_tracer"] == "loaded"
    assert "DD_TELEMETRY_FORWARDER_PATH" in out
    assert "telemetry_forwarder.exe" in out["DD_TELEMETRY_FORWARDER_PATH"]


@pytest.mark.windows
def test_dotnet_wls_app_pool_allow(with_dll, test_app_path, tmp_path, compile_policy):
    """
    Test that .NET instrumentation is skipped for SkipAppPool based on a workload selection policy.
    The policy is compiled during test execution.
    """
    # Compile the workload selection policy
    policy = {
        "policies": [
            {
                "description": "Skip SkipAppPool IIS application pool",
                "rules": {
                    "node_type": "EvaluatorNode",
                    "node": {
                        "description": "Match SkipAppPool",
                        "eval_type": "StrEvaluator",
                        "eval": {
                            "id": "IIS_APPLICATION_POOL",
                            "cmp": "CMP_EXACT",
                            "value": "SkipAppPool",
                        },
                    },
                },
                "actions": [
                    {
                        "action": "INJECT_DENY",
                        "description": "Skip injection for SkipAppPool",
                    }
                ],
            }
        ]
    }
    compile_policy(policy)

    cwd = test_app_path("dotnet/HelloWorld")

    dll_path = os.path.join(cwd, "bin", "Release", "net8.0", "HelloWorld.dll")

    if not os.path.exists(dll_path):
        pytest.fail(
            f"HelloWorld.dll not found at {dll_path}. Build the test app first with: dotnet build -c Release"
        )

    # Create mock w3wp.exe by copying HelloWorld.exe
    build_dir = os.path.join(cwd, "bin", "Release", "net8.0")
    mock_w3wp = tmp_path / "w3wp.exe"
    shutil.copy(os.path.join(build_dir, "HelloWorld.exe"), mock_w3wp)
    shutil.copy(os.path.join(build_dir, "HelloWorld.dll"), tmp_path / "HelloWorld.dll")
    shutil.copy(
        os.path.join(build_dir, "HelloWorld.runtimeconfig.json"),
        tmp_path / "HelloWorld.runtimeconfig.json",
    )

    # Instrumentation is blocked because of workload selection policy for SkipAppPool
    cmd = f'"{mock_w3wp}" -ap SkipAppPool'
    out, _ = run_json(with_dll(cmd), str(tmp_path))
    assert out["datadog_tracer"] == "missing"
    assert "DD_TELEMETRY_FORWARDER_PATH" not in out

    # Instrumentation is allowed because it is an IIS process, and there is no workload selection policy for AllowedAppPool
    cmd = f'"{mock_w3wp}" -ap AllowedAppPool'
    out, _ = run_json(with_dll(cmd), str(tmp_path))
    assert out["datadog_tracer"] == "loaded"
    assert "DD_TELEMETRY_FORWARDER_PATH" in out
    assert "telemetry_forwarder.exe" in out["DD_TELEMETRY_FORWARDER_PATH"]


@pytest.mark.windows
def test_dotnet_workload_selection_entrypoint_allow(
    with_dll, test_app_path, tmp_path, compile_policy
):
    """
    Test that .NET instrumentation is allowed for Allow.dll entrypoint based on a workload selection policy.
    The policy is compiled on the fly during test execution.
    """
    # Compile the workload selection policy
    policy = {
        "policies": [
            {
                "description": "allow .NET processes with entrypoint Allow.dll",
                "rules": {
                    "node_type": "EvaluatorNode",
                    "node": {
                        "description": "Match Allow.dll",
                        "eval_type": "StrEvaluator",
                        "eval": {
                            "id": "RUNTIME_ENTRY_POINT_FILE",
                            "cmp": "CMP_EXACT",
                            "value": "Allow.dll",
                        },
                    },
                },
                "actions": [
                    {
                        "action": "INJECT_ALLOW",
                        "description": "Allow injection for Allow.dll",
                    }
                ],
            }
        ]
    }
    compile_policy(policy)

    cwd = test_app_path("dotnet/HelloWorld")

    build_dir = os.path.join(cwd, "bin", "Release", "net8.0")
    dll_path = os.path.join(build_dir, "HelloWorld.dll")

    if not os.path.exists(dll_path):
        pytest.fail(
            f"HelloWorld.dll not found at {dll_path}. Build the test app first with: dotnet build -c Release"
        )

    # Copy HelloWorld.dll to Allow.dll so the entrypoint filename matches the policy
    allow_dll = tmp_path / "Allow.dll"
    shutil.copy(dll_path, allow_dll)
    shutil.copy(
        os.path.join(build_dir, "HelloWorld.runtimeconfig.json"),
        tmp_path / "Allow.runtimeconfig.json",
    )

    # Run with Allow.dll (should be instrumented because it matches the ALLOW policy)
    cmd = f'dotnet.exe "{allow_dll}"'
    out, _ = run_json(with_dll(cmd), str(tmp_path))
    assert out["datadog_tracer"] == "loaded"
    assert "DD_TELEMETRY_FORWARDER_PATH" in out
    assert "telemetry_forwarder.exe" in out["DD_TELEMETRY_FORWARDER_PATH"]
