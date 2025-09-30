#!/bin/bash

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Script configuration
APP_NAME="cwlogs"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
RELEASE_DIR="$PROJECT_ROOT/release"

# Helper functions
log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

show_help() {
    cat << EOF
Release Helper Script for cwlogs

USAGE:
    ./scripts/release.sh [OPTIONS] [COMMAND]

COMMANDS:
    prepare VERSION    Prepare a release (build, archive, checksums)
    test-local        Test build process locally
    tag VERSION       Create and push a git tag
    clean            Clean release artifacts
    help             Show this help message

OPTIONS:
    -d, --draft      Prepare as draft (for testing)
    -p, --prerelease Mark as prerelease
    -v, --verbose    Verbose output
    -h, --help       Show help

EXAMPLES:
    ./scripts/release.sh prepare v1.2.3
    ./scripts/release.sh test-local
    ./scripts/release.sh tag v1.2.3
    ./scripts/release.sh clean

VERSION FORMAT:
    Version must be in format v1.2.3 or v1.2.3-beta1
EOF
}

validate_version() {
    local version=$1
    if [[ ! "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-.*)?$ ]]; then
        log_error "Version must be in format v1.2.3 or v1.2.3-beta1"
        return 1
    fi
    return 0
}

check_prerequisites() {
    log_info "Checking prerequisites..."

    # Check if we're in a git repository
    if ! git rev-parse --git-dir > /dev/null 2>&1; then
        log_error "Not in a git repository"
        return 1
    fi

    # Check if Go is installed
    if ! command -v go &> /dev/null; then
        log_error "Go is not installed"
        return 1
    fi

    # Check Go version
    local go_version=$(go version | awk '{print $3}' | sed 's/go//')
    log_info "Go version: $go_version"

    # Check if make is available
    if ! command -v make &> /dev/null; then
        log_error "make is not installed"
        return 1
    fi

    # Check if we have a clean working directory
    if [[ -n $(git status --porcelain) ]]; then
        log_warning "Working directory is not clean"
        git status --porcelain
        echo
        read -p "Continue anyway? (y/N): " -n 1 -r
        echo
        if [[ ! $REPLY =~ ^[Yy]$ ]]; then
            log_error "Aborted by user"
            return 1
        fi
    fi

    log_success "Prerequisites check passed"
    return 0
}

build_all() {
    log_info "Building all platforms..."
    cd "$PROJECT_ROOT"

    # Clean previous builds
    make clean-dist

    # Install dependencies
    log_info "Installing dependencies..."
    make deps

    # Build all platforms
    log_info "Building binaries for all platforms..."
    make build-all

    # Show sizes
    make sizes

    log_success "Build completed"
}

create_archives() {
    local version_no_v=$1

    log_info "Creating release archives..."

    # Create release directory
    mkdir -p "$RELEASE_DIR"
    cd "$PROJECT_ROOT"

    # Windows x86
    log_info "Archiving Windows x86..."
    cd dist/windows-x86
    zip "../../release/${APP_NAME}-${version_no_v}-windows-x86.zip" "${APP_NAME}.exe"
    cd ../..

    # Windows x64
    log_info "Archiving Windows x64..."
    cd dist/windows-x64
    zip "../../release/${APP_NAME}-${version_no_v}-windows-x64.zip" "${APP_NAME}.exe"
    cd ../..

    # Linux x86
    log_info "Archiving Linux x86..."
    cd dist/linux-x86
    tar -czf "../../release/${APP_NAME}-${version_no_v}-linux-x86.tar.gz" "$APP_NAME"
    cd ../..

    # Linux x64
    log_info "Archiving Linux x64..."
    cd dist/linux-x64
    tar -czf "../../release/${APP_NAME}-${version_no_v}-linux-x64.tar.gz" "$APP_NAME"
    cd ../..

    # macOS Intel
    log_info "Archiving macOS Intel..."
    cd dist/darwin-x64
    tar -czf "../../release/${APP_NAME}-${version_no_v}-darwin-x64.tar.gz" "$APP_NAME"
    cd ../..

    # macOS Apple Silicon
    log_info "Archiving macOS Apple Silicon..."
    cd dist/darwin-arm64
    tar -czf "../../release/${APP_NAME}-${version_no_v}-darwin-arm64.tar.gz" "$APP_NAME"
    cd ../..

    log_success "Archives created"
}

generate_checksums() {
    log_info "Generating checksums..."
    cd "$RELEASE_DIR"
    sha256sum * > checksums.txt
    cd "$PROJECT_ROOT"
    log_success "Checksums generated"
}

show_release_info() {
    local version=$1
    local version_no_v="${version#v}"

    log_info "Release Summary:"
    echo "  Version: $version"
    echo "  Archives created:"
    ls -la "$RELEASE_DIR"/*.zip "$RELEASE_DIR"/*.tar.gz 2>/dev/null || true
    echo
    echo "  Checksums:"
    cat "$RELEASE_DIR/checksums.txt" 2>/dev/null || echo "  No checksums file found"
    echo
}

prepare_release() {
    local version=$1
    local version_no_v="${version#v}"

    if ! validate_version "$version"; then
        return 1
    fi

    if ! check_prerequisites; then
        return 1
    fi

    log_info "Preparing release $version..."

    build_all
    create_archives "$version_no_v"
    generate_checksums
    show_release_info "$version"

    log_success "Release $version prepared successfully!"
    log_info "Files are ready in: $RELEASE_DIR"
    log_info "To create the actual release:"
    log_info "  1. Run: ./scripts/release.sh tag $version"
    log_info "  2. Or use GitHub's manual release workflow"
}

test_local() {
    log_info "Running local test build..."

    if ! check_prerequisites; then
        return 1
    fi

    # Use a test version
    local test_version="v0.0.0-test"
    prepare_release "$test_version"

    log_success "Local test completed successfully!"
}

create_tag() {
    local version=$1

    if ! validate_version "$version"; then
        return 1
    fi

    if ! check_prerequisites; then
        return 1
    fi

    # Check if tag already exists
    if git tag -l | grep -q "^${version}$"; then
        log_error "Tag $version already exists"
        return 1
    fi

    log_info "Creating and pushing tag $version..."

    # Create annotated tag
    git tag -a "$version" -m "Release $version"

    # Push tag to origin
    git push origin "$version"

    log_success "Tag $version created and pushed"
    log_info "GitHub Actions will now automatically create the release"
}

clean_release() {
    log_info "Cleaning release artifacts..."
    rm -rf "$RELEASE_DIR"
    cd "$PROJECT_ROOT"
    make clean-dist
    log_success "Release artifacts cleaned"
}

# Main script logic
DRAFT=false
PRERELEASE=false
VERBOSE=false

# Parse command line arguments
while [[ $# -gt 0 ]]; do
    case $1 in
        -d|--draft)
            DRAFT=true
            shift
            ;;
        -p|--prerelease)
            PRERELEASE=true
            shift
            ;;
        -v|--verbose)
            VERBOSE=true
            set -x
            shift
            ;;
        -h|--help|help)
            show_help
            exit 0
            ;;
        prepare)
            if [[ -z "$2" ]]; then
                log_error "Version required for prepare command"
                show_help
                exit 1
            fi
            prepare_release "$2"
            exit $?
            ;;
        test-local)
            test_local
            exit $?
            ;;
        tag)
            if [[ -z "$2" ]]; then
                log_error "Version required for tag command"
                show_help
                exit 1
            fi
            create_tag "$2"
            exit $?
            ;;
        clean)
            clean_release
            exit $?
            ;;
        *)
            log_error "Unknown command: $1"
            show_help
            exit 1
            ;;
    esac
done

# If no command provided, show help
show_help
