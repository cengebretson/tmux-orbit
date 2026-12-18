# /// script
# requires-python = ">=3.10"
# dependencies = ["fonttools==4.69.1", "shapely==2.2.0"]
# ///
"""Assemble the single installable Orbit font from the original glyph sets."""

from math import hypot
from pathlib import Path

from fontTools.fontBuilder import FontBuilder
from fontTools.pens.ttGlyphPen import TTGlyphPen
from fontTools.ttLib import TTFont
from shapely import Polygon, orient_polygons

ROOT = Path(__file__).resolve().parent
TARGET = ROOT / "OrbitSymbols3-Regular.ttf"
SOURCES = {
    "classic": ROOT / "OrbitSymbols-Regular.ttf",
    "orby": ROOT / "v2/OrbitSymbols26-Regular.ttf",
    "caps": ROOT / "v2/OrbitCaps-Regular.ttf",
    "compact": ROOT / "v2/OrbitCompact-Regular.ttf",
    "underline": ROOT / "v2/OrbitUnderline-Regular.ttf",
}
EXPECTED = {
    *range(0xFDD0, 0xFDD8),
    *range(0xF5000, 0xF5030),
    *range(0xF5100, 0xF51FD),
    *range(0xF5700, 0xF5706),
    *range(0xF5800, 0xF5870),
    0xE0B9, 0xE0BB, 0xE0BD, 0xE0BF,
}


# Scale around the original center before adjusting vertical alignment.
TAB_ICONS = {"overview", "terminal", "agents", "history"}
NAV_SCALE = {"orbit": 1.30, "overview": 1.17, "terminal": 1.15, "agents": 1.14}


def enlarge_navigation(glyph, source, factor):
    x = (glyph.xMin + glyph.xMax) / 2
    glyph.coordinates.translate((-x, -360))
    glyph.coordinates.scale((factor, factor))
    # Keep the enlarged planet inside the left bearing of its two-cell slot.
    half_width = (glyph.xMax - glyph.xMin) * factor / 2
    if x < half_width:
        x = half_width + 6
    glyph.coordinates.translate((x, 360))
    glyph.coordinates.toInt()
    glyph.recalcBounds(source["glyf"])
    assert 0 <= glyph.xMin and glyph.xMax < 900
    return glyph.xMax + 24, glyph.xMin


def session_puzzle(glyph):
    # Match the 120% bold proof of the 3.003 puzzle, with a 14-unit stroke.
    outer, inner = glyph.endPtsOfContours
    points = glyph.coordinates
    shape = Polygon(points[:outer + 1], [points[outer + 1:inner + 1]])
    shape = orient_polygons(shape.buffer(7 / 1.10).simplify(0.5), exterior_cw=True)
    x0, y0, x1, y1 = shape.bounds
    pen = TTGlyphPen(None)
    for contour in (shape.exterior, *shape.interiors):
        for i, (x, y) in enumerate(contour.coords[:-1]):
            point = (round(24 + (x - x0) * 1.32), round(327 + (y - (y0 + y1) / 2) * 1.32))
            (pen.moveTo if i == 0 else pen.lineTo)(point)
        pen.closePath()
    return pen.glyph(), round((x1 - x0) * 1.32) + 48, 24


def fit_underline(code, glyph, source):
    # Match the taller source font's baseline in the shared icon metrics.
    glyph.coordinates.translate((0, -100))
    if code in (0xF5704, 0xF5705):
        # As with the compact caps, an unpainted contour keeps the bounds
        # a full cell wide. Ghostty then scales the ends just like the bar.
        pen = TTGlyphPen(None)
        glyph.draw(pen, source["glyf"])
        edge = 0 if code == 0xF5704 else 600
        pen.moveTo((edge, 510))
        pen.lineTo((edge, 511))
        pen.closePath()
        return pen.glyph()
    return glyph


def chart_cell(pen):
    # Identical invisible bounds keep terminal scaling and baseline rounding
    # independent of the segment's height, direction and endpoint pulse.
    for x in (0, 600):
        pen.moveTo((x, -300))
        pen.lineTo((x, 1020))
        pen.closePath()
    return pen.glyph()


