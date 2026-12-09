#!/usr/bin/env bash
set -euo pipefail

ARCH="${1:-$(uname -m)}"
case "$ARCH" in
  arm64|aarch64) ARCH="arm64" ;;
  x86_64|amd64) ARCH="amd64" ;;
  *) echo "Unsupported arch: $ARCH" >&2; exit 1 ;;
esac

REPO_ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$REPO_ROOT"

VERSION="${VERSION:-$(sed -n 's/^var Version = "\([^"]*\)"/\1/p' cmd/handraw-mark/main.go | head -n1)}"
CLEAN_VER="${VERSION#v}"
OUT_DIR="${OUT_DIR:-$REPO_ROOT/dist}"
mkdir -p "$OUT_DIR"
OUT_DIR="$(cd "$OUT_DIR" && pwd)"
STAGE="$OUT_DIR/macos-$ARCH"
APP_BUNDLE="$STAGE/手绘图注.app"

rm -rf "$STAGE"
mkdir -p "$APP_BUNDLE/Contents/MacOS" "$APP_BUNDLE/Contents/Resources"

export GOOS=darwin
export GOARCH="$ARCH"
export CGO_ENABLED=1
if [[ "$ARCH" == "amd64" ]]; then
  export CGO_CFLAGS="-arch x86_64"
  export CGO_LDFLAGS="-arch x86_64"
else
  export CGO_CFLAGS="-arch arm64"
  export CGO_LDFLAGS="-arch arm64"
fi

echo "==> Building handraw-mark for darwin/$ARCH (v$CLEAN_VER)"
go build -trimpath -ldflags "-s -w -X main.Version=$CLEAN_VER" -o "$APP_BUNDLE/Contents/MacOS/handraw-mark" ./cmd/handraw-mark

cp packaging/macos/handraw-mark.icns "$APP_BUNDLE/Contents/Resources/handraw-mark.icns"
sed "s/__VERSION__/$CLEAN_VER/g" packaging/macos/Info.plist > "$APP_BUNDLE/Contents/Info.plist"

if command -v codesign >/dev/null 2>&1; then
  codesign --force --deep --sign - "$APP_BUNDLE"
fi

ZIP_OUT="$OUT_DIR/handraw-mark-darwin-$ARCH.zip"
rm -f "$ZIP_OUT"
(cd "$STAGE" && ditto -c -k --keepParent "手绘图注.app" "$ZIP_OUT")
echo "==> Packaged $ZIP_OUT"
