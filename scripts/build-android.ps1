# SPDX-License-Identifier: Apache-2.0
#
# Cross-builds the Go Android probe and the Go c-shared harness library with
# the pinned Android NDK clang toolchain. purego v0.11.3 requires cgo for its
# Android dlopen path, so CGO_ENABLED=1 is set for the Android target only;
# desktop builds keep CGO_ENABLED=0.
#
# Usage:
#   powershell -ExecutionPolicy Bypass -File scripts/build-android.ps1
#   powershell -ExecutionPolicy Bypass -File scripts/build-android.ps1 -Arch amd64 -StageJniLibs
param(
    [ValidateSet('amd64', 'arm64', 'all')]
    [string]$Arch = 'all',
    [string]$AndroidHome = $env:ANDROID_HOME,
    [string]$NdkVersion = '28.2.13676358',
    [string]$WenyiRoot = '',
    [switch]$StageJniLibs,
    [string]$OutputRoot = ''
)

$ErrorActionPreference = 'Stop'
$repoRoot = Split-Path -Parent $PSScriptRoot
if ([string]::IsNullOrWhiteSpace($WenyiRoot)) {
    if (-not [string]::IsNullOrWhiteSpace($env:WENYI_ROOT)) {
        $WenyiRoot = $env:WENYI_ROOT
    } else {
        $WenyiRoot = Join-Path (Split-Path -Parent $repoRoot) 'wenyi'
    }
}
if ([string]::IsNullOrWhiteSpace($OutputRoot)) {
    $OutputRoot = Join-Path $repoRoot 'artifacts\android'
}
if ([string]::IsNullOrWhiteSpace($AndroidHome)) {
    $AndroidHome = 'D:\tools\android-sdk'
}
$ndkBin = Join-Path $AndroidHome "ndk\$NdkVersion\toolchains\llvm\prebuilt\windows-x86_64\bin"
if (-not (Test-Path -LiteralPath $ndkBin -PathType Container)) {
    throw "Android NDK $NdkVersion not found at $ndkBin; set ANDROID_HOME or pass -AndroidHome."
}

$targets = @()
if ($Arch -eq 'all' -or $Arch -eq 'amd64') {
    $targets += [pscustomobject]@{
        GoArch     = 'amd64'
        Abi        = 'x86_64'
        Clang      = 'x86_64-linux-android35-clang.cmd'
        WenyiBuild = 'android-x86_64'
    }
}
if ($Arch -eq 'all' -or $Arch -eq 'arm64') {
    $targets += [pscustomobject]@{
        GoArch     = 'arm64'
        Abi        = 'arm64-v8a'
        Clang      = 'aarch64-linux-android35-clang.cmd'
        WenyiBuild = 'android'
    }
}

$original = @{
    CGO_ENABLED = $env:CGO_ENABLED
    GOOS        = $env:GOOS
    GOARCH      = $env:GOARCH
    CC          = $env:CC
}

try {
    foreach ($target in $targets) {
        $clang = Join-Path $ndkBin $target.Clang
        if (-not (Test-Path -LiteralPath $clang -PathType Leaf)) {
            throw "NDK clang wrapper not found: $clang"
        }
        $outDir = Join-Path $OutputRoot $target.Abi
        New-Item -ItemType Directory -Force -Path $outDir | Out-Null

        $env:CGO_ENABLED = '1'
        $env:GOOS = 'android'
        $env:GOARCH = $target.GoArch
        $env:CC = $clang

        Push-Location $repoRoot
        try {
            & go build -o (Join-Path $outDir 'wenyi-androidprobe') ./examples/androidprobe
            if ($LASTEXITCODE -ne 0) {
                throw "androidprobe build failed for $($target.Abi) (exit $LASTEXITCODE)"
            }
        } finally {
            Pop-Location
        }

        Push-Location (Join-Path $repoRoot 'examples\androidapp')
        try {
            & go build -buildmode=c-shared -o (Join-Path $outDir 'libwengigo.so') .
            if ($LASTEXITCODE -ne 0) {
                throw "libwengigo.so build failed for $($target.Abi) (exit $LASTEXITCODE)"
            }
        } finally {
            Pop-Location
        }

        $probe = Get-Item (Join-Path $outDir 'wenyi-androidprobe')
        $lib = Get-Item (Join-Path $outDir 'libwengigo.so')
        Write-Host ("built {0}: probe={1} bytes, libwengigo.so={2} bytes" -f $target.Abi, $probe.Length, $lib.Length)

        if ($StageJniLibs) {
            $wenyiDir = Join-Path $WenyiRoot "build\$($target.WenyiBuild)"
            $wenyiLib = Join-Path $wenyiDir 'libwenyi.so'
            $sdlLib = Join-Path $wenyiDir '_deps\sdl3\libSDL3.so'
            foreach ($required in @($wenyiLib, $sdlLib)) {
                if (-not (Test-Path -LiteralPath $required -PathType Leaf)) {
                    throw "Missing wenyi core Android library: $required. Build it with the wenyi CMake Android presets first."
                }
            }
            $jniDir = Join-Path $repoRoot "examples\androidapp\android\app\src\main\jniLibs\$($target.Abi)"
            New-Item -ItemType Directory -Force -Path $jniDir | Out-Null
            Copy-Item -LiteralPath (Join-Path $outDir 'libwengigo.so') -Destination (Join-Path $jniDir 'libwengigo.so') -Force
            Copy-Item -LiteralPath $wenyiLib -Destination (Join-Path $jniDir 'libwenyi.so') -Force
            Copy-Item -LiteralPath $sdlLib -Destination (Join-Path $jniDir 'libSDL3.so') -Force
            Write-Host ("staged jniLibs/{0}/{{libwengigo.so,libwenyi.so,libSDL3.so}}" -f $target.Abi)
        }
    }
} finally {
    $env:CGO_ENABLED = $original.CGO_ENABLED
    $env:GOOS = $original.GOOS
    $env:GOARCH = $original.GOARCH
    $env:CC = $original.CC
}
