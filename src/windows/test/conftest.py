import pytest
import subprocess
import os
from .docker import docker_build, docker_run, DockerImage

TEST_ROOT = os.path.dirname(os.path.realpath(__file__))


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


class _DockerImage:
    def __init__(self, i):
        self.image = i

    def run(self, *args, **kwargs):
        detach = kwargs.get("detach", False)
        if not detach:
            out, err = self.image.run(*args, **kwargs)
            if isinstance(out, bytes):
                out = out.decode()
            if isinstance(err, bytes):
                err = err.decode()
            return out, err
        return self.image.run(*args, **kwargs)


@pytest.fixture
def dll_path(request):
    dd_dir = request.config.getoption("--dll-path")
    return os.path.join(dd_dir, 'bin', 'dd-inject.dll')


@pytest.fixture
def ctx(request):
    #img = docker_build(tag = "win-it", dockerfile = os.path.join(TEST_ROOT, "Dockerfile"), context = TEST_ROOT)
    dll = request.config.getoption("--dll-path")

    volumes = [f"{dll}:C:\\datadog"]
    img = DockerImage(image="win-it", default_detach=False, default_volumes=volumes)
    return _DockerImage(img)
