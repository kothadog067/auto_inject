import pytest
import subprocess


def pytest_addoption(parser):
    parser.addoption(
        "--dll-path",
        action="store",
        default=None,
        help="Path to windows DLL",
        required=True,
    )

    parser.addoption(
        "--injector", action="store", default=None, help="path of the injector"
    )


def pytest_configure(config):
    config.addinivalue_line("markers", "smoke: make smoke tests")
    config.addinivalue_line(
        "markers", "windows: make test to run only on Windows environment"
    )


@pytest.fixture
def dll_path(request):
    return request.config.getoption("--dll-path")


@pytest.fixture
def run_with_dll(request):
    dll = request.config.getoption("--dll-path")
    injector_path = request.config.getoption("--injector")

    def f(cmd):
        try:
            cp = subprocess.run(
                f"{injector_path} {dll} {cmd}",
                shell=True,
                check=True,
                capture_output=True,
            )
        except:
            return None, None
        return cp.stdout, cp.stderr

    return f
