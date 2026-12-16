# /// script
# requires-python = ">=3.10"
# dependencies = ["fonttools==4.69.1", "pillow==13.0.0"]
# ///
"""Build original one-cell Orbit glyphs. Run with uv run font/build.py."""
from pathlib import Path

from fontTools.fontBuilder import FontBuilder
from fontTools.pens.ttGlyphPen import TTGlyphPen
from fontTools.ttLib import TTFont
from PIL import Image, ImageDraw

ROOT = Path(__file__).resolve().parent
BASE = 0xF5000
pixels = {}
faces = "think blink left right curious focus smile grin excited wink sleep dream surprise love loading spark".split()


def canvas(name):
    image = Image.new("1", (13, 17))
    pixels[name] = image
    return ImageDraw.Draw(image)


for face in faces:
    d = canvas(face)
    # A floating faceplate, headphone pads and a two-pixel antenna light.
    x = {"left": 4, "right": 8, "curious": 8}.get(face, 6)
    d.line((6, 4, x, 2), 1)
    d.rectangle((x-1, 1, x+1, 2), 1)
    d.rounded_rectangle((1, 4, 11, 14), radius=2, fill=1)
    d.rectangle((0, 7, 12, 11), 1)
    d.rounded_rectangle((2, 6, 10, 12), radius=1, fill=0)
    for i, cx in enumerate((4, 8)):
        cx += {"left": -1, "right": 1}.get(face, 0)
        if face in ("blink", "sleep", "dream") or (face == "wink" and i):
            d.line((cx-1, 9, cx+1, 9), 1)
        elif face in ("smile", "grin", "excited", "wink"):
            d.line((cx-1, 9, cx, 8, cx+1, 9), 1)
        elif face == "focus":
            y = 8 if i else 7
            d.line((cx-1, y, cx+1, 15-y), 1)
            d.point((cx, 9), 1)
        elif face == "love":
            d.line((cx-1, 7, cx, 8, cx+1, 7), 1)
            d.line((cx-1, 8, cx, 9, cx+1, 8), 1)
        elif face == "spark":
            d.line((cx-1, 8, cx+1, 8), 1)
            d.line((cx, 7, cx, 9), 1)
        elif face != "loading":
            d.line((cx, 7 if face != "curious" or i else 9, cx, 9), 1)
    if face in ("grin", "excited", "love", "spark"):
        d.line((5, 10, 6, 11, 7, 10), 1)
    if face in ("surprise", "dream"):
        d.rectangle((6, 10, 7, 11), 1)
    if face == "loading":
        d.point([(3, 9), (6, 9), (9, 9)], 1)
    if face in ("excited", "spark"):
        d.line((1, 1, 2, 2), 1)
        d.line((10, 2, 11, 1), 1)

# Each entry is a series of paths on a 13-column grid, offset two rows down.
# Prefix a path with + to fill it, or - to knock out its interior.
paths = {
    "orbit": "6,1 9,2 11,5 11,7 9,10 6,11 3,10 1,7 1,5 3,2 6,1;0,10 0,8 12,4 12,2;+5,5 7,5 7,7 5,7",
    "overview": "+1,1 5,1 5,6 1,6;+7,1 11,1 11,4 7,4;+1,8 5,8 5,11 1,11;+7,6 11,6 11,11 7,11",
    "terminal": "0,1 12,1 12,11 0,11 0,1;2,4 4,6 2,8;6,8 9,8",
    "agents": "2,4 3,2 5,2 6,4 5,6 3,6 2,4;0,11 0,9 2,8 6,8 8,9 8,11;8,2 10,2 11,4 10,6 8,6;10,8 12,9 12,11",
    "history": "0,2 0,5 3,5;0,5 3,2 6,1 9,2 11,4 11,8 9,10 6,11 3,10 1,8;6,3 6,6 8,8",
    "search": "1,4 2,2 4,1 6,1 8,2 9,4 9,6 8,8 6,9 4,9 2,8 1,6 1,4;8,8 12,12;8,9 11,12",
    "input": "+6,0 10,0 7,5 11,5 3,12 5,7 1,7",
    "blocked": "6,0 12,11 0,11 6,0;6,4 6,7;6,9 6,9",
    "review": "0,6 3,3 6,2 9,3 12,6 9,9 6,10 3,9 0,6;+5,5 7,5 7,7 5,7",
    "done": "+0,6 2,5 5,8 11,1 12,3 5,11",
    "idle": "2,5 4,3 8,3 10,5 10,7 8,9 4,9 2,7 2,5",
    "snoozed": "1,7 5,7 1,11 5,11;6,1 11,1 6,6 11,6",
    "pin": "+6,0 8,4 12,4 9,7 10,12 6,9 2,12 3,7 0,4 4,4",
    "folder": "0,2 4,2 6,4 12,4 12,11 0,11 0,2;0,5 12,5",
    "branch": "3,1 3,11;3,8 8,6 9,2;2,0 4,0 4,2 2,2 2,0;8,1 10,1 10,3 8,3 8,1;2,10 4,10 4,12 2,12 2,10",
    "session": "1,1 11,1 11,5 1,5 1,1;1,7 11,7 11,11 1,11 1,7;3,3 4,3;3,9 4,9",
    "window": "0,1 12,1 12,11 0,11 0,1;0,4 12,4;2,2 2,2",
    "split": "0,1 12,1 12,11 0,11 0,1;6,1 6,11",
    "preview": "0,1 12,1 12,11 0,11 0,1;+8,3 10,3 10,9 8,9",
    "rename": "1,11 2,7 9,0 12,3 5,10 1,11;7,2 10,5;2,7 5,10;7,11 12,11",
    "ticket": "0,2 12,2 12,4 10,6 12,8 12,10 0,10 0,8 2,6 0,4 0,2;7,3 7,4;7,6 7,6;7,8 7,9",
    "jump": "11,2 11,8 1,8;4,5 1,8 4,11",
    "resume": "+3,1 11,6 3,11",
    "close": "2,2 10,10;10,2 2,10",
    "detach": "6,1 1,1 1,11 6,11;5,6 12,6;9,3 12,6 9,9",
    "claude": "6,0 6,12;0,6 12,6;2,2 10,10;10,2 2,10",
    "expand": "3,4 6,7 9,4;3,5 6,8 9,5",
    "collapse": "4,2 8,6 4,10;5,2 9,6 5,10",
    "help": "3,3 4,1 8,1 10,3 10,5 6,7 6,8;6,10 6,11",
    "copy": "4,4 11,4 11,12 4,12 4,4;1,9 1,1 8,1",
    "waiting": "+6,1 11,6 6,11 1,6",
    "working": "+6,0 7,4 12,6 7,8 6,12 5,8 0,6 5,4",
}
for name, drawing in paths.items():
    d = canvas(name)
    for path in drawing.split(";"):
        points = [(int(x), int(y)+2) for x,y in
                  (pair.split(",") for pair in path.lstrip("+-").split())]
        if path.startswith(("+", "-")):
            d.polygon(points, fill=int(path.startswith("+")))
        else:
            d.line(points, 1)


