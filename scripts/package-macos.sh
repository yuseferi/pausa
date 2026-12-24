#!/usr/bin/env bash
# Package a pre-built macOS binary (build/bin/ruhzeit) into build/bin/ruhzeit.app.
# Usage: scripts/package-macos.sh [version]
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

VERSION="${1:-dev}"
BIN="build/bin/ruhzeit"
APP="build/bin/ruhzeit.app"
ICON="build/darwin/icons.icns"

[[ -f "$BIN" ]] || { echo "error: missing $BIN; build the binary first" >&2; exit 1; }

if [[ ! -f "$ICON" ]]; then
  if command -v wails3 >/dev/null 2>&1; then
    mkdir -p build/darwin
    wails3 generate icons -input build/appicon.png -macfilename "$ICON" >/dev/null 2>&1 || true
  fi
fi
[[ -f "$ICON" ]] || { echo "error: missing $ICON; run 'wails3 generate icons' first" >&2; exit 1; }

rm -rf "$APP"
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"
cp "$BIN" "$APP/Contents/MacOS/ruhzeit"
cp build/darwin/Info.plist "$APP/Contents/Info.plist"
cp "$ICON" "$APP/Contents/Resources/icons.icns"

if [[ "$VERSION" != "dev" && -n "$VERSION" ]]; then
  /usr/libexec/PlistBuddy -c "Set :CFBundleShortVersionString $VERSION" \
    -c "Set :CFBundleVersion $VERSION" "$APP/Contents/Info.plist" >/dev/null 2>&1 || true
fi

# Ad-hoc sign so the bundle is runnable locally. Real Developer ID signing and
# notarization are handled by scripts/sign-notarize.sh when configured.
codesign --force --deep --sign - "$APP" >/dev/null 2>&1 || true
codesign --verify --deep --strict "$APP" >/dev/null 2>&1 || true

echo "Packaged $APP (v$VERSION)"
