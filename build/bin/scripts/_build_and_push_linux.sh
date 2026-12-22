#!/usr/bin/env bash
set -euo pipefail

if [[ $# -lt 2 ]]; then
  echo "Usage: $0 <arch> <output-subdir> [commit-message]" >&2
  exit 1
fi

ARCH="$1"
OUT_SUBDIR="$2"
COMMIT_MSG="${3:-chore: rebuild Linux ($ARCH) binary}"

export PATH="/usr/local/go/bin:$HOME/go/bin:$HOME/.local/bin:/home/linuxbrew/.linuxbrew/bin:/usr/local/bin:$PATH"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../../.." && pwd)"
BUILD_OUT="$REPO_ROOT/bin"
BIN_DIR="$REPO_ROOT/build/bin"
ARCHIVE_REL="build/bin/$OUT_SUBDIR/AccordBible.zip"

for cmd in wails3 zip unzip git; do
  if ! command -v "$cmd" >/dev/null 2>&1; then
    echo "Error: '$cmd' is required but not found in PATH." >&2
    exit 1
  fi
done

cd "$REPO_ROOT"
mkdir -p "$BIN_DIR/$OUT_SUBDIR"

if ! (cd "$REPO_ROOT/frontend" && node -e "require('rollup')" >/dev/null 2>&1); then
  echo "==> Installing Linux frontend dependencies..."
  (cd "$REPO_ROOT/frontend" && npm ci)
fi

EXTRA_TAGS=""
if command -v pkg-config >/dev/null 2>&1 && ! pkg-config --exists webkit2gtk-4.0 && pkg-config --exists webkit2gtk-4.1; then
  EXTRA_TAGS="webkit2_41"
fi

echo "==> Building Linux ($ARCH)..."
if [[ -n "$EXTRA_TAGS" ]]; then
  wails3 task linux:build ARCH="$ARCH" EXTRA_TAGS="$EXTRA_TAGS"
else
  wails3 task linux:build ARCH="$ARCH"
fi

rm -f "$REPO_ROOT/$ARCHIVE_REL"
(cd "$BUILD_OUT" && zip -q "$REPO_ROOT/$ARCHIVE_REL" AccordBible)
unzip -tq "$REPO_ROOT/$ARCHIVE_REL"

echo "==> Staging, committing, and pushing $ARCHIVE_REL..."
git add "$ARCHIVE_REL"

if git diff --cached --quiet; then
  echo "No changes to $ARCHIVE_REL; skipping commit and push."
  exit 0
fi

git commit -m "$COMMIT_MSG"
if [[ -n "${GITHUB_TOKEN:-}" ]]; then
  GIT_TERMINAL_PROMPT=0 git \
    -c credential.helper= \
    -c credential.helper='!f() { if [ "$1" = "get" ]; then printf "username=x-access-token\npassword=%s\n" "$GITHUB_TOKEN"; fi; }; f' \
    push
else
  git push
fi

echo "==> Done!"