def activity_glyphs():
    # A cubic smoothstep through the measured values has a horizontal tangent
    # at each cell edge. Offset both sides along its normal for constant weight.
    levels = range(-95, 816, 130)
    half = 37
    for i, y in enumerate(levels):
        for j, end in enumerate(levels):
            pen = TTGlyphPen(None)
            sides = ([], [])
            for step in range(12):
                t = (step + 0.5) / 12
                center = y + (end - y) * t * t * (3 - 2 * t)
                slope = (end - y) * t * (1 - t) / 100
                dy = half / hypot(1, slope)
                for side, sign in zip(sides, (1, -1)):
                    side.append((round(600 * t - sign * slope * dy),
                                 round(center + sign * dy)))
            # Pin the first and last control points to the edge tangents.
            for side, sign in zip(sides, (1, -1)):
                side[0] = (side[0][0], y + sign * half)
                side[-1] = (side[-1][0], end + sign * half)
            pen.moveTo((0, y + half))
            pen.qCurveTo(*sides[0], (600, end + half))
            pen.lineTo((600, end - half))
            pen.qCurveTo(*reversed(sides[1]), (0, y - half))
            pen.closePath()
            yield 0xF5800 + i * 8 + j, chart_cell(pen)

        # Keep the endpoint attached to the last line as the dot breathes.
        for phase, radius in enumerate((108, 134, 160, 186)):
            pen = TTGlyphPen(None)
            pen.moveTo((0, y + half))
            pen.lineTo((300, y + half))
            pen.lineTo((300, y - half))
            pen.lineTo((0, y - half))
            pen.closePath()
            pen.moveTo((300, y + radius))
            for x, dy, ex, ey in [(1, 1, 1, 0), (1, -1, 0, -1),
                                  (-1, -1, -1, 0), (-1, 1, 0, 1)]:
                pen.qCurveTo((300 + x * radius, y + dy * radius),
                             (300 + ex * radius, y + ey * radius))
            pen.closePath()
            yield 0xF5840 + i * 4 + phase, chart_cell(pen)


def capsule(width, height, left=True, right=True):
    """Center a heat cell or an end-capped section of the workload bar."""
    pen = TTGlyphPen(None)
    x0 = (600 - width) // 2 if left else 0
    x1 = (600 + width) // 2 if right else 600
    y0, y1 = 360 - height // 2, 360 + height // 2
    r = min(width, height) // 2
    a, b = r if left else 0, r if right else 0
    pen.moveTo((x0 + a, y1))
    pen.lineTo((x1 - b, y1))
    if b:
        pen.qCurveTo((x1, y1), (x1, y1 - b))
    pen.lineTo((x1, y0 + b))
    if b:
        pen.qCurveTo((x1, y0), (x1 - b, y0))
    pen.lineTo((x0 + a, y0))
    if a:
        pen.qCurveTo((x0, y0), (x0, y0 + a))
    pen.lineTo((x0, y1 - a))
    if a:
        pen.qCurveTo((x0, y1), (x0 + a, y1))
    pen.closePath()
    # Keep Ghostty's scaling and side bearings consistent for every cell.
    for edge in (0, 600):
        pen.moveTo((edge, 360))
        pen.lineTo((edge, 361))
        pen.closePath()
    return pen.glyph()


def square_glyphs():
    """Flush strokes for 19 x 59 px cells with the baseline 41 px down.

    Use internal noncharacters. Ghostty scales private-use symbols to the
    text height, which leaves gaps when the cell has additional leading.
    """
    corner = [(0, 0), (19, 0), (19, 6), (6, 6), (6, 59), (0, 59)]
    horizontal = [(0, 0), (19, 0), (19, 6), (0, 6)]
    vertical = [(0, 0), (6, 0), (6, 59), (0, 59)]
    for i, shape in enumerate([corner] * 4 + [horizontal] * 2 + [vertical] * 2):
        pen = TTGlyphPen(None)
        points = []
        for x, y in shape:
            if i in (1, 3, 7):
                x = 19 - x
            if i in (2, 3, 5):
                y = 59 - y
            # Ghostty matches the 1100-unit Symbols line to the primary
            # 1320-unit line, rendering at 1.2 times the primary em.
            units = 1000 / (32 * 1.2)
            points.append((round(x * units), round((41 - y) * units)))
        if i in (1, 2, 5, 7):
            points.reverse()
        pen.moveTo(points[0])
        for point in points[1:]:
            pen.lineTo(point)
        pen.closePath()
        for x in (0, 600):
            pen.moveTo((x, -720))
            pen.lineTo((x, 1440))
            pen.closePath()
        yield 0xFDD0 + i, pen.glyph()


