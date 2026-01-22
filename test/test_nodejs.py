import pytest

from .common import (
    oci_package_language,
    parse_docker_base_image,
    DATADOG_INSTALLER_UBUNTU,
    get_registry,
)


def ubuntu_nodejs_image(ubuntu_version):
    return f"""
FROM {get_registry()}/ubuntu:{ubuntu_version}
RUN apt-get update && apt-get install -y curl nodejs
{DATADOG_INSTALLER_UBUNTU}
{oci_package_language("apm-library-js-package", "latest")}
"""


@pytest.mark.parametrize(
    "library_dockerfile", [ubuntu_nodejs_image("22.04")], ids=parse_docker_base_image
)
@pytest.mark.parametrize(
    "new_injection_mode",
    [True, False],
    ids=["new_injection_mode", "old_injection_mode"],
)
def test_library_injected(build_library_image, library_dockerfile, new_injection_mode):
    stdout, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            "node -v",
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
            "DD_NEW_INJECTION_MODE": "1" if new_injection_mode else "0",
        },
    )

    assert "injection duration" in stderr
    if new_injection_mode:
        assert "setting envs using new injection mode" in stderr
    else:
        assert "injection configs match!" in stderr
