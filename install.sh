#!/usr/bin/env bash
# Installs or updates lserve into ~/.local/bin (override with INSTALL_DIR).
set -euo pipefail

REPO="EstebanForge/lite-serve"
DEST="${INSTALL_DIR:-$HOME/.local/bin}"
BIN="$DEST/lserve"

os="$(uname -s | tr '[:upper:]' '[:lower:]')"
arch="$(uname -m)"
case "$os-$arch" in
  linux-x86_64)  asset="lserve-linux-amd64.zip" ;;
  linux-aarch64) asset="lserve-linux-arm64.zip" ;;
  darwin-*)      asset="lserve-macos-universal.zip" ;;
  *)
    echo "unsupported platform: $os-$arch (linux-amd64, linux-arm64, darwin)" >&2
    exit 1
    ;;
esac

mkdir -p "$DEST"

# latest/download resolves the release without an API request, so
# unauthenticated API rate limits cannot break installation.
url="https://github.com/$REPO/releases/latest/download/$asset"
tmp_zip="$TMPDIR/lserve.zip"
curl -fsSL "$url" -o "$tmp_zip"
tmp_dir="$TMPDIR/lserve-install"
rm -rf "$tmp_dir"
mkdir -p "$tmp_dir"
unzip -q "$tmp_zip" -d "$tmp_dir"
tmp="$tmp_dir/lserve"
[[ -f "$tmp" ]] || { echo "binary lserve not found in $asset" >&2; exit 1; }
chmod +x "$tmp"
mv -f "$tmp" "$BIN"
rm -rf "$tmp_dir" "$tmp_zip"
echo "installed $BIN (latest, $asset)"

# Prove which build landed: version includes the build timestamp.
"$BIN" version || true

case ":$PATH:" in
  *":$DEST:"*) ;;
  *) echo "note: $DEST is not on your PATH" ;;
esac
