---
name: Release Request
about: Request a new release of cwlogs
title: 'Release v[VERSION]'
labels: ['release']
assignees: ''

---

## Release Information

**Proposed Version:** v[X.Y.Z]
**Release Type:** 
- [ ] Major (breaking changes)
- [ ] Minor (new features, backward compatible)
- [ ] Patch (bug fixes, backward compatible)
- [ ] Pre-release (beta/rc)

**Target Branch:** main

## Pre-Release Checklist

Before creating this release, ensure:

### Code Quality
- [ ] All tests pass locally (`make test`)
- [ ] Code builds successfully on all platforms (`make build-all`)
- [ ] No critical bugs or security issues
- [ ] Code review completed for all changes since last release

### Documentation
- [ ] README.md is up to date
- [ ] CHANGELOG.md is updated with new changes
- [ ] Release notes prepared
- [ ] Documentation reflects new features/changes

### Version Control
- [ ] Working directory is clean
- [ ] All changes are committed and pushed to main branch
- [ ] Version follows semantic versioning guidelines

## Changes Since Last Release

### Added
- List new features and capabilities

### Changed
- List changes to existing functionality

### Fixed
- List bug fixes and improvements

### Deprecated/Removed
- List any deprecated or removed features

## Breaking Changes

If this is a major release, describe any breaking changes:

- [ ] No breaking changes
- [ ] Breaking changes documented below

<!-- Describe breaking changes here if any -->

## Release Notes

Provide a summary for the release notes:

```
Brief description of this release and its key improvements.
Include any important notes for users upgrading.
```

## Special Instructions

Any special considerations for this release:

- [ ] Standard release process
- [ ] Requires manual intervention: <!-- explain why -->
- [ ] Should be marked as pre-release
- [ ] Should be created as draft first

## Verification Steps

After release is created:

- [ ] Download and test Windows binary
- [ ] Download and test macOS binary  
- [ ] Download and test Linux binary
- [ ] Verify checksums
- [ ] Test basic functionality
- [ ] Verify release notes are accurate

## Additional Notes

<!-- Any additional context, dependencies, or special considerations -->