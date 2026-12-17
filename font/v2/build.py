# /// script
# requires-python = ">=3.10"
# dependencies = ["fonttools==4.69.1", "shapely==2.2.0"]
# ///
"""Build Orbit Symbols 2 from original paths on a 24-unit design grid."""

from math import cos, pi, sin, radians
from pathlib import Path

from fontTools.fontBuilder import FontBuilder
from fontTools.pens.ttGlyphPen import TTGlyphPen
from fontTools.ttLib import TTFont
from shapely import (
    LineString,
    Point,
    Polygon,
    box,
    get_parts,
    orient_polygons,
    union_all,
)
from shapely.affinity import scale, rotate, translate

ROOT = Path(__file__).resolve().parent
BASE = 0xF5100
FACES = "think blink left right curious focus smile grin excited wink sleep dream surprise love loading spark".split()
STYLES = ["visor", "scout", "mini"]


def dot(x, y, r):
    return Point(x, y).buffer(r)


def oval(x, y, rx, ry):
    return scale(dot(x, y, 1), rx, ry)


def rect(x, y, w, h, r=1):
    r = min(r, w / 2 - 0.01, h / 2 - 0.01)
    return box(x + r, y + r, x + w - r, y + h - r).buffer(r)


def line(*coords, w=2.6):
    return LineString(list(zip(coords[::2], coords[1::2]))).buffer(w / 2)


def ring(x, y, r, w=2.5):
    return dot(x, y, r) - dot(x, y, r - w)


def frame(x, y, w, h, r=3, stroke=2.4):
    return rect(x, y, w, h, r) - rect(
        x + stroke, y + stroke, w - 2 * stroke, h - 2 * stroke, max(0.2, r - stroke)
    )


def star(x, y, r, tips=4, inner=0.4):
    pts = []
    for i in range(tips * 2):
        a = radians(i * 180 / tips - 90)
        radius = r if i % 2 == 0 else inner * r
        pts.append((x + cos(a) * radius, y + sin(a) * radius))
    return Polygon(pts)


def expression(face):
    if face == "loading":
        return union_all([dot(x, 14, 1.6) for x in (7, 12, 17)])
    eyes = []
    for side in (-1, 1):
        x = 12 + 4 * side + {"left": -1.7, "right": 1.7}.get(face, 0)
        if face == "blink" or (face == "wink" and side == 1):
            eye = line(x - 2, 14, x + 2, 14, w=2)
        elif face in ("sleep", "dream"):
            eye = line(x - 2, 14, x, 15.5, x + 2, 14, w=2)
        elif face == "curious":
            eye = oval(x, 13 if side > 0 else 15, 1.8, 3.7 if side > 0 else 1.6)
        elif face == "focus":
            eye = line(x - 2 * side, 15, x + 2 * side, 12, w=2.8)
        elif face in ("smile", "wink"):
            eye = line(x - 2, 15, x, 12, x + 2, 15, w=2.3)
        elif face in ("grin", "excited"):
            eye = line(
                x + side * 1.6, 11, x - side * 1.4, 13, x + side * 1.6, 15, w=2.2
            )
        elif face == "love":
            eye = (
                dot(x - 1.3, 12.7, 1.8)
                | dot(x + 1.3, 12.7, 1.8)
                | Polygon([(x - 3, 13), (x, 17), (x + 3, 13)])
            )
        elif face == "spark":
            eye = star(x, 14, 3.9, inner=0.46)
        elif face == "surprise":
            eye = dot(x, 12.8, 2.35)
        else:
            eye = rect(x - 1.55, 10.85, 3.1, 6.3, 1.55)
        eyes.append(eye)
    if face in ("excited", "surprise"):
        eyes.append(dot(12, 17, 1.65))
    return union_all(eyes)


