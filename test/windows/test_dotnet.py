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
@pytest.mark.parametrize(
    "dotnet_cmd",
    [
        "dotnet",
        "dotnet.exe",
        "dotnet exec",
    ],
)
def test_dotnet_instrumentation(with_dll, test_app_path, dotnet_cmd, compile_policy):
    """
    Test that .NET instrumentation works for dotnet.exe processes.
    """
    cwd = test_app_path("dotnet/HelloWorld")
    dll_path = os.path.join(cwd, "bin", "HelloWorld.dll")

    cmd = f'{dotnet_cmd} "{dll_path}"'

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

    # Compile the workload selection policy
    policy = {
        "policies": [
            {
                "description": "allow .NET processes with entrypoint HelloWorld.dll",
                "rules": {
                    "node_type": "EvaluatorNode",
                    "node": {
                        "description": "Match HelloWorld.dll",
                        "eval_type": "StrEvaluator",
                        "eval": {
                            "id": "RUNTIME_ENTRY_POINT_FILE",
                            "cmp": "CMP_EXACT",
                            "value": "HelloWorld.dll",
                        },
                    },
                },
                "actions": [
                    {
                        "action": "INJECT_ALLOW",
                        "description": "Allow injection for HelloWorld.dll",
                    }
                ],
            }
        ]
    }
    compile_policy(policy)

    # Run with HelloWorld.dll allowed (should be instrumented because it matches the ALLOW policy)
    out, _ = run_json(with_dll(cmd), cwd)
    assert out["datadog_tracer"] == "loaded"
    assert "DD_TELEMETRY_FORWARDER_PATH" in out
    assert "telemetry_forwarder.exe" in out["DD_TELEMETRY_FORWARDER_PATH"]


@pytest.mark.windows
@pytest.mark.parametrize(
    "param",
    [
        {
            "app": "dotnet/HelloWorld",
            "exe": os.path.join("bin", "HelloWorld.exe"),
        },
        {
            "app": "dotnet/HelloWorld",
            "exe": os.path.join("bin", "self-contained", "HelloWorld.exe"),
        },
        {
            "app": "dotnet/HelloWorld",
            "exe": os.path.join("bin", "single", "HelloWorld.exe"),
        },
        {
            "app": "dotnet/HelloWorld",
            "exe": os.path.join("bin", "single", "self-contained", "HelloWorld.exe"),
        },
        {
            "app": "dotnet/HelloWorld-framework",
            "exe": os.path.join("bin", "Release", "HelloWorld-framework.exe"),
        },
    ],
)
def test_dotnet_instrumentation_standalone(
    with_dll, test_app_path, compile_policy, param
):
    """
    Test that .NET instrumentation works standalone/bundled .NET apps.
    """
    cwd = test_app_path(param["app"])
    cmd = param["exe"]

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

    # Compile the workload selection policy
    policy = {
        "policies": [
            {
                "description": "allow .NET processes with entrypoint HelloWorld.exe",
                "rules": {
                    "node_type": "EvaluatorNode",
                    "node": {
                        "description": "Match HelloWorld.exe",
                        "eval_type": "StrEvaluator",
                        "eval": {
                            "id": "PROCESS_EXE",
                            "cmp": "CMP_EXACT",
                            "value": os.path.basename(cmd),
                        },
                    },
                },
                "actions": [
                    {
                        "action": "INJECT_ALLOW",
                        "description": "Allow injection for HelloWorld.exe",
                    }
                ],
            }
        ]
    }
    compile_policy(policy)

    # Run with HelloWorld.exe allowed (should be instrumented because it matches the ALLOW policy)
    out, _ = run_json(with_dll(cmd), cwd)
    assert out["datadog_tracer"] == "loaded"
    assert "DD_TELEMETRY_FORWARDER_PATH" in out
    assert "telemetry_forwarder.exe" in out["DD_TELEMETRY_FORWARDER_PATH"]


@pytest.mark.windows
def test_dotnet_instrumentation_iis(with_dll, test_app_path, tmp_path):
    """
    Test that .NET instrumentation works for IIS processes.
    """
    cwd = test_app_path("dotnet/HelloWorld")

    # Create mock w3wp.exe by copying HelloWorld.exe
    build_dir = os.path.join(cwd, "bin")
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
@pytest.mark.parametrize(
    "app_pool", [{"extra_arg": "-ap MyAppPool"}, {"env": {"APP_POOL_ID": "MyAppPool"}}]
)
def test_dotnet_instrumentation_iis_application_pool(
    with_dll, test_app_path, tmp_path, compile_policy, app_pool
):
    """
    Test that .NET instrumentation is skipped for SkipAppPool based on a workload selection policy.
    The policy is compiled during test execution.
    """
    cwd = test_app_path("dotnet/HelloWorld")

    # Create mock w3wp.exe by copying HelloWorld.exe
    build_dir = os.path.join(cwd, "bin")
    mock_w3wp = tmp_path / "w3wp.exe"
    shutil.copy(os.path.join(build_dir, "HelloWorld.exe"), mock_w3wp)
    shutil.copy(os.path.join(build_dir, "HelloWorld.dll"), tmp_path / "HelloWorld.dll")
    shutil.copy(
        os.path.join(build_dir, "HelloWorld.runtimeconfig.json"),
        tmp_path / "HelloWorld.runtimeconfig.json",
    )

    # Instrumentation is enabled by default for IIS
    env = app_pool.get("env", {})
    extra_arg = app_pool.get("extra_arg", "")

    cmd = f'"{mock_w3wp}" {extra_arg}'
    out, _ = run_json(with_dll(cmd), str(tmp_path), env)
    assert out["datadog_tracer"] == "loaded"
    assert "DD_TELEMETRY_FORWARDER_PATH" in out
    assert "telemetry_forwarder.exe" in out["DD_TELEMETRY_FORWARDER_PATH"]

    # Compile the workload selection policy
    policy = {
        "policies": [
            {
                "description": "Skip MyAppPool IIS application pool",
                "rules": {
                    "node_type": "EvaluatorNode",
                    "node": {
                        "description": "Match MyAppPool",
                        "eval_type": "StrEvaluator",
                        "eval": {
                            "id": "IIS_APPLICATION_POOL",
                            "cmp": "CMP_EXACT",
                            "value": "MyAppPool",
                        },
                    },
                },
                "actions": [
                    {
                        "action": "INJECT_DENY",
                        "description": "Skip injection for MyAppPool",
                    }
                ],
            }
        ]
    }
    compile_policy(policy)

    # Instrumentation is blocked because of workload selection policy for MyAppPool
    out, _ = run_json(with_dll(cmd), str(tmp_path), env)
    assert out["datadog_tracer"] == "missing"
    assert "DD_TELEMETRY_FORWARDER_PATH" not in out
