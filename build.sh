#!/bin/bash

# Build script for cwlogs - CloudWatch Logs TUI
# Builds optimized binaries for all supported platforms

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Application info
APP_NAME="cwlogs"
VERSION=$(git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME=$(date -u '+%Y-%m-%d_%H:%M:%S')

# Build flags for optimization
LDFLAGS="-s -w -X main.version=${VERSION} -X main.buildTime=${BUILD_TIME}"

echo -e "${BLUE}Building ${APP_NAME} v${VERSION}${NC}"
echo -e "${BLUE}Build time: ${BUILD_TIME}${NC}"
echo ""

# Clean previous builds
if [ -d "dist" ]; then
    echo -e "${YELLOW}Cleaning previous builds...${NC}"
    rm -rf dist
fi

# Create dist directory
mkdir -p dist

# Platform configurations
# Format: "GOOS GOARCH FOLDER_NAME BINARY_NAME"
PLATFORMS=(
    "windows 386 windows-x86 ${APP_NAME}.exe"
    "windows amd64 windows-x64 ${APP_NAME}.exe"
    "linux 386 linux-x86 ${APP_NAME}"
    "linux amd64 linux-x64 ${APP_NAME}"
    "darwin amd64 darwin-x64 ${APP_NAME}"
    "darwin arm64 darwin-arm64 ${APP_NAME}"
)

# Build for each platform
for platform in "${PLATFORMS[@]}"; do
    platform_split=($platform)
    GOOS=${platform_split[0]}
    GOARCH=${platform_split[1]}
    FOLDER=${platform_split[2]}
    BINARY=${platform_split[3]}

    echo -e "${YELLOW}Building for ${GOOS}/${GOARCH}...${NC}"

    # Create platform directory
    mkdir -p "dist/${FOLDER}"

    # Build binary
    CGO_ENABLED=0 GOOS=${GOOS} GOARCH=${GOARCH} go build \
        -ldflags="${LDFLAGS}" \
        -o "dist/${FOLDER}/${BINARY}" \
        .

    if [ $? -eq 0 ]; then
        # Get file size
        if [[ "$OSTYPE" == "darwin"* ]]; then
            SIZE=$(stat -f%z "dist/${FOLDER}/${BINARY}")
        else
            SIZE=$(stat -c%s "dist/${FOLDER}/${BINARY}")
        fi
        SIZE_MB=$(echo "scale=1; ${SIZE}/1024/1024" | bc)
        echo -e "${GREEN}✓ ${FOLDER}/${BINARY} (${SIZE_MB}MB)${NC}"
    else
        echo -e "${RED}✗ Failed to build for ${GOOS}/${GOARCH}${NC}"
        exit 1
    fi
done

echo ""
echo -e "${GREEN}Build completed successfully!${NC}"
echo ""
echo -e "${BLUE}Available binaries:${NC}"
find dist -name "${APP_NAME}*" -exec ls -lah {} \; | awk '{print "  " $9 " (" $5 ")"}'

echo ""
echo -e "${BLUE}To run on different platforms:${NC}"
echo -e "  ${YELLOW}Windows:${NC} dist/windows-x64/${APP_NAME}.exe"
echo -e "  ${YELLOW}Linux:${NC}   dist/linux-x64/${APP_NAME}"
echo -e "  ${YELLOW}macOS:${NC}   dist/darwin-arm64/${APP_NAME} (Apple Silicon)"
echo -e "  ${YELLOW}macOS:${NC}   dist/darwin-x64/${APP_NAME} (Intel)"

echo ""
echo -e "${BLUE}Prerequisites:${NC} AWS credentials configured"
echo -e "${BLUE}Permissions needed:${NC} logs:DescribeLogGroups, logs:DescribeLogStreams, logs:GetLogEvents"
