# SPDX-License-Identifier: Apache-2.0
# Stages the wenyi native library and its runtime DLL dependencies into the
# repository's ignored bin/ directory so tests and demos resolve them locally.
#
# Usage:
#   powershell -ExecutionPolicy Bypass -File scripts/stage.ps1
#   powershell -ExecutionPolicy Bypass -File scripts/stage.ps1 -Source D:\code\wenyi\build\shared
param(
    [string]$Source = ""
)

$ErrorActionPreference = "Stop"
$repoRoot = Split-Path -Parent $PSScriptRoot
$destination = Join-Path $repoRoot "bin"

if ([string]::IsNullOrWhiteSpace($Source)) {
    if (-not [string]::IsNullOrWhiteSpace($env:WENYI_ROOT)) {
        $Source = Join-Path $env:WENYI_ROOT "build\shared"
    } else {
        $Source = Join-Path (Split-Path -Parent $repoRoot) "wenyi\build\shared"
    }
}

if (-not (Test-Path -LiteralPath $Source -PathType Container)) {
    Write-Error "Native library directory not found: $Source. Pass -Source or set WENYI_ROOT."
}

$required = @("libwenyi.dll")
$optional = @("SDL3.dll", "libfreetype-6.dll", "libharfbuzz-0.dll")

$missing = @()
foreach ($name in $required) {
    if (-not (Test-Path -LiteralPath (Join-Path $Source $name) -PathType Leaf)) {
        $missing += $name
    }
}
if ($missing.Count -gt 0) {
    Write-Error ("Missing required native library in {0}: {1}" -f $Source, ($missing -join ", "))
}

New-Item -ItemType Directory -Force -Path $destination | Out-Null

foreach ($name in ($required + $optional)) {
    $from = Join-Path $Source $name
    if (Test-Path -LiteralPath $from -PathType Leaf) {
        Copy-Item -LiteralPath $from -Destination (Join-Path $destination $name) -Force
        Write-Host ("staged {0} -> {1}" -f $name, $destination)
    } else {
        Write-Host ("skipped optional dependency {0} (not present in {1})" -f $name, $Source)
    }
}

Write-Host "Done. bin/ is ignored by git; Go commands resolve bin/libwenyi.dll automatically."