def robot(style, face, phase=0):
    eyes = expression(face)
    if style == "visor":
        # Wraparound visor with two short earpieces.
        shell = rect(1.7, 5, 20.6, 18, 5.8) | rect(0, 11, 24, 7, 2)
        mask = rect(4, 8, 16, 12, 4)
        body = (shell - mask) | eyes
    elif style == "scout":
        # A rounded helmet with a chin and two fin-shaped ears.
        shell = oval(12, 14, 11.2, 11.3) | rect(0, 13, 24, 6, 2)
        mask = rect(3, 8, 18, 12, 5)
        body = (shell - mask - rect(10, 21, 4, 2)) | eyes
    else:
        # A solid floating capsule with cut-out eyes.
        body = rect(0.5, 5.5, 23, 17, 8) - scale(eyes, 1.1, 1.12, origin=(12, 14))
    x = (12, 16, 20, 16, 12, 8, 4, 8)[phase]
    y = (-1, -0.5, 1, -0.5, -1, -0.5, 1, -0.5)[phase]
    if face == "sleep":
        return body | line(8, 0, 16, 0, w=2)
    if face in ("excited", "spark", "dream"):
        return body | star(12, -1.5, 3.2, inner=0.44)
    if face == "curious":
        x = 19
    return body | dot(x, y, 1.95 if phase < 4 else 1.4)


def interface():
    planet = ring(12, 12, 8.2, 2.5)
    belt = rotate(oval(12, 12, 12.6, 4.1) - oval(12, 12, 10.4, 2), -32)
    half = rect(1, 3, 22, 18, 3.5)
    head = dot(8, 8, 4.2)
    shoulder = line(2, 20, 2, 18, 5, 15, 11, 15, 14, 18, 14, 20)
    bolt = Polygon([(13, 0), (21, 0), (14, 9), (22, 9), (5, 24), (9, 14), (2, 14)])
    return {
        "orbit": planet
        | (belt - rotate(box(-2, 0, 26, 12), -32, origin=(12, 12)))
        | (belt - dot(12, 12, 8)),
        "overview": union_all(
            [rect(x, y, 8.6, 8.6, 2) for x in (2, 13.4) for y in (2, 13.4)]
        ),
        "terminal": frame(1, 3, 22, 18, 3.5)
        | line(6.5, 9, 9.5, 12, 6.5, 15, w=2.2)
        | line(12, 15, 17, 15, w=2.2),
        "agents": head
        | shoulder
        | dot(17, 8, 3.2)
        | line(16, 14, 19, 14, 22, 17, 22, 20),
        "history": line(2, 4, 2, 10, 8, 10)
        | (ring(12, 12, 10, 2.9) - box(0, 10, 6, 14))
        | line(12, 7, 12, 12, 15, 14, w=2.2),
        "search": ring(10, 10, 8.8, 3.2) | line(16, 16, 22, 22, w=3.6),
        "input": bolt,
        "blocked": line(12, 2, 22.5, 21, 1.5, 21, 12, 2, w=2.6)
        | line(12, 9, 12, 13, w=2.7)
        | dot(12, 17, 1.4),
        "review": (oval(12, 16, 13, 12) & oval(12, 8, 13, 12)) - oval(12, 12, 8.5, 5.1)
        | dot(12, 12, 3.2),
        "done": line(2, 12, 9, 19, 22, 5, w=3.8),
        "idle": ring(12, 12, 8, 2.8),
        "snoozed": line(2, 12, 10, 12, 2, 21, 10, 21)
        | line(13, 3, 22, 3, 13, 12, 22, 12),
        "pin": star(12, 12.5, 12, 5, 0.48),
        "folder": (rect(1, 6, 22, 15, 3) | rect(1, 3, 10, 9, 2))
        - rect(3.5, 9, 17, 9.5, 1.3),
        "branch": line(6, 4, 6, 20, w=3)
        | line(6, 15, 17, 10, 17, 5, w=2.7)
        | dot(6, 4, 3.4)
        | dot(6, 20, 3.4)
        | dot(17, 5, 3.4),
        "session": union_all(
            [rect(2, y, 20, 8, 2) - dot(6, y + 4, 1.5) for y in (2, 14)]
        ),
        "window": half - rect(3.6, 9, 16.8, 9.5, 1),
        "split": frame(1, 3, 22, 18) | line(12, 5, 12, 19),
        "preview": half - rect(3.5, 5.5, 10, 13, 1) - rect(16, 5.5, 4.5, 13, 1),
        "rename": rotate(
            Polygon([(9, 2), (15, 2), (15, 20), (12, 24), (9, 20)]) - box(8, 6, 16, 8),
            -45,
        ),
        "ticket": rect(1, 4, 22, 16, 2)
        - dot(1, 12, 3)
        - dot(23, 12, 3)
        - line(15, 8, 15, 10, w=2)
        - line(15, 14, 15, 16, w=2),
        "jump": line(21, 5, 21, 15, 3, 15, w=3) | line(8, 9, 2, 15, 8, 21, w=3),
        "resume": Polygon([(5, 2), (22, 12), (5, 22)]).buffer(0.6),
        "close": line(5, 5, 19, 19, w=3.4) | line(5, 19, 19, 5, w=3.4),
        "detach": line(11, 3, 3, 3, 3, 21, 11, 21)
        | line(10, 12, 22, 12)
        | line(17, 7, 22, 12, 17, 17),
        "claude": union_all(
            [rotate(line(12, 2, 12, 22, w=2.2), a) for a in range(0, 180, 30)]
        ),
        "expand": line(4, 8, 12, 16, 20, 8, w=3.8),
        "collapse": line(8, 4, 16, 12, 8, 20, w=3.8),
        "help": line(5, 7, 7, 4, 10, 2, 15, 2, 18, 5, 18, 9, 12, 14, 12, 15, w=3.4)
        | dot(12, 21, 2),
        "copy": frame(7, 7, 15, 15) | line(2, 16, 2, 2, 16, 2),
        "waiting": Polygon([(12, 2), (22, 12), (12, 22), (2, 12)]),
        "working": star(12, 12, 12, inner=0.42),
    }


