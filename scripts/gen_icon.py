#!/usr/bin/env python3
"""Rebuild assets/icon.ico (16/20/24/32/48/64/256) from assets/icon-256.png."""
from __future__ import annotations

import io
import struct
import sys
from pathlib import Path

from PIL import Image

ROOT = Path(__file__).resolve().parents[1]
SIZES = (16, 20, 24, 32, 48, 64, 256)


def write_ico(path: Path, images: list[Image.Image]) -> None:
    blobs: list[bytes] = []
    for im in images:
        buf = io.BytesIO()
        im.convert("RGBA").save(buf, format="PNG")
        blobs.append(buf.getvalue())
    offset = 6 + 16 * len(images)
    data = bytearray(struct.pack("<HHH", 0, 1, len(images)))
    for im, blob in zip(images, blobs):
        w, h = im.size
        data += struct.pack(
            "<BBBBHHII",
            0 if w >= 256 else w,
            0 if h >= 256 else h,
            0, 0, 1, 32, len(blob), offset,
        )
        offset += len(blob)
    for blob in blobs:
        data += blob
    path.write_bytes(data)


def main() -> int:
    src = ROOT / "assets" / "icon-256.png"
    im = Image.open(src).convert("RGBA")
    frames = [im.resize((s, s), Image.Resampling.LANCZOS) if im.size != (s, s) else im for s in SIZES]
    frames[SIZES.index(32)].save(ROOT / "assets" / "icon-32.png", format="PNG", optimize=True)
    dest = ROOT / "assets" / "icon.ico"
    write_ico(dest, frames)
    print(f"wrote {dest} ({dest.stat().st_size} bytes)")
    return 0


if __name__ == "__main__":
    sys.exit(main())
