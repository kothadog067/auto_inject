import pytest
import os
import argparse
import shutil
import threading
import subprocess
from pathlib import Path
from http.server import HTTPServer

from .fake_agent import TestAgentStore, TestAgentHandler, SimpleTestAgentClient
from ..conftest_common import (  # noqa: F401
    available_port,
    testagent_port,
    test_agent,
    assert_apm_telemetry,
    assert_apm_no_telemetry,
)


def check_file_exists(arg):
    if not os.path.exists(arg):
        raise argparse.ArgumentTypeError(f"'{arg}' does not exist.")
    return arg


def check_dotnet_core_app(session):
    app_path = session.config.getoption("--apps-path")
    cwd = os.path.join(app_path, "dotnet", "HelloWorld")
    paths = (
        "bin/HelloWorld.dll",
        "bin/self-contained/HelloWorld.exe",
        "bin/single/HelloWorld.exe",
        "bin/single/self-contained/HelloWorld.exe",
    )
    for p in paths:
        bin = os.path.join(cwd, p)
        if not os.path.exists(bin):
            return f"Missing {bin} file."


def check_dotnet_framework_app(session):
    app_path = session.config.getoption("--apps-path")
    cwd = os.path.join(app_path, "dotnet", "HelloWorld-framework")
    exe_path = os.path.join(cwd, "bin", "Release", "HelloWorld-framework.exe")
    if not os.path.exists(exe_path):
        return f"HelloWorld-framework.exe not found at {exe_path}. Build the test app first with: msbuild /p:Configuration=Release /p:Platform=<x86|x64>"


def check_java_app(session):
    app_path = session.config.getoption("--apps-path")
    cwd = os.path.join(app_path, "java")
    helloworld_class = os.path.join(cwd, "HelloWorld.class")
    if not os.path.exists(helloworld_class):
        return f"HelloWorld.class not found at {helloworld_class}. Make sure the java test app is build with: javac HelloWorld"

    kafka_class = os.path.join(cwd, "kafka", "tools", "FakeClass.class")
    if not os.path.exists(kafka_class):
        return f"FakeClass.class not found at {kafka_class}. Make sure the java test app is build with: javac HelloWorld"


def pytest_sessionstart(session):
    for check in (check_dotnet_core_app, check_dotnet_framework_app, check_java_app):
        if error := check(session):
            pytest.exit(error)


def pytest_runtest_setup(item):
    if "skip_on_x86" in item.keywords:
        arch = item.config.getoption("--arch", default=None)
        if arch and arch.lower() in ["x86"]:
            pytest.skip("Test skipped on x86 architecture")


def pytest_addoption(parser):
    parser.addoption(
        "--dll-path",
        action="store",
        default=None,
        help="Path of DLL injector to test",
        type=check_file_exists,
        required=True,
    )

    parser.addoption(
        "--detour-injector",
        action="store",
        default=None,
        help="path of the Detour injector",
        type=check_file_exists,
        required=True,
    )

    parser.addoption(
        "--apps-path",
        action="store",
        default="C:\\apps",
        help="path of the test apps",
        required=False,
    )

    parser.addoption(
        "--arch",
        action="store",
        default=None,
        help="Target architecture (e.g., x86, x64, arm64). Tests specific to a particular architecture will be skipped when the target architecture is not the same.",
    )


def pytest_configure(config):
    config.addinivalue_line("markers", "smoke: make smoke tests")
    config.addinivalue_line(
        "markers", "windows: make test to run only on Windows environment"
    )
    config.addinivalue_line(
        "markers", "skip_on_x86: mark test to be skipped on x86 architectures"
    )


@pytest.fixture
def dll_path(request):
    return request.config.getoption("--dll-path")


@pytest.fixture
def injector(request):
    return request.config.getoption("--detour-injector")


@pytest.fixture(scope="session")
def with_dll(request, tmp_path_factory):
    dll, injector = mock_datadog_env(request, tmp_path_factory)

    def inject(cmd):
        return f"{injector} {dll} {cmd}"

    return inject


@pytest.fixture
def test_app_path(request):
    path = request.config.getoption("--apps-path")

    def get_app_path(app_name):
        return os.path.join(path, app_name)

    return get_app_path


def _symlink_package(packages_path, package_name):
    """
    Symlink a package into the mock packages directory if it exists.
    Returns True if symlinked, False if package not found.
    """
    source_path = rf"C:\ProgramData\Datadog\Installer\packages\{package_name}"
    if not os.path.isdir(source_path):
        return False

    dest_path = packages_path / package_name
    try:
        os.symlink(source_path, dest_path, target_is_directory=True)
    except OSError:
        # fallback to copying if symlinks aren't available
        shutil.copytree(source_path, dest_path)
    return True


