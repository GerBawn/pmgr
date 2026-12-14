#!/usr/bin/env bash
# Assemble ProjectManager.app on macOS. Expects:
#   DIST_DIR          output directory (default: dist)
#   PMGR_ARM64        path to darwin/arm64 pmgr (optional if building)
#   PMGR_AMD64        path to darwin/amd64 pmgr (optional if building)
#   APP_ARM64         path to arm64 ProjectManager executable
#   APP_AMD64         path to amd64 ProjectManager executable (optional)
#   SKIP_GO_BUILD=1   skip building Go (use PMGR_* paths)
#   SKIP_SWIFT_BUILD=1 skip swift build (use APP_* paths)
#   SKIP_PKG=1        skip .pkg (still builds app / zip / dmg)
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
DIST="${DIST_DIR:-$ROOT/dist}"
APP_NAME="ProjectManager"
VERSION="${VERSION:-0.1.1}"
APP_ROOT="$DIST/$APP_NAME.app"
CONTENTS="$APP_ROOT/Contents"
MACOS_DIR="$CONTENTS/MacOS"
RES_DIR="$CONTENTS/Resources"
PKG_ID="local.pmgr.ProjectManager"

if [[ "$(uname -s)" != "Darwin" ]]; then
  echo "package-macos.sh must run on macOS (needs lipo/codesign/ditto/hdiutil/pkgbuild)" >&2
  exit 1
fi

echo "==> Packaging $APP_NAME.app v$VERSION"
rm -rf "$APP_ROOT"
mkdir -p "$MACOS_DIR" "$RES_DIR" "$DIST"

# --- Go CLI (universal preferred) ---
PMGR_OUT="$RES_DIR/pmgr"
if [[ "${SKIP_GO_BUILD:-}" != "1" ]]; then
  echo "==> Building Go CLI for darwin/arm64 and darwin/amd64"
  mkdir -p "$DIST/go"
  (
    cd "$ROOT"
    CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o "$DIST/go/pmgr-arm64" ./cmd/pmgr
    CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o "$DIST/go/pmgr-amd64" ./cmd/pmgr
  )
  lipo -create -output "$PMGR_OUT" "$DIST/go/pmgr-arm64" "$DIST/go/pmgr-amd64"
else
  if [[ -n "${PMGR_ARM64:-}" && -n "${PMGR_AMD64:-}" ]]; then
    lipo -create -output "$PMGR_OUT" "$PMGR_ARM64" "$PMGR_AMD64"
  elif [[ -n "${PMGR_BIN:-}" ]]; then
    cp "$PMGR_BIN" "$PMGR_OUT"
  else
    echo "SKIP_GO_BUILD=1 but no PMGR_ARM64+PMGR_AMD64 or PMGR_BIN" >&2
    exit 1
  fi
fi
chmod +x "$PMGR_OUT"

# --- Swift menu bar app ---
SWIFT_BIN=""
if [[ "${SKIP_SWIFT_BUILD:-}" != "1" ]]; then
  echo "==> Building Swift app (release)"
  (
    cd "$ROOT/macos/ProjectManager"
    swift build -c release
  )
  SWIFT_BIN="$ROOT/macos/ProjectManager/.build/release/ProjectManager"
  # SPM may put binary under .build/<triple>/release/
  if [[ ! -x "$SWIFT_BIN" ]]; then
    SWIFT_BIN="$(find "$ROOT/macos/ProjectManager/.build" -type f -name ProjectManager -path '*/release/*' | head -1)"
  fi
  if [[ -z "$SWIFT_BIN" || ! -x "$SWIFT_BIN" ]]; then
    echo "Swift build produced no ProjectManager binary" >&2
    exit 1
  fi
  cp "$SWIFT_BIN" "$MACOS_DIR/ProjectManager"
