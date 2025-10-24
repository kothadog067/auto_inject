echo.
echo ===== Generating KMS Manifests =====

REM Change to the windows-signature tools directory
cd c:\mnt\tools\windows-signature || exit /b 1

REM Install required Python packages (in case they're not available in dd-wcs container)
python -m pip install -r requirements.txt || exit /b 2

REM Create signed artifacts directory structure
if not exist "c:\mnt\dist-signed-x64\bin" mkdir "c:\mnt\dist-signed-x64\bin"
if not exist "c:\mnt\dist-signed-x86\bin" mkdir "c:\mnt\dist-signed-x86\bin"

REM Copy DLLs
echo Copying DLLs...
copy "c:\mnt\dist-x64\bin\ddinjector_x64.dll" "c:\mnt\dist-signed-x64\bin\" || exit /b 3
copy "c:\mnt\dist-x86\bin\ddinjector_x86.dll" "c:\mnt\dist-signed-x86\bin\" || exit /b 4

REM Generate manifests
echo.
echo Generating manifest for ddinjector_x64.dll...
python generate_manifest.py "c:\mnt\dist-signed-x64\bin\ddinjector_x64.dll" "c:\mnt\dist-signed-x64\bin\ddinjector_x64.dll.manifest" || exit /b 5

echo Generating manifest for ddinjector_x86.dll...
python generate_manifest.py "c:\mnt\dist-signed-x86\bin\ddinjector_x86.dll" "c:\mnt\dist-signed-x86\bin\ddinjector_x86.dll.manifest" || exit /b 6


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
