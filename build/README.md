# ARP Scanner build scripts

This directory contains build and packaging scripts for the Windows x64 ARP scanner.

## Scripts

### build.ps1

Builds the Windows x64 executable.

Basic usage:
```powershell
powershell -ExecutionPolicy Bypass -File .\build\build.ps1
```

Options:
```powershell
# Skip tests
.\build\build.ps1 -SkipTests

# Customize output directory and file name
.\build\build.ps1 -OutputDir "custom/path" -OutputName "arp-scan.exe"
```

Artifacts:
- `build/artifacts/arp-scan.exe`

### package.ps1

Packages the build artifact into a ZIP file.

Basic usage:
```powershell
powershell -ExecutionPolicy Bypass -File .\build\package.ps1
```

Options:
```powershell
# Set a version for the package name
.\build\package.ps1 -Version "0.1.0"

# Include README.md and doc/ if present
.\build\package.ps1 -IncludeDocs

# Customize output directories
.\build\package.ps1 -OutputDir "dist" -ArtifactsDir "build/artifacts"
```

Package output:
- `dist/arp-scan-{version}-windows-x64.zip`
- `dist/arp-scan-{version}-windows-x64.zip.sha256`

Package contents:
```
arp-scan-{version}-windows-x64/
├── arp-scan.exe
├── README.md (optional)
└── doc/ (optional)
```

## Typical workflow
```powershell
# 1. Build
.\build\build.ps1

# 2. Run
.\build\artifacts\arp-scan.exe -net 192.168.0.0 -mask 16

# 3. Package (optional)
.\build\package.ps1 -Version "0.1.0"
```

## Requirements

- Windows 10/11 or Windows Server 2016+
- Go 1.25+
- Npcap (recommended) or WinPcap installed for runtime ARP capture

## Npcap SDK

The build script will use a local Npcap SDK if available:
- Project-local SDK: `sdk/Include` and `sdk/Lib/x64`
- Environment variables: `NPCAP_SDK` or `WPCAP_SDK`

Note: The SDK is for build time only. Runtime still requires the Npcap driver and
the `wpcap.dll`/`packet.dll` runtime libraries to be installed.

## Troubleshooting

If script execution is blocked:
```powershell
powershell -ExecutionPolicy Bypass -File .\build\build.ps1
```

If the build fails:
```powershell
go version
go mod tidy
go clean -cache
```
