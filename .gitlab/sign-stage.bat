echo.
echo ===== Generating KMS Manifests =====

REM Change to the windows-signature tools directory
cd c:\mnt\tools\windows-signature || exit /b 1

REM Install required Python packages (in case they're not available in dd-wcs container)
python -m pip install -r requirements.txt || exit /b 1

REM Create signed artifacts directory structure and copy signed files
mkdir c:\mnt\dist-signed-x64\bin 2>nul
mkdir c:\mnt\dist-signed-x86\bin 2>nul

copy "c:\mnt\dist-x64\bin\ddinjector_x64.dll" "c:\mnt\dist-signed-x64\bin\" || exit /b 6
copy "c:\mnt\dist-x86\bin\ddinjector_x86.dll" "c:\mnt\dist-signed-x86\bin\" || exit /b 8

REM Generate manifest for 64-bit DLL in dist-signed directory
if exist "c:\mnt\dist-signed-x64\bin\ddinjector_x64.dll" (
    python generate_manifest.py "c:\mnt\dist-signed-x64\bin\ddinjector_x64.dll" "c:\mnt\dist-signed-x64\bin\ddinjector_x64.dll.manifest" || exit /b 2
    echo Generated manifest for ddinjector_x64.dll
) else (
    echo WARNING: ddinjector_x64.dll not found at c:\mnt\dist-signed-x64\bin\
)

REM Generate manifest for 32-bit DLL in dist-signed directory
if exist "c:\mnt\dist-signed-x86\bin\ddinjector_x86.dll" (
    python generate_manifest.py "c:\mnt\dist-signed-x86\bin\ddinjector_x86.dll" "c:\mnt\dist-signed-x86\bin\ddinjector_x86.dll.manifest" || exit /b 4
    echo Generated manifest for ddinjector_x86.dll
) else (
    echo WARNING: ddinjector_x86.dll not found at c:\mnt\dist-signed-x86\bin\
)


REM Verify manifests were created
echo.
echo ===== Verification =====
if exist "c:\mnt\dist-signed-x64\bin\ddinjector_x64.dll.manifest" (
    echo Manifest x64 size:
    for %%A in ("c:\mnt\dist-signed-x64\bin\ddinjector_x64.dll.manifest") do echo %%~zA bytes
)
if exist "c:\mnt\dist-signed-x86\bin\ddinjector_x86.dll.manifest" (
    echo Manifest x86 size:
    for %%A in ("c:\mnt\dist-signed-x86\bin\ddinjector_x86.dll.manifest") do echo %%~zA bytes
)

echo.
echo Signing stage completed successfully
