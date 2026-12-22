param(
    [string]$PackageDirectory = $PSScriptRoot,
    [string]$InstallRoot,
    [switch]$NoPathUpdate
)

$ErrorActionPreference = 'Stop'
if ([string]::IsNullOrWhiteSpace($InstallRoot)) {
    $InstallRoot = Join-Path $env:LOCALAPPDATA 'Programs\DocForge\bin'
}
$source = Join-Path $PackageDirectory 'docforge.exe'
if (-not (Test-Path -LiteralPath $source -PathType Leaf)) {
    throw "docforge.exe was not found in package directory: $PackageDirectory"
}
$InstallRoot = [IO.Path]::GetFullPath($InstallRoot)
New-Item -ItemType Directory -Path $InstallRoot -Force | Out-Null
$target = Join-Path $InstallRoot 'docforge.exe'
$temporary = Join-Path $InstallRoot ('.docforge-install-' + [guid]::NewGuid().ToString('N') + '.exe')
try {
    Copy-Item -LiteralPath $source -Destination $temporary
    $help = & $temporary --help 2>&1
    if ($LASTEXITCODE -ne 0 -or ($help -join "`n") -notmatch 'Usage: docforge') {
        throw 'Packaged executable failed its --help check.'
    }
    Move-Item -LiteralPath $temporary -Destination $target -Force
} finally {
    if (Test-Path -LiteralPath $temporary) {
        Remove-Item -LiteralPath $temporary -Force
    }
}

if (-not $NoPathUpdate) {
    $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
    $parts = @($userPath -split ';' | Where-Object { -not [string]::IsNullOrWhiteSpace($_) })
    if (-not ($parts | Where-Object { [string]::Equals($_.TrimEnd('\'), $InstallRoot.TrimEnd('\'), [StringComparison]::OrdinalIgnoreCase) })) {
        $parts += $InstallRoot
        [Environment]::SetEnvironmentVariable('Path', ($parts -join ';'), 'User')
    }
}

Write-Output "Installed DocForge to $target"
if (-not $NoPathUpdate) {
    Write-Output 'Open a new terminal to use docforge from PATH.'
}
