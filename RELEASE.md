# Release Guide

This document explains how to create releases for the cwlogs project using the automated GitHub Actions workflows and local scripts.

## Overview

The project supports multiple release methods:

1. **Automatic releases via git tags** (recommended)
2. **Manual releases via GitHub Actions**
3. **Local release preparation and testing**

All releases include binaries for:
- Windows (x86, x64)
- Linux (x86, x64)
- macOS (Intel x64, Apple Silicon ARM64)

## Automatic Releases (Recommended)

The easiest way to create a release is by creating a git tag. GitHub Actions will automatically build and release all binaries.

### Step 1: Prepare Your Code

Ensure your code is ready for release:
```bash
# Make sure you're on the main branch
git checkout main
git pull origin main

# Run tests and build locally to verify everything works
make test
make build-all
make clean-dist
```

### Step 2: Create and Push a Tag

```bash
# Create an annotated tag (replace v1.2.3 with your version)
git tag -a v1.2.3 -m "Release v1.2.3"

# Push the tag to trigger the release
git push origin v1.2.3
```

### Step 3: Monitor the Release

1. Go to the **Actions** tab in your GitHub repository
2. Watch the "Release" workflow complete
3. Check the **Releases** page for your new release

## Manual Releases via GitHub Actions

If you need more control over the release process, use the manual workflow:

### Step 1: Navigate to Actions

1. Go to your repository on GitHub
2. Click the **Actions** tab
3. Select **Manual Release** from the workflow list

### Step 2: Run the Workflow

1. Click **Run workflow**
2. Fill in the form:
   - **Version**: e.g., `v1.2.3` or `v1.2.3-beta1`
   - **Mark as pre-release**: Check if this is a pre-release
   - **Create as draft**: Check to create a draft you can edit before publishing
3. Click **Run workflow**

## Local Release Preparation

Use the local script to prepare and test releases before pushing:

### Basic Usage

```bash
# Test the build process locally
./scripts/release.sh test-local

# Prepare a release (builds binaries and creates archives)
./scripts/release.sh prepare v1.2.3

# Clean up release artifacts
./scripts/release.sh clean

# Create and push a git tag
./scripts/release.sh tag v1.2.3
```

### Local Testing Workflow

```bash
# 1. Test build process
./scripts/release.sh test-local

# 2. If successful, prepare actual release
./scripts/release.sh prepare v1.2.3

# 3. Review the generated files in release/
ls -la release/

# 4. If satisfied, create the tag to trigger GitHub release
./scripts/release.sh tag v1.2.3
```

## Version Numbering

Follow semantic versioning (SemVer):

- **Major version** (v2.0.0): Breaking changes
- **Minor version** (v1.1.0): New features, backward compatible
- **Patch version** (v1.0.1): Bug fixes, backward compatible
- **Pre-release** (v1.0.0-beta1, v1.0.0-rc1): Pre-release versions

Examples:
- `v1.0.0` - First stable release
- `v1.1.0` - New features added
- `v1.1.1` - Bug fixes
- `v2.0.0-beta1` - Major version pre-release

## Release Checklist

Before creating a release:

- [ ] All tests pass locally (`make test`)
- [ ] Code builds successfully on all platforms (`make build-all`)
- [ ] Documentation is up to date
- [ ] CHANGELOG.md is updated (if you have one)
- [ ] Version follows semantic versioning
- [ ] Working directory is clean (`git status`)
- [ ] You're on the correct branch (usually `main`)

## Troubleshooting

### Release Workflow Fails

1. Check the **Actions** tab for error details
2. Common issues:
   - Invalid version format
   - Missing dependencies
   - Build failures on specific platforms

### Local Script Issues

```bash
# Check prerequisites
./scripts/release.sh help

# Clean and retry
make clean-all
./scripts/release.sh clean
./scripts/release.sh test-local
```

### Tag Already Exists

If you need to recreate a tag:

```bash
# Delete local tag
git tag -d v1.2.3

# Delete remote tag
git push origin --delete v1.2.3

# Recreate and push
git tag -a v1.2.3 -m "Release v1.2.3"
git push origin v1.2.3
```

## Release Artifacts

Each release includes:

### Archives
- `cwlogs-X.Y.Z-windows-x86.zip`
- `cwlogs-X.Y.Z-windows-x64.zip`
- `cwlogs-X.Y.Z-linux-x86.tar.gz`
- `cwlogs-X.Y.Z-linux-x64.tar.gz`
- `cwlogs-X.Y.Z-darwin-x64.tar.gz` (Intel Mac)
- `cwlogs-X.Y.Z-darwin-arm64.tar.gz` (Apple Silicon Mac)

### Verification
- `checksums.txt` - SHA256 checksums for all binaries

### Installation Instructions
Each release includes platform-specific installation instructions in the release notes.

## Continuous Integration

The CI workflow runs on:
- All pushes to `main` and `develop` branches
- All pull requests
- Tests multiple Go versions
- Builds for all platforms
- Uploads build artifacts for testing

## Advanced Usage

### Draft Releases

For testing release notes and artifacts before making them public:

1. Use the manual release workflow with "Create as draft" checked
2. Edit the draft release on GitHub
3. Publish when ready

### Pre-releases

For beta versions or release candidates:

1. Use version format like `v1.2.3-beta1`
2. Check "Mark as pre-release" in manual workflow
3. Or the tag-based workflow will automatically detect pre-release format

## Getting Help

If you encounter issues:

1. Check the [GitHub Actions logs](../../actions)
2. Run `./scripts/release.sh help` for local script help
3. Review this documentation
4. Create an issue if problems persist