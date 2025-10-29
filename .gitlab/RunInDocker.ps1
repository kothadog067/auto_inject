<#
  .SYNOPSIS
  Run commands inside a Docker container.

  .PARAMETER Arch
  The CPU architecture.
  
  .PARAMETER Image
  Docker image to start the docker container on.

  .PARAMETER Cmd
  Array of commands to run inside the container.

  .EXAMPLE
  PS> script -Arch x64 -Image win-build:latest -Cmd "ls"

  .EXAMPLE
  PS> $param = @{
        Arch "x64"
        Image "win-build:latest"
        Cmd @("ls", "Write-Host 'hello'")
      }
  PS> script @param
#>
param (
    [string]$Arch = "x64",
    [string]$Image,
    [Parameter(ValueFromRemainingArguments = $true)]
    [string[]]$Cmd
)

if (-not $Cmd) {
    Write-Host "Error: Missing -Cmd parameter"
    Get-Help $PSCommandPath -Detailed
    exit 1
}

if (-not $Image) {
    Write-Host "Error: Missing -Image parameter"
    Get-Help $PSCommandPath -Detailed
    exit 2
}

$Cmd = $Cmd -join '; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; '

docker run --rm -v "${PWD}:C:\workspace" -w "C:\workspace" --entrypoint cmd.exe $Image /c "C:\\BuildTools\\VC\\Auxiliary\\Build\\vcvarsall.bat ${Arch} && powershell.exe -NoLogo -ExecutionPolicy Bypass -Command "$Cmd""
