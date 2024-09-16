import pytest

from .common import (
    parse_docker_base_image,
    oci_package_language,
    DATADOG_INSTALLER_UBUNTU,
)


def dotnet_image():
    return f"""
FROM mcr.microsoft.com/dotnet/sdk:8.0 AS build-env
WORKDIR /App
RUN dotnet new console --no-restore --output /App

RUN dotnet build /App

{DATADOG_INSTALLER_UBUNTU}
{oci_package_language("apm-library-dotnet-package", "latest")}
"""


def injetor_oci_dotnet_migration():
    return f"""
FROM mcr.microsoft.com/dotnet/sdk:8.0 AS build-env
WORKDIR /App
RUN dotnet new console --no-restore --output /App

RUN dotnet build /App

{DATADOG_INSTALLER_UBUNTU}
{oci_package_language("apm-library-dotnet-package", "latest")}
"""


@pytest.mark.parametrize(
    "library_dockerfile", [dotnet_image()], ids=parse_docker_base_image
)
def test_dotnet_injected(build_library_image, library_dockerfile):
    logs = build_library_image.run(
        [
            "bash",
            "-c",
            "/App/bin/Debug/net8.0/App && cat /var/log/datadog/dotnet/*",
        ]
    )
    assert b"Datadog.Trace.dll" in logs


@pytest.mark.parametrize(
    "library_dockerfile", [injetor_oci_dotnet_migration()], ids=parse_docker_base_image
)
def test_dotnet_oci_migration(build_library_image, library_dockerfile):
    logs = build_library_image.run(
        [
            "bash",
            "-c",
            "/App/bin/Debug/net8.0/App && cat /var/log/datadog/dotnet/*",
        ]
    )
    assert b"Datadog.Trace.dll" in logs
