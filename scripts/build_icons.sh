#!/bin/zsh
# Icon pipeline for macOS: draws the mark with CoreGraphics, builds AppIcon.icns
# and (if Pillow is available) assets/icon.ico for Windows.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

swift scripts/make_icon.swift assets/icon_1024.png

rm -rf assets/AppIcon.iconset assets/icon_sizes
mkdir -p assets/AppIcon.iconset assets/icon_sizes
for s in 16 24 32 48 64 128 256 512 1024; do
    sips -z $s $s assets/icon_1024.png --out assets/icon_sizes/icon_$s.png >/dev/null
done

cp assets/icon_sizes/icon_16.png   assets/AppIcon.iconset/icon_16x16.png
cp assets/icon_sizes/icon_32.png   assets/AppIcon.iconset/icon_16x16@2x.png
cp assets/icon_sizes/icon_32.png   assets/AppIcon.iconset/icon_32x32.png
cp assets/icon_sizes/icon_64.png   assets/AppIcon.iconset/icon_32x32@2x.png
cp assets/icon_sizes/icon_128.png  assets/AppIcon.iconset/icon_128x128.png
cp assets/icon_sizes/icon_256.png  assets/AppIcon.iconset/icon_128x128@2x.png
cp assets/icon_sizes/icon_256.png  assets/AppIcon.iconset/icon_256x256.png
cp assets/icon_sizes/icon_512.png  assets/AppIcon.iconset/icon_256x256@2x.png
cp assets/icon_sizes/icon_512.png  assets/AppIcon.iconset/icon_512x512.png
cp assets/icon_sizes/icon_1024.png assets/AppIcon.iconset/icon_512x512@2x.png
iconutil -c icns assets/AppIcon.iconset -o assets/AppIcon.icns

if python3 -c "import PIL" >/dev/null 2>&1; then
    python3 scripts/png_to_ico.py assets/icon_1024.png assets/icon.ico
else
    echo "Pillow yok; assets/icon.ico güncellenmedi. Kur: python3 -m pip install pillow"
fi
