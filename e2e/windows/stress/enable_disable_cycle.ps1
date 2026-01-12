$ErrorActionPreference = "Stop"

$installerPath = "C:\\Program Files\\Datadog\\Datadog Agent\\bin\\datadog-installer.exe"

Write-Host "Starting enable/disable cycle..."
Write-Host "Installer path: $installerPath"

Write-Host "Disable injection..."
& $installerPath apm uninstrument host
if ($LASTEXITCODE -ne 0) {
    Write-Error "Disable failed with exit code: $LASTEXITCODE"
    exit $LASTEXITCODE
}
Write-Host "Disable completed successfully"

# Wait 2 seconds
Write-Host "Waiting 2 seconds..."
Start-Sleep -Seconds 2


Write-Host "Enable injection..."
& $installerPath apm instrument host
if ($LASTEXITCODE -ne 0) {
    Write-Error "Enable failed with exit code: $LASTEXITCODE"
    exit $LASTEXITCODE
}
Write-Host "Enable completed successfully"

Write-Host "Enable/Disable cycle completed successfully"
exit 0
