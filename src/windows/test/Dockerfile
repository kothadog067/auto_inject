FROM mcr.microsoft.com/windows/servercore:ltsc2025

SHELL ["powershell", "-Command", "$ErrorActionPreference = 'Stop'; $ProgressPreference = 'SilentlyContinue';"]

RUN Start-Process -Wait -PassThru msiexec -ArgumentList '/qn /i "https://windows-agent.datadoghq.com/datadog-agent-7-latest.amd64.msi" SITE="datadoghq.eu"'; \
    [Environment]::SetEnvironmentVariable('Path', $env:Path + ';C:\\Program Files\\Datadog\\Datadog Agent\\bin', [EnvironmentVariableTarget]::Machine)

RUN irm get.scoop.sh -outfile 'install.ps1'; \
    .\install.ps1 -RunAsAdmin

RUN scoop install git dotnet-sdk 

RUN scoop bucket add java; \
    scoop install java/openjdk

COPY apps apps

# Build sample apps
RUN cd C:\\apps\\java; javac HelloWorld.java
RUN cd C:\\apps\\dotnet; dotnet build

# Install ddog packages
RUN & datadog-installer install "oci://install.datadoghq.com/apm-library-dotnet-package:latest"

ENTRYPOINT powershell
