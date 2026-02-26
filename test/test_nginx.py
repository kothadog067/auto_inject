import re
import pytest

from .common import DATADOG_INSTALLER_UBUNTU, get_registry


def oci_nginx_package():
    # TODO: Update when moved to official Datadog registry
    return """
RUN datadog-installer install oci://ghcr.io/pawelchcki/datadog-nginx-ssi:1.11.0
"""


# TODO: Update when OCI package contains more nginx versions
NGINX_VERSION = "1.29.4"


def nginx_ubuntu():
    return f"""
FROM {get_registry()}/ubuntu:24.04
RUN apt-get update && apt-get install -y curl gnupg2 ca-certificates lsb-release ubuntu-keyring
RUN curl https://nginx.org/keys/nginx_signing.key | gpg --dearmor > /usr/share/keyrings/nginx-archive-keyring.gpg
RUN echo "deb [signed-by=/usr/share/keyrings/nginx-archive-keyring.gpg] http://nginx.org/packages/mainline/ubuntu $(lsb_release -cs) nginx" > /etc/apt/sources.list.d/nginx.list
RUN apt-get update && apt-get install -y nginx={NGINX_VERSION}-1~noble

{DATADOG_INSTALLER_UBUNTU}
{oci_nginx_package()}
"""


@pytest.mark.parametrize("library_dockerfile", [nginx_ubuntu()], ids=["Ubuntu 24.04"])
@pytest.mark.parametrize(
    "new_injection_mode",
    [True, False],
    ids=["new_injection_mode", "old_injection_mode"],
)
def test_nginx_detected(
    build_library_image,
    library_dockerfile,
    assert_apm_telemetry,
    new_injection_mode,
):
    """Test nginx detection and version extraction."""
    stdout, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            "LD_PRELOAD=/opt/datadog/apm/inject/launcher.preload.so "
            "DD_APM_INSTRUMENTATION_DEBUG=true "
            "nginx -v",
        ],
        env={"DD_NEW_INJECTION_MODE": "1" if new_injection_mode else "0"},
    )

    assert "detected language: 'nginx'" in stderr
    assert "detected language version:" in stderr


@pytest.mark.parametrize("library_dockerfile", [nginx_ubuntu()], ids=["Ubuntu 24.04"])
def test_nginx_module_injection(
    build_library_image,
    library_dockerfile,
    assert_apm_telemetry,
):
    """Test nginx module loading via load_module directive."""
    stdout, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            "LD_PRELOAD=/opt/datadog/apm/inject/launcher.preload.so "
            "DD_APM_INSTRUMENTATION_DEBUG=true "
            "timeout 2 nginx -g 'daemon off;' || true",
        ],
        env={"DD_NEW_INJECTION_MODE": "1"},
    )

    assert "detected language: 'nginx'" in stderr
    assert f"detected language version: '{NGINX_VERSION}'" in stderr
    assert "re-exec required" in stderr
    assert (
        f"load_module /opt/datadog-packages/datadog-nginx-ssi/1.11.0/nginx/{NGINX_VERSION}/ngx_http_datadog_module.so"
        in stderr
    )


# Smoke tests - not run by default (use: pytest -m container_smoke)
NGINX_SMOKE_IMAGES = [
    ("nginx:latest", r"\d+\.\d+\.\d+"),
    ("nginx:alpine", r"\d+\.\d+\.\d+"),
    ("nginx:1.24", r"1\.24\.\d+"),
    ("nginx:1.25-alpine", r"1\.25\.\d+"),
]


@pytest.mark.container_smoke
@pytest.mark.parametrize(
    "library_dockerfile,expected_version_pattern",
    [(f"FROM {get_registry()}/{img[0]}\n", img[1]) for img in NGINX_SMOKE_IMAGES],
    ids=[img[0] for img in NGINX_SMOKE_IMAGES],
)
def test_nginx_version_detection_smoke(
    build_library_image,
    library_dockerfile,
    expected_version_pattern,
):
    """Smoke test: verify nginx version detection across base images."""
    stdout, stderr = build_library_image.run(
        [
            "sh",
            "-c",
            "LD_PRELOAD=/opt/datadog/apm/inject/launcher.preload.so "
            "DD_APM_INSTRUMENTATION_DEBUG=true "
            "nginx -v 2>&1",
        ],
    )

    combined = stdout + "\n" + stderr
    assert "detected language: 'nginx'" in combined
    assert re.search(
        f"detected language version: '{expected_version_pattern}'", combined
    )
