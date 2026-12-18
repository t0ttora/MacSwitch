#!/usr/bin/env python3
"""Convert a square RGBA PNG into a Windows .ico with uncompressed DIB frames."""
import sys

from PIL import Image

src, dst = sys.argv[1], sys.argv[2]
im = Image.open(src).convert("RGBA")
sizes = [(16, 16), (24, 24), (32, 32), (48, 48), (64, 64), (128, 128), (256, 256)]
im.save(dst, format="ICO", sizes=sizes, bitmap_format="bmp")
print("wrote", dst)