def glyph(image):
    pen = TTGlyphPen(None)
    # One horizontal run per contour keeps all edges on the same grid.
    for y in range(17):
        start = None
        for x in range(14):
            if x < 13 and image.getpixel((x, y)):
                if start is None:
                    start = x
            elif start is not None:
                left, right = 24+start*48, 24+x*48
                top = 768-y*48
                pen.moveTo((left, top))
                pen.lineTo((right, top))
                pen.lineTo((right, top-48))
                pen.lineTo((left, top-48))
                pen.closePath()
                start = None
    return pen.glyph()


assert len(pixels) == 48
fb = FontBuilder(1000, isTTF=True)
fb.font.recalcTimestamp = False
fb.font["head"].created = fb.font["head"].modified = 3800000000
fb.setupGlyphOrder([".notdef", *pixels])
fb.setupCharacterMap({BASE+i: n for i,n in enumerate(pixels)})
glyphs = {".notdef": glyph(pixels["close"]), **{n:glyph(im) for n,im in pixels.items()}}
fb.setupGlyf(glyphs)
fb.setupHorizontalMetrics({n:(672,g.xMin) for n,g in glyphs.items()})
fb.setupHorizontalHeader(ascent=900, descent=-200)
fb.setupNameTable(dict(familyName="Orbit Symbols",styleName="Regular",
    uniqueFontIdentifier="Orbit Symbols 1.000", fullName="Orbit Symbols Regular",
    psName="OrbitSymbols-Regular", version="Version 1.000"))
fb.setupOS2(sTypoAscender=900, sTypoDescender=-200, usWinAscent=900, usWinDescent=200)
fb.setupPost(isFixedPitch=1)
target = ROOT / "OrbitSymbols-Regular.ttf"
fb.save(target)
with TTFont(target) as font:
    assert list(font.getBestCmap()) == list(range(BASE, BASE+48))
    assert all(font["glyf"][g].numberOfContours > 0 for g in pixels)
    print(target, len(pixels), "glyphs")

# This optional preset goes before the tmux-attention entry point.
def symbol(name):
    return chr(BASE + list(pixels).index(name))


cycle = [
    ("think", 7), ("blink", 1), ("think", 2),
    ("left", 3), ("think", 2), ("right", 3), ("think", 2),
    ("curious", 4), ("think", 3), ("focus", 3),
    ("think", 4), ("blink", 1), ("think", 5),
    ("smile", 3), ("grin", 3), ("excited", 2), ("wink", 1), ("think", 1),
]
frames = ",".join(symbol(name) for name, duration in cycle for _ in range(duration))
options = {
    "working_style": "spinner",
    "working_animation": "on",
    "working_frame_ticks": "2",
    "working_frames": frames,
}
for state in "input blocked review done idle snoozed working".split():
    options["icon_" + state] = symbol(state)
(ROOT / "attention.conf").write_text(
    "# Generated by font/build.py. Requires Orbit Symbols on all clients.\n"
    + "".join(f'set -g @tmux_attention_{key} "{value}"\n' for key, value in options.items())
    + "set-environment -g ORBIT_SYMBOLS 1\n"
)
