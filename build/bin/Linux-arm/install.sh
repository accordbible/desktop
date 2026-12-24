#!/usr/bin/env bash
set -euo pipefail

BIN_DIR="$HOME/.local/bin"
APP_DIR="$HOME/.local/share/applications"
ICON_DIR="$HOME/.local/share/icons"

ZIP_URL="https://raw.githubusercontent.com/accordbible/desktop/main/build/bin/Linux-arm/AccordBible.zip"
DESKTOP_URL="https://raw.githubusercontent.com/accordbible/desktop/main/build/bin/Linux-arm/AccordBible.desktop"
ICON_URL="https://raw.githubusercontent.com/accordbible/desktop/main/build/appicon.png"

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

download() {
  local url="$1"
  local dest="$2"
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL "$url" -o "$dest"
  elif command -v wget >/dev/null 2>&1; then
    wget -qO "$dest" "$url"
  else
    echo "Error: curl or wget is required to download AccordBible." >&2
    exit 1
  fi
}

if ! command -v unzip >/dev/null 2>&1; then
  echo "Error: unzip is required. Install it with: sudo apt install unzip" >&2
  exit 1
fi

mkdir -p "$BIN_DIR" "$APP_DIR" "$ICON_DIR"

echo "Downloading AccordBible.zip..."
download "$ZIP_URL" "$TMP_DIR/AccordBible.zip"

echo "Extracting AccordBible to $BIN_DIR..."
unzip -oq "$TMP_DIR/AccordBible.zip" -d "$BIN_DIR"
chmod +x "$BIN_DIR/AccordBible"

echo "Installing application icon..."
download "$ICON_URL" "$ICON_DIR/accordbible.png"

echo "Installing desktop entry..."
download "$DESKTOP_URL" "$TMP_DIR/AccordBible.desktop"
rm -f "$APP_DIR/AccordBible.desktop"
sed "s|/home/YOUR_USERNAME|$HOME|g" "$TMP_DIR/AccordBible.desktop" > "$APP_DIR/org.accordbible.desktop.desktop"
chmod +x "$APP_DIR/org.accordbible.desktop.desktop"

if command -v update-desktop-database >/dev/null 2>&1; then
  update-desktop-database "$APP_DIR" >/dev/null 2>&1 || true
fi

echo ""
echo "AccordBible has been installed to: $BIN_DIR/AccordBible"
echo "Desktop entry installed to: $APP_DIR/org.accordbible.desktop.desktop"

case ":$PATH:" in
  *":$BIN_DIR:"*)
    echo "You can launch it from your application menu or by running: AccordBible"
    ;;
  *)
    echo ""
    echo "Notice: $BIN_DIR is not in your PATH."
    echo "Add it to your shell profile to run 'AccordBible' from any terminal:"
    echo "  echo 'export PATH=\"\$HOME/.local/bin:\$PATH\"' >> ~/.bashrc && source ~/.bashrc"
    ;;
esac
