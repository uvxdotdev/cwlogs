# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- New features that have been added but not yet released

### Changed
- Changes in existing functionality

### Deprecated
- Soon-to-be removed features

### Removed
- Features that have been removed

### Fixed
- Bug fixes

### Security
- Security improvements and fixes

## [1.0.0] - 2024-01-XX

### Added
- 🔍 Smart search with real-time filtering of log groups
- 💾 Intelligent caching system storing log groups in `~/.cwlogs`
- 🔄 Manual refresh capability with Ctrl+R
- ⚡ Fast startup using cached data
- 📌 Pin up to 5 important log groups for quick access
- 📑 Tab navigation between Log Groups and Log Streams
- 🌊 Log streams view showing latest 10 streams per pinned group
- 🎨 Beautiful TUI built with Bubbletea and Lipgloss
- Cross-platform support (Windows, macOS, Linux)
- Multiple architecture support (x86, x64, ARM64)

### Security
- Secure AWS credential handling using AWS SDK v2

---

## Release Notes Template

When creating a new release, copy the template below:

```markdown
## [X.Y.Z] - YYYY-MM-DD

### Added
- New features

### Changed
- Changes in existing functionality

### Deprecated
- Soon-to-be removed features

### Removed
- Features that have been removed

### Fixed
- Bug fixes

### Security
- Security improvements
```

## Types of Changes

- **Added** for new features
- **Changed** for changes in existing functionality
- **Deprecated** for soon-to-be removed features
- **Removed** for now removed features
- **Fixed** for any bug fixes
- **Security** in case of vulnerabilities

## Links

- [Keep a Changelog](https://keepachangelog.com/)
- [Semantic Versioning](https://semver.org/)
- [Release Guide](RELEASE.md)