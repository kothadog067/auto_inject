import pytest
import os
import argparse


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
