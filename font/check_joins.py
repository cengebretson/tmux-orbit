# /// script
# dependencies = ["fonttools", "pillow"]
# ///
"""Run uv run font/check_joins.py to verify joins in the built Orbit font."""
from itertools import product
from pathlib import Path

from fontTools.ttLib import TTFont
from PIL import Image, ImageDraw, ImageFont

path = Path(__file__).with_name("OrbitSymbols3-Regular.ttf")
font = TTFont(path)
edges = {}
for code in range(0xF5800, 0xF5860):
    name = font.getBestCmap()[code]
    assert font["hmtx"][name][0] == 600
    glyph = font["glyf"][name]
    stroke = glyph.coordinates[:glyph.endPtsOfContours[0] + 1]
    for x in (0, 600):
        edges[code, x] = sorted(y for px, y in stroke if px == x)

pairs = [(0xF5800 + a*8+b, 0xF5800 + b*8+c)
         for a, b, c in product(range(8), repeat=3)]
pairs.extend((0xF5800 + a*8+b, 0xF5840 + b*4+phase)
             for a, b, phase in product(range(8), range(8), range(4)))
for left, right in pairs:
    assert len(edges[left, 600]) == 2
    assert edges[left, 600] == edges[right, 0], (left, right)

# Render each cell independently, as a terminal does. Require visible ink
# on the same scanline at both sides of every seam, including the last dot.
for size in (20, 25, 27, 30, 32, 35, 40):
    face = ImageFont.truetype(str(path), size)
    width = round(face.getlength(chr(0xF5800)))
    ink = {}
    for code in range(0xF5800, 0xF5860):
        cell = Image.new("L", (width, 2*size))
        ImageDraw.Draw(cell).text((0, size), chr(code), 255, font=face, anchor="ls")
        for x in (0, width-1):
            ink[code, x] = {y for y in range(cell.height) if cell.getpixel((x, y)) >= 64}
    for left, right in pairs:
        assert ink[left, width-1] & ink[right, 0], (size, hex(left), hex(right))
print(f"{len(pairs)} joins verified in the outlines and at seven pixel sizes")
