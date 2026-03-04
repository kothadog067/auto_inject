import os
import pytest
import subprocess
from pathlib import Path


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


def requirements_bin_exists(lang: str) -> bool:
    repo_root = Path(__file__).resolve().parent.parent.parent
    return (repo_root / "src" / "requirements" / lang / "requirements.bin").is_file()


@pytest.mark.windows
def test_dotnet_build_denied_by_requirements(with_dll, tmp_path):
    """dotnet build should be denied by WLS language requirements (deny rule dotnet_build)."""
    cmd = with_dll("dotnet build")
    _, err = run(
        cmd,
        tmp_path,
        env={"DD_INJECT_LOG_LEVEL": "debug", "DD_INJECT_LOG_SINKS": "stderr"},
    )
    assert "Workload selection denied injection" in err


@pytest.mark.windows
def test_dotnet_restore_denied_by_requirements(with_dll, tmp_path):
    """dotnet restore should be denied by WLS language requirements (deny rule dotnet_restore)."""
    cmd = with_dll("dotnet restore")
    _, err = run(
        cmd,
        tmp_path,
        env={"DD_INJECT_LOG_LEVEL": "debug", "DD_INJECT_LOG_SINKS": "stderr"},
    )
    assert "Workload selection denied injection" in err


@pytest.mark.windows
def test_java_app_not_denied_by_requirements(with_dll, test_app_path):
    """Running a normal Java app (HelloWorld) should not be denied by requirements."""
    cwd = test_app_path("java")
    cmd = with_dll("java HelloWorld")
    _, err = run(
        cmd,
        cwd,
        env={"DD_INJECT_LOG_LEVEL": "debug", "DD_INJECT_LOG_SINKS": "stderr"},
    )
    assert "Workload selection denied injection" not in err
