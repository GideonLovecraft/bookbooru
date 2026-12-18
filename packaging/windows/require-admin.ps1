param(
    [Parameter(Mandatory = $true)]
    [string]$Installer,
    [string]$Rcedit = "rcedit-x64.exe"
)

$ErrorActionPreference = "Stop"

if (-not (Test-Path -LiteralPath $Installer -PathType Leaf)) {
    throw "Installer not found: $Installer"
}

$rceditCommand = Get-Command $Rcedit -ErrorAction SilentlyContinue
if (-not $rceditCommand) {
    throw "rcedit not found. Pass -Rcedit <path-to-rcedit-x64.exe> or put it on PATH."
}

& $rceditCommand.Source $Installer --set-requested-execution-level requireAdministrator
if ($LASTEXITCODE -ne 0) {
    throw "rcedit failed with exit code $LASTEXITCODE"
}

Write-Host "Installer now requests administrator privileges: $Installer"
