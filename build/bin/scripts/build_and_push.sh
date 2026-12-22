#!/usr/bin/env bash
set -euo pipefail

export PATH="/opt/homebrew/bin:/usr/local/bin:$HOME/go/bin:$PATH"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../../.." && pwd)"
BUILD_OUT="$REPO_ROOT/bin"
BIN_DIR="$REPO_ROOT/build/bin"

COMMIT_MSG="${1:-chore: rebuild macOS and Windows binaries}"

for cmd in wails3 zip unzip ditto git; do
  if ! command -v "$cmd" >/dev/null 2>&1; then
    echo "Error: '$cmd' is required but not found in PATH." >&2
    exit 1
  fi
done

cd "$REPO_ROOT"

mkdir -p "$BIN_DIR/macOS" "$BIN_DIR/Windows" "$BIN_DIR/Windows-arm"

echo "==> Building macOS (darwin/universal)..."
wails3 task darwin:package:universal
rm -f "$BIN_DIR/macOS/AccordBible.zip"
ditto -c -k --keepParent "$BUILD_OUT/AccordBible.app" "$BIN_DIR/macOS/AccordBible.zip"
unzip -tq "$BIN_DIR/macOS/AccordBible.zip"

echo "==> Building Windows (windows/amd64)..."
wails3 task windows:build ARCH=amd64
rm -f "$BIN_DIR/Windows/AccordBible.exe.zip"
(cd "$BUILD_OUT" && zip -q "$BIN_DIR/Windows/AccordBible.exe.zip" AccordBible.exe)
unzip -tq "$BIN_DIR/Windows/AccordBible.exe.zip"

echo "==> Building Windows (windows/arm64)..."
wails3 task windows:build ARCH=arm64
rm -f "$BIN_DIR/Windows-arm/AccordBible.exe.zip"
(cd "$BUILD_OUT" && zip -q "$BIN_DIR/Windows-arm/AccordBible.exe.zip" AccordBible.exe)
unzip -tq "$BIN_DIR/Windows-arm/AccordBible.exe.zip"

echo "==> Staging, committing, and pushing archives..."
git add \
  build/bin/macOS/AccordBible.zip \
  build/bin/Windows/AccordBible.exe.zip \
  build/bin/Windows-arm/AccordBible.exe.zip

if git diff --cached --quiet; then
  echo "No changes to the binary archives; skipping commit and push."
  exit 0
fi

git commit -m "$COMMIT_MSG"
git push

echo "==> Done!"
