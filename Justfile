default:
    @just --list

# Build binary to bin/lserve
build:
    @mkdir -p bin
    go build -o bin/lserve ./cmd/lserve

# Format Go source code
fmt:
    go fmt ./...

# Vet Go source code
vet:
    go vet ./...

# Run unit tests
test *args:
    go test -short ./... {{args}}

# Run checks (gofmt check, vet, test)
check:
    test -z "$(gofmt -l .)"
    go vet ./...
    go test -short ./...

# Local CI verification gate
ci: check build

# Cross-build all release binaries into dist/
release-build:
    ./scripts/build-release.sh

# Sign darwin release binaries in dist/ (Developer ID; DIST_DIR=... just release-sign)
release-sign:
    ./scripts/sign-release.sh

# Notarize the universal zip and regenerate checksums (DIST_DIR=... just notarize-release)
notarize-release:
    ./scripts/notarize-release.sh

# Full local darwin release pipeline: cross-build, sign, notarize
release-darwin: release-build release-sign notarize-release