def glyph(shape, y_offset=0):
    pen = TTGlyphPen(None)
    # The font's upward Y axis reverses winding. Counters run opposite to shells.
    for part in get_parts(orient_polygons(shape.simplify(0.055))):
        for contour in (part.exterior, *part.interiors):
            coords = [
                (round(36 + x * 25), round(660 - y * 25) + y_offset)
                for x, y in contour.coords[:-1]
            ]
            pen.moveTo(coords[0])
            for xy in coords[1:]:
                pen.lineTo(xy)
            pen.closePath()
    return pen.glyph()


shapes = {}
for style in STYLES:
    for face in FACES:
        shapes[style + "." + face] = robot(style, face)
    if style == "visor":
        shapes.update(interface())
for style in STYLES:
    for phase in range(8):
        shapes[f"{style}.orbit{phase}"] = robot(style, "think", phase)
shapes["codex"] = (
    line(7, 6, 1.5, 12, 7, 18)
    | line(17, 6, 22.5, 12, 17, 18)
    | line(14, 3, 10, 21, w=2.4)
)
assert len(shapes) == 105


def enlarge(name, shape):
    # Keep the same baseline through all expressions and satellite positions.
    # The blank after a private-use glyph gives Ghostty room for wider ink.
    if "." in name:
        factor = 1.27
    elif name in {"branch", "folder", "history"}:
        factor = 1.32
    elif name in {
        "orbit",
        "overview",
        "agents",
        "terminal",
        "codex",
        "claude",
        "session",
    }:
        factor = 1.26
    elif name in {"expand", "collapse"}:
        factor = 1.20
    else:
        factor = 1.15
    if name in {"codex", "claude", "agents", "branch", "folder"}:
        shape = shape.buffer(0.16)
    return translate(
        scale(shape, factor, factor, origin=(12, 12)), xoff=12 * (factor - 1)
    )


