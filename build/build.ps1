# ARP Scanner build script for Windows x64
# Builds arp-scan.exe from the project root.
param(
    [string]$OutputDir = "build/artifacts",
    [string]$OutputName = "arp-scan.exe",
    [switch]$SkipTests = $false
)

$ErrorActionPreference = "Stop"

function Write-ColorOutput {
    param(
        [string]$Message,
        [string]$Color = "White"
    )
    Write-Host $Message -ForegroundColor $Color
}

function Set-NpcapSdkEnv {
    param(
        [string]$RepoRoot
    )
    $localSdk = Join-Path $RepoRoot "sdk"
    $npcapSdk = $null

    if (Test-Path $localSdk) {
        $npcapSdk = $localSdk
    } elseif ($env:NPCAP_SDK) {
        $npcapSdk = $env:NPCAP_SDK
    } elseif ($env:WPCAP_SDK) {
        $npcapSdk = $env:WPCAP_SDK
    }

    if (-not $npcapSdk) {
        Write-ColorOutput "Npcap SDK not found; using system libraries." "Yellow"
        return
    }

    $includeDir = Join-Path $npcapSdk "Include"
    $libDir = Join-Path $npcapSdk "Lib\\x64"
    if (-not (Test-Path $includeDir) -or -not (Test-Path $libDir)) {
        Write-ColorOutput "WARNING: Npcap SDK missing Include/Lib directories: $npcapSdk" "Yellow"
        return
    }

    if ($env:CGO_CFLAGS) {
        $env:CGO_CFLAGS = "$($env:CGO_CFLAGS) -I$includeDir"
    } else {
        $env:CGO_CFLAGS = "-I$includeDir"
    }

    if ($env:CGO_LDFLAGS) {
        $env:CGO_LDFLAGS = "$($env:CGO_LDFLAGS) -L$libDir"
    } else {
        $env:CGO_LDFLAGS = "-L$libDir"
    }

    Write-ColorOutput "Npcap SDK: $npcapSdk" "Green"
}

Write-ColorOutput "`n================================================" "Cyan"
Write-ColorOutput "     ARP Scanner Build Script for Windows x64    " "Cyan"
Write-ColorOutput "================================================`n" "Cyan"

Write-ColorOutput "[1/5] Checking Go toolchain..." "Yellow"
$goVersion = go version 2>$null
if ($LASTEXITCODE -ne 0) {
    Write-ColorOutput "ERROR: Go toolchain not found. Please install Go 1.25+." "Red"
    exit 1
}
Write-ColorOutput "Go version: $goVersion" "Green"

$scriptRoot = Split-Path -Parent $MyInvocation.MyCommand.Path
$repoRoot = Resolve-Path (Join-Path $scriptRoot "..")
Set-NpcapSdkEnv -RepoRoot $repoRoot

Write-ColorOutput "`n[2/5] Synchronizing dependencies..." "Yellow"
go mod tidy
if ($LASTEXITCODE -ne 0) {
    Write-ColorOutput "ERROR: go mod tidy failed." "Red"
    exit 1
}
Write-ColorOutput "Dependencies updated." "Green"

Write-ColorOutput "`n[3/5] Preparing output directory..." "Yellow"
if (Test-Path $OutputDir) {
    Remove-Item -Path (Join-Path $OutputDir '*') -Recurse -Force -ErrorAction SilentlyContinue
} else {
    New-Item -ItemType Directory -Path $OutputDir -Force | Out-Null
}
Write-ColorOutput "Output directory ready." "Green"

if (-not $SkipTests) {
    Write-ColorOutput "`n[4/5] Running tests..." "Yellow"
    go test ./... -v
    if ($LASTEXITCODE -ne 0) {
        Write-ColorOutput "ERROR: Tests failed." "Red"
        exit 1
    }
    Write-ColorOutput "Tests passed." "Green"
} else {
    Write-ColorOutput "`n[4/5] Skipping tests (--SkipTests)." "Yellow"
}

Write-ColorOutput "`n[5/5] Building executable..." "Yellow"
$env:GOOS = "windows"
$env:GOARCH = "amd64"
$env:CGO_ENABLED = "1"
$outputPath = Join-Path $OutputDir $OutputName

go build -o $outputPath .
if ($LASTEXITCODE -ne 0) {
    Write-ColorOutput "ERROR: Build failed." "Red"
    exit 1
}

$fileSize = [Math]::Round((Get-Item $outputPath).Length / 1MB, 2)
Write-ColorOutput "Build succeeded: $outputPath ($fileSize MB)" "Green"

Write-ColorOutput "`n================================================" "Cyan"
Write-ColorOutput "             Build process completed             " "Cyan"
Write-ColorOutput "================================================" "Cyan"
Write-ColorOutput "`nOutput file: $outputPath" "Green"
Write-ColorOutput "Example: .\$outputPath -net 192.168.0.0 -mask 16" "Gray"
