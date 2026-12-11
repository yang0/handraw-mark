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
  export CGO_CFLAGS="-arch x86_64 -mmacosx-version-min=11.0"
  export CGO_LDFLAGS="-arch x86_64 -mmacosx-version-min=11.0"
else
  export CGO_CFLAGS="-arch arm64 -mmacosx-version-min=11.0"
  export CGO_LDFLAGS="-arch arm64 -mmacosx-version-min=11.0"
fi

echo "==> Building handraw-mark for darwin/$ARCH (v$CLEAN_VER)"
go build -trimpath -ldflags "-s -w -X main.Version=$CLEAN_VER" -o "$APP_BUNDLE/Contents/MacOS/handraw-mark" ./cmd/handraw-mark
chmod +x "$APP_BUNDLE/Contents/MacOS/handraw-mark"

cp packaging/macos/handraw-mark.icns "$APP_BUNDLE/Contents/Resources/handraw-mark.icns"
sed "s/__VERSION__/$CLEAN_VER/g" packaging/macos/Info.plist > "$APP_BUNDLE/Contents/Info.plist"

SIGN_TMP="${RUNNER_TEMP:-/tmp}"
KEYCHAIN_PATH="$SIGN_TMP/handraw-mark-signing-$$.keychain-db"
CERT_PATH="$SIGN_TMP/handraw-mark-cert-$$.p12"
USE_DEV_ID="false"

cleanup_signing() {
  rm -f "$CERT_PATH"
  if [[ -f "$KEYCHAIN_PATH" ]]; then
    security delete-keychain "$KEYCHAIN_PATH" >/dev/null 2>&1 || true
  fi
}
trap cleanup_signing EXIT

if [[ -n "${APPLE_SIGN_CERT_P12_BASE64:-}" && -n "${APPLE_SIGN_CERT_PASSWORD:-}" && -n "${APPLE_SIGN_IDENTITY:-}" ]]; then
  echo "==> Configuring Apple Developer ID signing keychain..."
  printf '%s' "$APPLE_SIGN_CERT_P12_BASE64" | base64 --decode > "$CERT_PATH"
  KC_PASS="$(openssl rand -hex 24)"
  security create-keychain -p "$KC_PASS" "$KEYCHAIN_PATH"
  security set-keychain-settings -lut 21600 "$KEYCHAIN_PATH"
  security unlock-keychain -p "$KC_PASS" "$KEYCHAIN_PATH"
  security import "$CERT_PATH" -P "$APPLE_SIGN_CERT_PASSWORD" -A -t cert -f pkcs12 -k "$KEYCHAIN_PATH"
  security list-keychain -d user -s "$KEYCHAIN_PATH"
  security set-key-partition-list -S apple-tool:,apple:,codesign: -s -k "$KC_PASS" "$KEYCHAIN_PATH" >/dev/null
  USE_DEV_ID="true"
fi

xattr -cr "$APP_BUNDLE" >/dev/null 2>&1 || true

if [[ "$USE_DEV_ID" == "true" ]]; then
  echo "==> Signing $APP_BUNDLE with Developer ID ($APPLE_SIGN_IDENTITY)..."
  codesign --force --deep --options runtime --timestamp \
    --entitlements packaging/macos/entitlements.plist \
    --sign "$APPLE_SIGN_IDENTITY" "$APP_BUNDLE"
  codesign --verify --deep --strict --verbose=2 "$APP_BUNDLE"

  if [[ -n "${APPLE_NOTARY_APPLE_ID:-}" && -n "${APPLE_NOTARY_PASSWORD:-}" && -n "${APPLE_TEAM_ID:-}" ]]; then
    echo "==> Submitting $APP_BUNDLE for Apple notarization..."
    NOTARY_ZIP="$SIGN_TMP/handraw-mark-notary-$$.zip"
    rm -f "$NOTARY_ZIP"
    (cd "$STAGE" && ditto -c -k --keepParent "手绘图注.app" "$NOTARY_ZIP")
    xcrun notarytool submit "$NOTARY_ZIP" \
      --apple-id "$APPLE_NOTARY_APPLE_ID" \
      --password "$APPLE_NOTARY_PASSWORD" \
      --team-id "$APPLE_TEAM_ID" \
      --wait
    rm -f "$NOTARY_ZIP"
    xcrun stapler staple "$APP_BUNDLE"
    spctl --assess --type execute --verbose=2 "$APP_BUNDLE"
  fi
elif command -v codesign >/dev/null 2>&1; then
  echo "==> Sealing $APP_BUNDLE with verified ad-hoc signature (Apple Silicon M1-M6 / macOS 15+ / 26)..."
  codesign --force --deep --sign - "$APP_BUNDLE"
  codesign --verify --deep --strict --verbose=2 "$APP_BUNDLE"
fi

ZIP_OUT="$OUT_DIR/handraw-mark-darwin-$ARCH.zip"
rm -f "$ZIP_OUT"
(cd "$STAGE" && ditto -c -k --keepParent "手绘图注.app" "$ZIP_OUT")
echo "==> Packaged $ZIP_OUT"