else
  if [[ -n "${APP_ARM64:-}" && -n "${APP_AMD64:-}" ]]; then
    lipo -create -output "$MACOS_DIR/ProjectManager" "$APP_ARM64" "$APP_AMD64"
  elif [[ -n "${APP_BIN:-}" ]]; then
    cp "$APP_BIN" "$MACOS_DIR/ProjectManager"
  else
    echo "SKIP_SWIFT_BUILD=1 but no APP_ARM64+APP_AMD64 or APP_BIN" >&2
    exit 1
  fi
fi
chmod +x "$MACOS_DIR/ProjectManager"

# --- Info.plist (version from VERSION) ---
cp "$ROOT/macos/ProjectManager/Resources/Info.plist" "$CONTENTS/Info.plist"
/usr/libexec/PlistBuddy -c "Set :CFBundleShortVersionString $VERSION" "$CONTENTS/Info.plist"
/usr/libexec/PlistBuddy -c "Set :CFBundleVersion $VERSION" "$CONTENTS/Info.plist"

# Optional: PkgInfo
echo -n 'APPL????' > "$CONTENTS/PkgInfo"

# --- Ad-hoc codesign ---
echo "==> Ad-hoc codesign"
codesign --force --deep --sign - "$APP_ROOT"
codesign --verify --verbose=2 "$APP_ROOT" || true

# --- Zip ---
ZIP="$DIST/$APP_NAME-$VERSION-macos.zip"
echo "==> Creating $ZIP"
(
  cd "$DIST"
  rm -f "$ZIP"
  ditto -c -k --keepParent "$APP_NAME.app" "$(basename "$ZIP")"
)

# --- DMG (drag to Applications) ---
DMG="$DIST/$APP_NAME-$VERSION-macos.dmg"
echo "==> Creating $DMG"
DMG_STAGE="$DIST/dmg-stage"
rm -rf "$DMG_STAGE" "$DMG"
mkdir -p "$DMG_STAGE"
cp -R "$APP_ROOT" "$DMG_STAGE/"
ln -s /Applications "$DMG_STAGE/Applications"
hdiutil create -volname "$APP_NAME" -srcfolder "$DMG_STAGE" -ov -format UDZO "$DMG"
rm -rf "$DMG_STAGE"

# --- PKG (installs app + links CLI into /usr/local/bin) ---
PKG="$DIST/$APP_NAME-$VERSION-macos.pkg"
if [[ "${SKIP_PKG:-}" == "1" ]]; then
  echo "==> Skipping pkg (SKIP_PKG=1)"
  PKG=""
else
  echo "==> Creating $PKG"
  PKG_ROOT="$DIST/pkg-root"
  PKG_SCRIPTS="$DIST/pkg-scripts"
  rm -rf "$PKG_ROOT" "$PKG_SCRIPTS" "$PKG"
  mkdir -p "$PKG_ROOT/Applications" "$PKG_SCRIPTS"
  cp -R "$APP_ROOT" "$PKG_ROOT/Applications/"
  cp "$ROOT/scripts/pkg/postinstall" "$PKG_SCRIPTS/postinstall"
  chmod 755 "$PKG_SCRIPTS/postinstall"
  pkgbuild \
    --root "$PKG_ROOT" \
    --scripts "$PKG_SCRIPTS" \
    --identifier "$PKG_ID" \
    --version "$VERSION" \
    --install-location "/" \
    "$PKG"
  rm -rf "$PKG_ROOT" "$PKG_SCRIPTS"
fi

echo "==> Done"
echo "APP=$APP_ROOT"
echo "ZIP=$ZIP"
echo "DMG=$DMG"
[[ -n "$PKG" ]] && echo "PKG=$PKG"
ls -lh "$APP_ROOT/Contents/MacOS/ProjectManager" "$APP_ROOT/Contents/Resources/pmgr" "$ZIP" "$DMG"
[[ -n "$PKG" ]] && ls -lh "$PKG"
file "$APP_ROOT/Contents/MacOS/ProjectManager" "$APP_ROOT/Contents/Resources/pmgr"