def build(shapes, version, tag, visor_offset=0):
    fb = FontBuilder(1000, isTTF=True)
    fb.font.recalcTimestamp = False
    fb.font["head"].created = fb.font["head"].modified = 3800000000
    fb.font["head"].fontRevision = version
    fb.setupGlyphOrder([".notdef", *shapes])
    fb.setupCharacterMap({BASE + i: n for i, n in enumerate(shapes)})
    glyphs = {
        ".notdef": glyph(shapes["close"]),
        **{
            n: glyph(g, visor_offset if n.startswith("visor.") else 0)
            for n, g in shapes.items()
        },
    }
    fb.setupGlyf(glyphs)
    fb.setupHorizontalMetrics(
        {
            n: (672 if version == 2 else max(672, g.xMax + 24), g.xMin)
            for n, g in glyphs.items()
        }
    )
    fb.setupHorizontalHeader(ascent=900, descent=-200)
    fb.setupNameTable(
        dict(
            familyName=f"Orbit Symbols {version:g}",
            styleName="Regular",
            uniqueFontIdentifier=f"Orbit Symbols {version:.3f}",
            fullName=f"Orbit Symbols {version:g} Regular",
            psName=f"OrbitSymbols{tag}-Regular",
            version=f"Version {version:.3f}",
        )
    )
    fb.setupOS2(
        sTypoAscender=900, sTypoDescender=-200, usWinAscent=900, usWinDescent=200
    )
    fb.setupPost(isFixedPitch=int(version == 2))
    target = ROOT / f"OrbitSymbols{tag}-Regular.ttf"
    fb.save(target)
    with TTFont(target) as font:
        assert list(font.getBestCmap()) == list(range(BASE, BASE + len(shapes)))
        assert all(
            g.numberOfContours
            and 0 <= g.xMin < g.xMax <= 870
            and -200 <= g.yMin < g.yMax <= 900
            for g in glyphs.values()
        )
        print(target, len(shapes), "glyphs")


build(shapes, 2.0, "2")
# Reserve a second copy at F5169 for side-by-side proofs of the previous cut.
large = {name: enlarge(name, shape) for name, shape in shapes.items()}
large.update({"old." + name: shape for name, shape in shapes.items()})
build(large, 2.1, "21")


def status_icons():
    # Round the corners of the warning outline without rounding the inner marks.
    triangle = Polygon([(12, 0.5), (0, 21), (24, 21)]).buffer(-2).buffer(2)
    blocked = (
        (triangle.buffer(1.45) - triangle.buffer(-1.45))
        | line(12, 9, 12, 13, w=3)
        | dot(12, 17, 1.55)
    )
    pin = (
        rect(5, 2, 14, 3.6, 1.7)
        | box(7, 4, 17, 11.5)
        | Polygon([(7, 11), (17, 11), (21, 15.5), (3, 15.5)])
        | rect(3.7, 14, 16.6, 2, 1)
        | line(12, 15, 12, 22, w=2.3)
    )
    return {
        "pin": rotate(pin, 35, origin=(12, 12)),
        "idle": ring(12, 12, 10.65, w=2.3) | dot(12, 12, 3.2),
        "blocked": blocked,
        "done": line(3, 12, 9.2, 18.2, 21, 5.8, w=4.6),
    }


# Keep the current codepoints and the original proof glyphs in the same slots.
updated = large.copy()
for name, shape in status_icons().items():
    updated[name] = translate(scale(shape, 1.2, 1.2, origin=(12, 12)), xoff=2.4, yoff=1.6)
for name in ("branch", "input"):
    updated[name] = translate(updated[name], yoff=1.6)


