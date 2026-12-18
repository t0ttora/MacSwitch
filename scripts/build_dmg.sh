#!/bin/zsh
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
APP="$ROOT/build/MacSwitch.app"
STAGE="$ROOT/build/dmg"
DMG="$ROOT/dist/MacSwitch.dmg"

if [[ ! -d "$APP" ]]; then
    "$ROOT/scripts/build_mac.sh"
fi

rm -rf "$STAGE"
mkdir -p "$STAGE"
cp -R "$APP" "$STAGE/MacSwitch.app"
ln -s /Applications "$STAGE/Applications"
cp "$ROOT/mac/DMG-Okun-Beni.txt" "$STAGE/Oku-Beni.txt"

rm -f "$DMG"
hdiutil create -volname "MacSwitch" -srcfolder "$STAGE" -ov -format UDZO -quiet "$DMG"
echo "Built $DMG"
ls -lh "$DMG"
