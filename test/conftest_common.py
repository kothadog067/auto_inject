"""
Common pytest fixtures shared between Linux and Windows test suites.
"""

import socket
import pytest

from .telemetry_helpers import (
    create_apm_telemetry_validator,
    create_apm_no_telemetry_validator,
)


@pytest.fixture(scope="session")
def available_port() -> str:
    """Get an available port from the OS."""
    s = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    s.bind(("", 0))  # Bind to a free port provided by the host.
    port = s.getsockname()[1]  # Get the port number assigned.
    s.close()  # Release the socket.
    return str(port)


@pytest.fixture(scope="session")
def testagent_port(available_port):
    """Port for the test agent."""
    return available_port


@pytest.fixture(scope="function")
def test_agent(_test_agent, test_agent_ensure_uds):
    """
    We run the test agent once for the entirety of the test suite. So in order to not have conflicts between test cases
    the test agent state is cleared between runs.
    """
    _test_agent.clear()
    yield _test_agent
    _test_agent.clear()


@pytest.fixture(scope="function")
def assert_apm_telemetry(test_agent):
    """Validates APM telemetry metrics using shared validator."""
    yield create_apm_telemetry_validator(test_agent)


@pytest.fixture(scope="function")
def assert_apm_no_telemetry(test_agent):
    """Validates that no APM telemetry was sent using shared validator."""
    yield create_apm_no_telemetry_validator(test_agent)
