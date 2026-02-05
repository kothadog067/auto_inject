"""Tests for the ssi-starter binary.

Builds a minimal Docker image containing the ssi-starter binary and exercises
its commands to verify correct output and behavior.
"""

import pytest

from .docker import docker_build


@pytest.fixture(scope="session")
def ssi_starter_image(tmp_path_factory, build_inject):
    """Build a minimal Docker image with the ssi-starter binary."""
    dockerfile = f"""FROM {build_inject.image} AS builder
FROM registry.ddbuild.io/images/mirror/ubuntu:24.04
COPY --from=builder /auto_inject/preload_go/bin/ssi-starter /usr/local/bin/ssi-starter
"""
    dockerfile_path = tmp_path_factory.mktemp("ssi-starter") / "Dockerfile"
    dockerfile_path.write_text(dockerfile)

    image = docker_build(
        "ssi-starter-test",
        dockerfile_path,
        ".",
        default_volumes=[],
        default_detach=False,
    )

    class _Image:
        def run(self, cmd, **kwargs):
            out, err = image.run(cmd, **kwargs)
            return (
                out.decode() if isinstance(out, bytes) else out,
                err.decode() if isinstance(err, bytes) else err,
            )

    return _Image()


def test_install_already_installed(ssi_starter_image):
    """ssi-starter install succeeds (idempotent) when the launcher is already in ld.so.preload."""
    stdout, _ = ssi_starter_image.run(
        [
            "bash",
            "-c",
            "echo '/opt/datadog-packages/datadog-apm-inject/stable/inject/launcher.preload.so'"
            " > /etc/ld.so.preload && /usr/local/bin/ssi-starter install",
        ]
    )
    assert "Successfully installed" in stdout


def test_uninstall_no_preload_file(ssi_starter_image):
    """ssi-starter uninstall succeeds (idempotent) when /etc/ld.so.preload does not exist."""
    stdout, _ = ssi_starter_image.run(
        [
            "bash",
            "-c",
            "rm -f /etc/ld.so.preload && /usr/local/bin/ssi-starter uninstall",
        ]
    )
    assert "Successfully removed" in stdout


def test_uninstall_not_installed(ssi_starter_image):
    """ssi-starter uninstall succeeds (idempotent) when no known path is in ld.so.preload."""
    stdout, _ = ssi_starter_image.run(
        [
            "bash",
            "-c",
            "echo '/some/other/lib.so' > /etc/ld.so.preload && /usr/local/bin/ssi-starter uninstall",
        ]
    )
    assert "Successfully removed" in stdout