def badges():
    # Construct the numerals around the origin so both styles share the same ink.
    def arc(x, y, rx, ry, start, end):
        angles = [(start + (end - start) * i / 40) * pi / 180 for i in range(41)]
        return [(x + rx * cos(t), y + ry * sin(t)) for t in angles]

    def stroke(points):
        return LineString(points).buffer(1.44)

    digits = [
        line(-3.3, -4.4, 0.6, -7, 0.6, 7, w=3) | line(-3.2, 7, 4, 7, w=2.7),
        stroke(arc(0, -3.2, 4.1, 3.9, 200, 402) + [(-4, 7), (4.3, 7)]),
        stroke([(-3.9, -7), (3.6, -7), (-1, -1.1)] + arc(-0.4, 3, 4.5, 4.1, -94, 143)),
        line(1, -7, -4.8, 2.8, 4.6, 2.8, w=2.8) | line(2.4, -1, 2.4, 7, w=2.8),
        stroke([(3.7, -7), (-3.4, -7), (-3.9, -0.5)] + arc(-0.2, 2.7, 4.4, 4.4, -135, 144)),
        stroke(arc(0, 2.6, 4.2, 4.4, 0, 360))
        | stroke(arc(0, 2.6, 4.2, 4.4, 180, 211) + [(1.7, -7)]),
        line(-4.3, -7, 4.1, -7, -1.9, 7, w=3),
        stroke(arc(0, -3.7, 3.75, 3.5, 0, 360)) | stroke(arc(0, 3.5, 4.15, 3.7, 0, 360)),
    ]
    digits.append(rotate(digits[5], 180, origin=(0, 0)))
    outer = rect(-0.8, -2.8, 32.8, 32.8, 5)
    rim = outer - outer.buffer(-2.3)
    for style in ("outline", "solid"):
        for i, digit in enumerate(digits, 1):
            ink = translate(scale(digit, 1.36, 1.145, origin=(0, 0)), xoff=15.6, yoff=13.6)
            shape = rim | ink if style == "outline" else outer - ink.buffer(0.15)
            yield f"{style}.{i}", shape


# Append after both proof sets so older codepoints remain stable.
updated.update(badges())
assert len(updated) == 228
build(updated, 2.3, "23", visor_offset=-80)


def header_icons():
    # Same stroke weight throughout, with a blank cell after wide pictograms.
    def stroke(*points):
        return line(*points, w=1.9)

    def arc(cx, cy, r, start, stop):
        return [
            (cx + r * cos(t), cy + r * sin(t))
            for t in (radians(start + (stop - start) * i / 24) for i in range(25))
        ]

    def outline(points):
        return LineString(points).buffer(0.95)

    puzzle = outline(
        [
            (5, 6),
            *arc(11.5, 5, 2.6, 157, 383),
            (18, 6),
            *arc(18, 8, 2, -90, 0),
            *arc(20.7, 13.5, 2.5, -106, 106),
            *arc(18, 19, 2, 0, 90),
            *arc(11.5, 20, 2.6, 23, -203),
            *arc(5, 19, 2, 90, 180),
            *arc(4, 13.5, 2.6, 113, -113),
            *arc(5, 8, 2, 180, 270),
        ]
    )
    folder = outline(
        [
            *arc(4, 6, 2, 180, 270),
            (9, 4),
            (12, 7),
            *arc(20, 9, 2, -90, 0),
            *arc(20, 18, 2, 0, 90),
            *arc(4, 18, 2, 90, 180),
            (2, 6),
        ]
    ) | stroke(2, 10, 22, 10)
    cat = outline(
        [
            (2, 13),
            (2.7, 3.3),
            (8.7, 6.4),
            (12, 6),
            (15.3, 6.4),
            (21.3, 3.3),
            *arc(14, 13, 8, 0, 90),
            *arc(10, 13, 8, 90, 180),
        ]
    )
    awake = (
        cat
        | dot(7.4, 12.4, 1.45)
        | dot(16.6, 12.4, 1.45)
        | stroke(10.4, 15.4, 12, 16.3, 13.6, 15.4)
    )
    asleep = cat | stroke(11, 16, 13, 16)
    lost = cat | stroke(10.8, 17, 12, 16, 13.2, 17)
    for x in (7.5, 16.5):
        asleep |= stroke(x - 1.5, 13, x, 14, x + 1.5, 13)
        lost |= stroke(x - 1.4, 11, x + 1.4, 14) | stroke(x - 1.4, 14, x + 1.4, 11)
    nodes = ring(6, 5, 3.1, 1.9) | ring(6, 19, 3.1, 1.9) | stroke(6, 7.5, 6, 16.5)
    symbols = {
        "session": puzzle,
        "folder": folder,
        "paired": awake,
        "off": asleep,
        "unpaired": lost,
        "branch": nodes
        | ring(18, 5, 3.1, 1.9)
        | stroke(6, 15, 8, 13, 16, 11, 18, 9, 18, 7.5),
        "pr": nodes
        | ring(18, 19, 3.1, 1.9)
        | stroke(18, 16.5, 18, 7, 16, 5, 12, 5)
        | stroke(15, 2, 12, 5, 15, 8),
        "pass": ring(12, 12, 10.4, 1.9) | stroke(7.4, 12, 10.6, 15.4, 16.9, 8.7),
        "fail": ring(12, 12, 10.4, 1.9)
        | stroke(8.5, 8.5, 15.5, 15.5)
        | stroke(8.5, 15.5, 15.5, 8.5),
    }
    for name, shape in symbols.items():
        yield (
            "header." + name,
            translate(scale(shape, 1.28, 1.28, origin=(12, 12)), xoff=3.2, yoff=1.6),
        )
    yield "header.bullet", dot(10.56, 12.4, 2.65)
    yield "header.divider", line(10.56, 1.2, 10.56, 23.6, w=1.85)


