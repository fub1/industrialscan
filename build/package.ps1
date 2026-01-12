# ARP Scanner package script for Windows x64
# Packages the build artifact into a ZIP file.
param(
    [string]$ArtifactsDir = "build/artifacts",
    [string]$OutputDir = "dist",
    [string]$Version = "dev",
    [string]$ExeName = "arp-scan.exe",
    [switch]$IncludeDocs = $false
)

$ErrorActionPreference = "Stop"

function Write-ColorOutput {
    param(
        [string]$Message,
        [string]$Color = "White"
    )
    Write-Host $Message -ForegroundColor $Color
}

Write-ColorOutput "`n================================================" "Cyan"
Write-ColorOutput "     ARP Scanner Package Script for Windows x64  " "Cyan"
Write-ColorOutput "================================================`n" "Cyan"

Write-ColorOutput "[1/5] Verifying artifacts..." "Yellow"
if (-not (Test-Path $ArtifactsDir)) {
    Write-ColorOutput "ERROR: Artifacts directory not found: $ArtifactsDir" "Red"
    Write-ColorOutput "Please run build.ps1 first to generate artifacts." "Yellow"
    exit 1
}

$exePath = Join-Path $ArtifactsDir $ExeName
if (-not (Test-Path $exePath)) {
    Write-ColorOutput "ERROR: Executable not found: $exePath" "Red"
    Write-ColorOutput "Please run build.ps1 first to build the executable." "Yellow"
    exit 1
}

$exeSize = [Math]::Round((Get-Item $exePath).Length / 1MB, 2)
Write-ColorOutput "Executable found: $exeSize MB" "Green"

Write-ColorOutput "`n[2/5] Creating package directory..." "Yellow"
$packageName = "arp-scan-$Version-windows-x64"
$tempDir = Join-Path "build" "temp"
$packageDir = Join-Path $tempDir $packageName

if (Test-Path $tempDir) {
    Remove-Item -Path $tempDir -Recurse -Force
}
New-Item -ItemType Directory -Path $packageDir -Force | Out-Null
Write-ColorOutput "Package directory created: $packageDir" "Green"

Write-ColorOutput "`n[3/5] Copying files to package..." "Yellow"
Copy-Item -Path $exePath -Destination $packageDir -Force
Write-ColorOutput "  [OK] $ExeName" "Gray"

if ($IncludeDocs) {
    if (Test-Path "README.md") {
        Copy-Item -Path "README.md" -Destination $packageDir -Force
        Write-ColorOutput "  [OK] README.md" "Gray"
    }
    if (Test-Path "doc") {
        $docsDestDir = Join-Path $packageDir "doc"
        Copy-Item -Path "doc" -Destination $packageDir -Recurse -Force
        Write-ColorOutput "  [OK] doc/" "Gray"
    }
}

Write-ColorOutput "`n[4/5] Creating ZIP package..." "Yellow"
if (-not (Test-Path $OutputDir)) {
    New-Item -ItemType Directory -Path $OutputDir -Force | Out-Null
}

$zipFileName = "$packageName.zip"
$zipPath = Join-Path $OutputDir $zipFileName
if (Test-Path $zipPath) {
    Remove-Item -Path $zipPath -Force
}

Add-Type -AssemblyName System.IO.Compression.FileSystem
[System.IO.Compression.ZipFile]::CreateFromDirectory($packageDir, $zipPath, [System.IO.Compression.CompressionLevel]::Optimal, $false)

$zipSize = [Math]::Round((Get-Item $zipPath).Length / 1MB, 2)
Write-ColorOutput "Package created: $zipPath ($zipSize MB)" "Green"

$hash = Get-FileHash -Path $zipPath -Algorithm SHA256
$checksumFile = "$zipPath.sha256"
Set-Content -Path $checksumFile -Value "$($hash.Hash)  $zipFileName" -Encoding ASCII -Force
Write-ColorOutput "SHA256 checksum saved: $checksumFile" "Gray"

Write-ColorOutput "`n[5/5] Cleaning up..." "Yellow"
Remove-Item -Path $tempDir -Recurse -Force
Write-ColorOutput "Temporary files cleaned up." "Gray"

Write-ColorOutput "`n================================================" "Cyan"
Write-ColorOutput "         Package creation completed             " "Cyan"
Write-ColorOutput "================================================" "Cyan"
Write-ColorOutput "`nPackage : $zipPath" "Green"
Write-ColorOutput "Size    : $zipSize MB" "Gray"
Write-ColorOutput "SHA256  : $($hash.Hash)`n" "Gray"
