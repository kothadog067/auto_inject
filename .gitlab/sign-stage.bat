echo.
echo ===== Generating KMS Manifests =====

REM Change to the project root directory
cd c:\mnt || exit /b 1

REM Install uv if not already available
where uv >nul 2>&1 || (
    powershell -ExecutionPolicy ByPass -c "irm https://astral.sh/uv/install.ps1 | iex"
    set PATH=%USERPROFILE%\.local\bin;%PATH%
)

REM Install required Python packages (from project root pyproject.toml)
uv sync || exit /b 2

REM Change to the windows-signature tools directory
cd c:\mnt\tools\windows-signature || exit /b 1

REM Create signed artifacts directory structure
if not exist "c:\mnt\dist-signed-x64\bin" mkdir "c:\mnt\dist-signed-x64\bin"
if not exist "c:\mnt\dist-signed-x86\bin" mkdir "c:\mnt\dist-signed-x86\bin"

REM Copy DLLs
echo Copying DLLs...
copy "c:\mnt\dist-x64\bin\ddinjector_x64.dll" "c:\mnt\dist-signed-x64\bin\" || exit /b 3
copy "c:\mnt\dist-x86\bin\ddinjector_x86.dll" "c:\mnt\dist-signed-x86\bin\" || exit /b 4

REM Copy Telemetry Forwarder
echo Copying Telemetry Forwarder...
copy "c:\mnt\telemetry_forwarder.exe" "c:\mnt\dist-signed-x64\bin\" || exit /b 9

REM Sign DLLs
echo.
echo ===== Signing DLLs with dd-wcs =====
echo Signing ddinjector_x64.dll...
dd-wcs sign --replace-signature "c:\mnt\dist-signed-x64\bin\ddinjector_x64.dll" || exit /b 5
echo Signing ddinjector_x86.dll...
dd-wcs sign --replace-signature "c:\mnt\dist-signed-x86\bin\ddinjector_x86.dll" || exit /b 6
echo Signing telemetry_forwarder.exe...
dd-wcs sign --replace-signature "c:\mnt\dist-signed-x64\bin\telemetry_forwarder.exe" || exit /b 10

REM Generate manifests
echo.
echo Generating manifest for ddinjector_x64.dll...
cd c:\mnt && uv run python tools\windows-signature\generate_manifest.py "c:\mnt\dist-signed-x64\bin\ddinjector_x64.dll" "c:\mnt\dist-signed-x64\bin\manifest_64.bin" || exit /b 7

echo Generating manifest for ddinjector_x86.dll...
cd c:\mnt && uv run python tools\windows-signature\generate_manifest.py "c:\mnt\dist-signed-x86\bin\ddinjector_x86.dll" "c:\mnt\dist-signed-x86\bin\manifest_32.bin" || exit /b 8


REM Verify manifests were created
echo.
echo ===== Verification =====
if exist "c:\mnt\dist-signed-x64\bin\manifest_64.bin" (
    echo Manifest x64 size:
    for %%A in ("c:\mnt\dist-signed-x64\bin\manifest_64.bin") do echo %%~zA bytes
)
if exist "c:\mnt\dist-signed-x86\bin\manifest_32.bin" (
    echo Manifest x86 size:
    for %%A in ("c:\mnt\dist-signed-x86\bin\manifest_32.bin") do echo %%~zA bytes
)

echo.
echo Signing stage completed successfully
