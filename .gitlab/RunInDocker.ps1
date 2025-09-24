param (
    [string]$Arch = "x64",
    [Parameter(ValueFromRemainingArguments = $true)]
    [string[]]$Cmd
)

if (-not $Cmd) {
    Write-Host "Usage: RunInDocker.ps1 <command> [args...]"
    exit 1
}

if ($env:DOCKER_BUILD_IMAGE) {
    $dockerImage = $env:DOCKER_BUILD_IMAGE
} else {
    $dockerImage = "ci-win-build:latest"
}

docker image inspect $dockerImage *>$null
if ($LastExitCode -ne 0) {
  docker build -t $dockerImage -f .gitlab\Dockerfile.windows .gitlab
}

#echo "Command: ${commandString}"
docker run --rm -v "${PWD}:C:\workspace" -w "C:\workspace" --entrypoint cmd.exe $dockerImage /c "C:\\BuildTools\\VC\\Auxiliary\\Build\\vcvarsall.bat ${Arch} && powershell.exe -NoLogo -ExecutionPolicy Bypass -Command "$Cmd""
