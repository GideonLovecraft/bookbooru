param(
    [Parameter(Mandatory = $true)]
    [string]$InnoSetupDir,
    [string]$Rcedit = "rcedit-x64.exe"
)

$ErrorActionPreference = "Stop"

$rceditCommand = Get-Command $Rcedit -ErrorAction SilentlyContinue
if (-not $rceditCommand) {
    throw "rcedit not found. Pass -Rcedit <path-to-rcedit-x64.exe> or put it on PATH."
}

foreach ($name in @("SetupLdr.e32", "Setup.e32")) {
    $path = Join-Path $InnoSetupDir $name
    if (-not (Test-Path -LiteralPath $path -PathType Leaf)) {
        throw "Inno Setup file not found: $path"
    }
    & $rceditCommand.Source $path --set-requested-execution-level requireAdministrator
    if ($LASTEXITCODE -ne 0) {
        throw "rcedit failed for $path with exit code $LASTEXITCODE"
    }
}

Write-Host "Inno Setup will now build installers with a requireAdministrator manifest."