def build():
    glyphs, metrics, cmap = {}, {}, {}
    for group, path in SOURCES.items():
        with TTFont(path) as source:
            assert source["head"].unitsPerEm == 1000
            if not glyphs:
                glyphs[".notdef"] = source["glyf"][".notdef"]
                metrics[".notdef"] = source["hmtx"][".notdef"]
            for code, original in source.getBestCmap().items():
                assert code not in cmap, hex(code)
                # Names like "left" occur in multiple source fonts.
                name = f"{group}.{original}"
                glyph = source["glyf"][original]
                assert not glyph.isComposite(), name
                cmap[code] = name
                advance, bearing = source["hmtx"][original]
                if code == 0xF51E4:
                    glyph, advance, bearing = session_puzzle(glyph)
                elif group == "orby" and original in NAV_SCALE:
                    advance, bearing = enlarge_navigation(glyph, source, NAV_SCALE[original])
                if group in {"classic", "orby"} and original in TAB_ICONS:
                    # Lower by 0.05 em without changing the horizontal metrics.
                    glyph.coordinates.translate((0, -50))
                    glyph.recalcBounds(source["glyf"])
                if 0xF5700 <= code <= 0xF5705:
                    glyph = fit_underline(code, glyph, source)
                    bearing = 0
                glyphs[name] = glyph
                metrics[name] = advance, bearing
    for code, glyph in square_glyphs():
        name = f"frame.{code:X}"
        cmap[code] = name
        glyphs[name] = glyph
        metrics[name] = (600, 0)
    for code, glyph in activity_glyphs():
        assert code not in cmap
        name = f"activity.{code:X}"
        cmap[code] = name
        glyphs[name] = glyph
        metrics[name] = (600, 0)
    for i in range(16):
        name = f"meter.{i}"
        cmap[0xF5860 + i] = name
        if i < 8:
            # Two thicknesses, with bit 0 for the left end and bit 1 for the right.
            glyphs[name] = capsule(504, 340 if i < 4 else 144, i & 1, i & 2)
        else:
            glyphs[name] = capsule(366, 366 + 140 * (i - 8))
        metrics[name] = (600, 0)
    assert cmap.keys() == EXPECTED
    fb = FontBuilder(1000, isTTF=True)
    fb.font.recalcTimestamp = False
    fb.font["head"].created = fb.font["head"].modified = 3800000000
    fb.font["head"].fontRevision = 3.011
    fb.setupGlyphOrder(list(glyphs))
    fb.setupCharacterMap(cmap)
    fb.setupGlyf(glyphs)
    fb.setupHorizontalMetrics(metrics)
    fb.setupHorizontalHeader(ascent=900, descent=-200)
    fb.setupNameTable(dict(
        familyName="Orbit Symbols 3.0",
        styleName="Regular",
        uniqueFontIdentifier="Orbit Symbols 3.011",
        fullName="Orbit Symbols 3.0 Regular",
        psName="OrbitSymbols3-Regular",
        version="Version 3.011",
    ))
    fb.setupOS2(sTypoAscender=900, sTypoDescender=-200,
                usWinAscent=1310, usWinDescent=590)
    fb.setupPost(isFixedPitch=0)
    fb.save(TARGET)
    with TTFont(TARGET) as result:
        assert result.getBestCmap() == cmap
        for name, glyph in glyphs.items():
            assert result["hmtx"][name] == metrics[name], name
            assert result["glyf"][name].compile(result["glyf"]) == glyph.compile(fb.font["glyf"]), name
    print(f"{TARGET}: verified {len(cmap)} glyphs")


if __name__ == "__main__":
    build()