def mock_datadog_env(request, tmp_path_factory):
    """
    Sets up a mock Datadog directory structure for injection tests.
    Runs once per test session and is shared across all tests.

    Symlink the DLL into <tmp_path>/Datadog/Installer/packages/datadog-apm-inject/stable/dll/ddinjector_x64.dll
    and the available packages into <tmp_path>/Datadog/Installer/packages/.
    """
    tmp_path = tmp_path_factory.mktemp("datadog_mock")
    dll_path = os.path.abspath(request.config.getoption("--dll-path"))
    injector = os.path.abspath(request.config.getoption("--detour-injector"))

    packages_path = tmp_path / "ProgramData" / "Datadog" / "Installer" / "packages"
    packages_path.mkdir(parents=True, exist_ok=True)

    inject_dll_path = packages_path / "datadog-apm-inject" / "stable" / "dll"
    inject_dll_path.mkdir(parents=True, exist_ok=True)

    # Symlink available packages
    _symlink_package(packages_path, "datadog-apm-library-java")
    _symlink_package(packages_path, "datadog-apm-library-dotnet")

    mock_dll = inject_dll_path / "ddinjector_x64.dll"
    shutil.copy(dll_path, mock_dll)

    # Copy requirements.bin into install_path()/requirements/{java,dotnet}/ so
    # WLS_LANGUAGE_REQUIREMENTS is loaded (path must match install_path() from DLL)
    datadog_root = tmp_path / "ProgramData" / "Datadog"
    repo_root = Path(__file__).resolve().parent.parent.parent
    for lang in ("java", "dotnet"):
        req_dir = datadog_root / "requirements" / lang
        req_dir.mkdir(parents=True, exist_ok=True)
        src_bin = repo_root / "src" / "requirements" / lang / "requirements.bin"
        if src_bin.exists():
            shutil.copy(src_bin, req_dir / "requirements.bin")

    return mock_dll, injector


@pytest.fixture(scope="session")
def _test_agent(testagent_port):  # noqa: F811
    """
    Run a test agent for the duration of the test session.

    On Windows, we use a simple HTTP server instead of Docker.
    The server listens on a TCP port and records all requests.

    A client is returned to interact with the test agent.
    """
    port = int(testagent_port)
    host = "127.0.0.1"

    # Create data storage
    agent_store = TestAgentStore()

    # Create handler with shared data
    TestAgentHandler.agent_store = agent_store

    # Create and start HTTP server
    server = HTTPServer((host, port), TestAgentHandler)
    server_thread = threading.Thread(target=server.serve_forever, daemon=True)
    server_thread.start()

    try:
        # Create client
        agent = SimpleTestAgentClient(host, port, agent_store)

        # Wait for the server to start
        agent.wait_to_start(num_tries=10, delay=0.1)

        yield agent
    finally:
        # Stop the server
        server.shutdown()
        server.server_close()


@pytest.fixture(scope="session")
def test_agent_ensure_uds(_test_agent):
    """Dummy fixture for Windows compatibility (no UDS check needed)."""
    pass


@pytest.fixture(scope="session")
def dd_compile_policy_tool():
    """
    Returns the path to dd-compile-policy.exe pre-installed in the Docker image.
    """
    exe_path = Path("C:/tools/dd-compile-policy.exe")
    if not exe_path.exists():
        raise FileNotFoundError(f"dd-compile-policy.exe not found at {exe_path}. ")
    return exe_path


@pytest.fixture(scope="function")
def compile_policy(dd_compile_policy_tool, tmp_path):
    """
    Fixture that compiles workload selection policies on-the-fly during tests.
    Automatically cleans up compiled policies after the test.

    Usage:
        def test_something(compile_policy):
            compile_policy({"policies": [...]})
    """
    compiled_policies = []

    def _compile(policy_dict, output_path=None):
        """Compile a workload selection policy from a dict."""
        import json

        output_path = Path(output_path or "C:/ProgramData/Datadog/user-wls-policy.bin")
        output_path.parent.mkdir(parents=True, exist_ok=True)

        # write the policy to a temporary file
        input_path = tmp_path / "policy.json"
        input_path.write_text(json.dumps(policy_dict, indent=2))

        # compile the policy
        result = subprocess.run(
            [
                str(dd_compile_policy_tool),
                "--input-file",
                str(input_path),
                "--output-file",
                str(output_path),
            ],
            capture_output=True,
            text=True,
        )

        if result.returncode != 0:
            raise RuntimeError(f"Policy compilation failed: {result.stderr}")

        compiled_policies.append(output_path)
        return output_path

    yield _compile

    # Cleanup compiled policies
    for policy_path in compiled_policies:
        policy_path.unlink(missing_ok=True)
