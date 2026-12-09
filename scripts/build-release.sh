#!/usr/bin/env bash
# Cross-build all release binaries into dist/ (pure Go; CGO off).
set -euo pipefail
cd "$(dirname "$0")/.."

DIST_DIR="${DIST_DIR:-dist}"
BUILD_TIME="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
mkdir -p "${DIST_DIR}"

for target in darwin/arm64 darwin/amd64 linux/amd64 linux/arm64; do
	os=${target%/*}
	arch=${target#*/}
	echo "== build lserve-${os}-${arch}"
	CGO_ENABLED=0 GOOS=${os} GOARCH=${arch} \
		go build -ldflags "-s -w -X main.buildTime=${BUILD_TIME}" -trimpath \
		-o "${DIST_DIR}/lserve-${os}-${arch}" ./cmd/lserve
done
chmod +x "${DIST_DIR}"/lserve-*