updated.update(header_icons())
assert len(updated) == 239
build(updated, 2.4, "24", visor_offset=-80)

# Ghostty centers this single-cell divider at x=250 on the 1000-unit grid.
# Preserve the 2.4 artifact and all glyph advances.
updated["header.divider"] = translate(updated["header.divider"], xoff=-2)
build(updated, 2.5, "25", visor_offset=-80)


MODE_CENTER = (19.04, 14.48)


def statusline_icons():
    """Icons for an agent statusline, heavier than the header set for one-glyph pills."""

    def stroke(*points, w=2.3):
        return line(*points, w=w)

    # Pointer, pencil, marquee and selected row stand in for the vim modes.
    pointer = Polygon(
        [(4, 1.5), (20.5, 13), (13.4, 14.2), (17, 21.2), (13.4, 23), (9.9, 15.9), (4.6, 20.5)]
    ).buffer(-0.5).buffer(1.1)
    pencil = rotate(
        rect(8.6, -2.6, 6.8, 5.2, 1.5)
        | box(8.6, 4, 15.4, 18)
        | Polygon([(8.6, 19.4), (15.4, 19.4), (12, 26)]).buffer(0.25),
        45,
        origin=(12, 12),
    )
    marquee = rect(7, 7, 10, 10, 1.6)
    for a in range(0, 360, 90):
        marquee |= rotate(stroke(2, 7, 2, 2, 7, 2, w=2.5), a, origin=(12, 12))
    rows = (
        rect(0.5, 8, 23, 8, 2)
        | stroke(2, 3, 22, 3, w=2.5)
        | stroke(2, 21, 14, 21, w=2.5)
    )
    # A literal tree: three stacked boughs, so it cannot be mistaken for a git graph.
    worktree = union_all(
        [
            Polygon([(12, top), (12 + half, foot), (12 - half, foot)]).buffer(-0.5).buffer(1.1)
            for top, foot, half in ((0.4, 7.6, 5.6), (4, 13.2, 8), (8.6, 19, 10.4))
        ]
    ) | rect(10.2, 18, 3.6, 5.6, 0.8)
    burst = union_all(
        [rotate(line(12, 1, 12, 23, w=2.7), a, origin=(12, 12)) for a in range(0, 180, 45)]
    )
    auto = union_all(
        [Polygon([(x, 4), (x + 9, 12), (x, 20)]).buffer(0.9) for x in (2, 13)]
    )
    symbols = {
        "normal": pointer,
        "insert": pencil,
        "visual": marquee,
        "vline": rows,
        "worktree": worktree,
        "model": burst,
        "auto": auto,
    }
    # Five rising bars; the ones above the current level shrink to a foot.
    for level in range(1, 6):
        bars = []
        for i in range(5):
            x, top = 0.2 + i * 4.9, 17 - i * 3.9
            bars.append(rect(x, top, 3.7, 22.5 - top, 1) if i < level else rect(x, 19.8, 3.7, 2.7, 1))
        symbols[f"effort{level}"] = union_all(bars)
    for name, shape in symbols.items():
        factor = 1.24 if name in {"normal", "insert", "visual", "vline"} else 1.28
        shape = scale(shape, factor, factor, origin=(12, 12))
        if name in {"normal", "insert", "visual", "vline"}:
            # Mode icons sit alone in a pill, so center the ink, not the grid.
            # The target was measured from Ghostty at the two-cell pill width.
            x0, y0, x1, y1 = shape.bounds
            dx, dy = MODE_CENTER[0] - (x0 + x1) / 2, MODE_CENTER[1] - (y0 + y1) / 2
            if name == "normal":
                dx += 0.4  # The pointer's weight leans left of its bounds.
        else:
            dx, dy = 3.2, 1.6
        yield "statusline." + name, translate(shape, xoff=dx, yoff=dy)
    # Meter cells fill one terminal cell each, so they repeat with even gaps.
    cell = rect(1.2, 4.4, 18.7, 16, 3.2)
    yield "statusline.full", cell
    yield "statusline.empty", cell - cell.buffer(-1.7)


