import pytest
import os
import argparse
import threading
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


@pytest.fixture
def with_dll(request):
    dll = request.config.getoption("--dll-path")
    injector = request.config.getoption("--detour-injector")

    def inject(cmd):
        return f"{injector} {dll} {cmd}"

    return inject


@pytest.fixture
def test_app_path(request):
    path = request.config.getoption("--apps-path")

    def get_app_path(app_name):
        return os.path.join(path, app_name)

    return get_app_path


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
