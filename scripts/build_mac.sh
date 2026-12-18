#!/bin/zsh
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
APP="$ROOT/build/MacSwitch.app"
BIN="$ROOT/build/bin"
mkdir -p "$BIN" "$ROOT/dist"
rm -rf "$APP"
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"

SOURCES=("$ROOT/mac/Sources/"*.swift)
COMMON_FLAGS=(-O -target)
FRAMEWORKS=(-framework AppKit -framework ApplicationServices -framework ServiceManagement)

echo "Building arm64..."
swiftc "${COMMON_FLAGS[@]}" arm64-apple-macos13.0 "${FRAMEWORKS[@]}" -o "$BIN/MacSwitch-arm64" "${SOURCES[@]}"

echo "Building x86_64..."
if swiftc "${COMMON_FLAGS[@]}" x86_64-apple-macos13.0 "${FRAMEWORKS[@]}" -o "$BIN/MacSwitch-x86_64" "${SOURCES[@]}"; then
    lipo -create "$BIN/MacSwitch-arm64" "$BIN/MacSwitch-x86_64" -output "$APP/Contents/MacOS/MacSwitch"
else
    echo "x86_64 build failed; using arm64 only."
    cp "$BIN/MacSwitch-arm64" "$APP/Contents/MacOS/MacSwitch"
fi

cp "$ROOT/mac/Info.plist" "$APP/Contents/Info.plist"
printf 'APPL????' > "$APP/Contents/PkgInfo"
cp "$ROOT/assets/AppIcon.icns" "$APP/Contents/Resources/AppIcon.icns"

xattr -cr "$APP" 2>/dev/null || true
codesign --force --deep --sign - "$APP"
codesign --verify --deep --strict "$APP"
echo "Built $APP"
lipo -info "$APP/Contents/MacOS/MacSwitch"
