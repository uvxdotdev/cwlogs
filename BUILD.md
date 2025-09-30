# Build Documentation

This document explains how to build `cwlogs` for different platforms using the provided build tools.

## Quick Start

### Using the Build Script (Recommended)

**Unix/Linux/macOS:**
```bash
./build.sh
```

**Windows:**
```cmd
build.bat
```

### Using Make
```bash
# Build for all platforms
make build-all

# Build for specific platforms
make windows
make linux
make macos

# Build for specific architecture
make windows-x64
make linux-x64
make darwin-arm64
```

## Available Platforms

| Platform | Architecture | Folder | Binary Name |
|----------|-------------|--------|-------------|
| Windows | 32-bit (386) | `windows-x86` | `cwlogs.exe` |
| Windows | 64-bit (amd64) | `windows-x64` | `cwlogs.exe` |
| Linux | 32-bit (386) | `linux-x86` | `cwlogs` |
| Linux | 64-bit (amd64) | `linux-x64` | `cwlogs` |
| macOS | Intel (amd64) | `darwin-x64` | `cwlogs` |
| macOS | Apple Silicon (arm64) | `darwin-arm64` | `cwlogs` |

## Build Tools

### 1. Shell Script (`build.sh`)
- **Platform**: Unix/Linux/macOS
- **Features**: 
  - Colored output
  - File size reporting
  - Version embedding
  - Error handling
  - Automatic cleanup

**Usage:**
```bash
chmod +x build.sh
./build.sh
```

### 2. Batch Script (`build.bat`)
- **Platform**: Windows
- **Features**:
  - Windows-native batch commands
  - Error handling
  - Version embedding
  - Build status reporting

**Usage:**
```cmd
build.bat
```

### 3. Makefile
- **Platform**: Unix/Linux/macOS (requires `make`)
- **Features**:
  - Granular build targets
  - Platform-specific builds
  - Development targets
  - Size reporting

**Common targets:**
```bash
make build-all      # Build all platforms
make windows        # Build all Windows versions
make linux          # Build all Linux versions
make macos          # Build all macOS versions
make clean-all      # Clean all build artifacts
make sizes          # Show binary sizes
make help           # Show all available targets
```

## Build Flags

All build methods use the same optimization flags:

- `CGO_ENABLED=0` - Static linking, no external dependencies
- `-ldflags="-s -w"` - Strip symbols and debug info for smaller binaries
- `-X main.version` - Embed version information
- `-X main.buildTime` - Embed build timestamp

## Output Structure

After building, binaries are organized in the `dist/` directory:

```
dist/
├── windows-x86/
│   └── cwlogs.exe
├── windows-x64/
│   └── cwlogs.exe
├── linux-x86/
│   └── cwlogs
├── linux-x64/
│   └── cwlogs
├── darwin-x64/
│   └── cwlogs
└── darwin-arm64/
    └── cwlogs
```

## Prerequisites

- **Go 1.21+** installed and configured
- **Git** (optional, for version tagging)
- **make** (optional, for Makefile usage)
- **bc** (optional, for size calculations on Unix systems)

## Development Builds

For development (non-optimized builds):

```bash
# Quick build for current platform
go build -o cwlogs .

# Or using make
make build
```

## Troubleshooting

### Permission Denied (Unix/macOS)
```bash
chmod +x build.sh
```

### CGO Errors
The build scripts disable CGO (`CGO_ENABLED=0`) to avoid cross-compilation issues. This creates fully static binaries with no external dependencies.

### Git Not Found
If git is not available, version defaults to "dev". This doesn't affect functionality.

### Make Not Found
Use the shell scripts instead:
- Unix/macOS: `./build.sh`
- Windows: `build.bat`

## Binary Information

Built binaries include:
- **Version**: Git tag/commit or "dev"
- **Build Time**: UTC timestamp
- **Size**: Approximately 8-9MB (optimized)
- **Dependencies**: None (static binary)

## Verification

To verify builds completed successfully:

**Using find:**
```bash
find dist -name "cwlogs*" -ls
```

**Using make:**
```bash
make sizes
```

**Manual check:**
```bash
ls -la dist/*/cwlogs*
```

Each binary should be 8-9MB and executable on its target platform.