# Append after every released glyph so existing codepoints stay put.
updated.update(statusline_icons())
build(updated, 2.6, "26", visor_offset=-80)


# Expose the new glyphs without imposing a status theme.
(ROOT / "header.conf").write_text(
    "# Generated by font/v2/build.py. Requires Orbit Symbols 2.4.\n"
    + "".join(
        f'set -g @orbit_header_{name.split(".")[-1]} "{chr(BASE + i)}"\n'
        for i, name in enumerate(updated)
        if name.startswith("header.")
    )
    # Powerline caps stretch with the terminal's cell height, including padding.
    + 'set -g @orbit_header_left ""\nset -g @orbit_header_right ""\n'
)


def number_format(style):
    # Native tmux formats avoid a shell invocation on every tab redraw.
    value = "#{window_index}"
    for i in range(9, 0, -1):
        icon = chr(BASE + list(updated).index(f"{style}.{i}"))
        value = "#{?#{==:#{window_index}," + str(i) + "}," + icon + "," + value + "}"
    return value


(ROOT / "numbers.conf").write_text(
    "# Generated by font/v2/build.py. Requires Orbit Symbols 2.3.\n"
    + "".join(
        f'set -g @orbit_number_{style} "{number_format(style)}"\n'
        for style in ("outline", "solid")
    )
)

# Use the same 200 ms ticks for the three styles and for Orbit's picker.
# Frames 16 through 23 carry the orbiting satellite during quiet pauses.
loop = [
    16,
    17,
    18,
    19,
    20,
    21,
    22,
    23,
    1,
    0,
    2,
    2,
    2,
    0,
    0,
    3,
    3,
    3,
    0,
    0,
    4,
    4,
    4,
    4,
    0,
    0,
    0,
    5,
    5,
    5,
    16,
    17,
    18,
    19,
    20,
    21,
    22,
    23,
    1,
    0,
    14,
    14,
    14,
    0,
    0,
    0,
    6,
    6,
    6,
    6,
    7,
    7,
    8,
    8,
    8,
    0,
    0,
    9,
    9,
    0,
]
(ROOT / "loop.txt").write_text("".join(chr(ord("a") + i) for i in loop) + "\n")
names = list(shapes)
for style in STYLES:

    def symbol(name):
        return chr(BASE + names.index(name))

    frames = [
        symbol(style + "." + (FACES[i] if i < 16 else f"orbit{i - 16}")) for i in loop
    ]
    options = {
        "working_animation": "on",
        "working_style": "spinner",
        "working_frame_ticks": "2",
        "working_frames": ",".join(frames),
    }
    for state in "input blocked review done idle snoozed".split():
        options["icon_" + state] = symbol(state)
    options["icon_working"] = symbol(style + ".think")
    (ROOT / f"{style}.conf").write_text(
        "# Generated by font/v2/build.py. Requires Orbit Symbols 2 on all clients.\n"
        + "".join(
            f'set -g @tmux_attention_{key} "{value}"\n'
            for key, value in options.items()
        )
        + f"set-environment -g ORBIT_SYMBOLS {style}\n"
    )
