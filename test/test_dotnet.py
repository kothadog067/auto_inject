import pytest

from .common import DATADOG_INSTALLER_UBUNTU
from .common import DEBIAN_ADD_DATADOG_REPOSITORY


def dotnet_image():
    return f"""
FROM mcr.microsoft.com/dotnet/sdk:8.0 AS build-env
WORKDIR /App
RUN dotnet new console --no-restore --output /App

RUN {DEBIAN_ADD_DATADOG_REPOSITORY}
RUN apt-get install -y datadog-apm-library-dotnet

RUN dotnet restore
RUN dotnet build /App
"""


def installer_dotnet_image():
    return f"""
FROM mcr.microsoft.com/dotnet/sdk:8.0 AS build-env
WORKDIR /App
RUN dotnet new console --no-restore --output /App

{DATADOG_INSTALLER_UBUNTU}
RUN datadog-installer install "oci://gcr.io/datadoghq/apm-library-dotnet-package@sha256:ca33afe7bf825be8af785d7258a444224636d3bad4003b9f0091aee9d02f1ee0"

RUN dotnet restore
RUN dotnet build /App
"""

def injetor_oci_dotnet_migration():
    return f"""
FROM mcr.microsoft.com/dotnet/sdk:8.0 AS build-env
WORKDIR /App
RUN dotnet new console --no-restore --output /App

{DATADOG_INSTALLER_UBUNTU}
RUN apt-get install -y datadog-apm-library-dotnet

RUN dotnet restore
RUN dotnet build /App
"""

@pytest.mark.parametrize("library_dockerfile", [dotnet_image()])
def test_dotnet_injected(build_library_image, library_dockerfile):
    logs = build_library_image.run(
        [
            "bash",
            "-c",
            "/App/bin/Debug/net8.0/App && cat /var/log/datadog/dotnet/*",
        ]
    )
    assert b"Datadog.Trace.dll" in logs


@pytest.mark.parametrize("library_dockerfile", [installer_dotnet_image()])
def test_dotnet_injected_installer(build_library_image, library_dockerfile):
    logs = build_library_image.run(
        [
            "bash",
            "-c",
            "/App/bin/Debug/net8.0/App && cat /var/log/datadog/dotnet/*",
        ]
    )
    assert b"Datadog.Trace.dll" in logs

@pytest.mark.parametrize("library_dockerfile", [injetor_oci_dotnet_migration()])
def test_dotnet_oci_migration(build_library_image, library_dockerfile):
    logs = build_library_image.run(
        [
            "bash",
            "-c",
            "/App/bin/Debug/net8.0/App && cat /var/log/datadog/dotnet/*",
        ]
    )
    assert b"Datadog.Trace.dll" in logs
