# /// script
# requires-python = ">=3.10"
# dependencies = ["fonttools==4.69.1"]
# ///
"""Optional Ghostty tab caps and underlines, separate from the general Orbit icon font."""

from pathlib import Path

from fontTools.fontBuilder import FontBuilder
from fontTools.pens.ttGlyphPen import TTGlyphPen
from fontTools.ttLib import TTFont


def cap(right, inset=0):
    # Ghostty fits Powerline glyphs to the full cell, including added line
    # spacing. Overlap the matching tab background slightly at the join.
    pen = TTGlyphPen(None)

    def point(x, y):
        x += inset if x < 600 else 0
        return (600 - x if right else x, y)

    # Keep the original bounding box for Ghostty's Powerline scaling.
    if inset:
        edge = 600 if right else 0
        pen.moveTo((edge, 360))
        pen.lineTo((edge, 361))
        pen.closePath()
    pen.moveTo(point(610, 1310))
    pen.lineTo(point(350, 1310))
    pen.qCurveTo(point(0, 1310), point(0, 960))
    pen.lineTo(point(0, -240))
    pen.qCurveTo(point(0, -590), point(350, -590))
    pen.lineTo(point(610, -590))
    pen.closePath()
    return pen.glyph()


def rule(radius, end=None, inset=0):
    """Join each segment at y=610, above the cell midpoint."""
    pen = TTGlyphPen(None)

    def point(x, y):
        x += inset if x < 600 else 0
        return (600 - x if end == "right" else x, 610 + y)

    pen.moveTo(point(600, radius))
    if end:
        pen.lineTo(point(radius, radius))
        pen.qCurveTo(point(0, radius), point(0, 0))
        pen.qCurveTo(point(0, -radius), point(radius, -radius))
    else:
        pen.lineTo(point(0, radius))
        pen.lineTo(point(0, -radius))
    pen.lineTo(point(600, -radius))
    pen.closePath()
    return pen.glyph()


def build():
    # Only map the duplicate slash separators. Keep the normal Powerline
    # slashes and half circles available for other parts of the status bar.
    cmap = {0xE0BD: "left", 0xE0BF: "right"}
    glyphs = {
        ".notdef": TTGlyphPen(None).glyph(),
        "left": cap(False),
        "right": cap(True),
    }
    save("Orbit Caps", cmap, glyphs)
    # Move the painted edges in by a quarter cell without changing advances.
    save(
        "Orbit Compact",
        {0xE0B9: "left", 0xE0BB: "right", 0xF5704: "start", 0xF5705: "end"},
        {
            ".notdef": TTGlyphPen(None).glyph(),
            "left": cap(False, 150),
            "right": cap(True, 150),
            "start": rule(124, "left", 130),
            "end": rule(124, "right", 130),
        },
    )
    save(
        "Orbit Underline",
        {0xF5700: "line", 0xF5701: "bar", 0xF5702: "left", 0xF5703: "right"},
        {
            ".notdef": TTGlyphPen(None).glyph(),
            "line": rule(50),
            "bar": rule(124),
            "left": rule(124, "left"),
            "right": rule(124, "right"),
        },
    )


def save(family, cmap, glyphs):
    name = family.replace(" ", "") + "-Regular"
    fb = FontBuilder(1000, isTTF=True)
    fb.font.recalcTimestamp = False
    fb.font["head"].created = fb.font["head"].modified = 3800000000
    fb.setupGlyphOrder(list(glyphs))
    fb.setupCharacterMap(cmap)
    fb.setupGlyf(glyphs)
    fb.setupHorizontalMetrics({
        key: (600, max(0, getattr(glyph, "xMin", 0)))
        for key, glyph in glyphs.items()
    })
    fb.setupHorizontalHeader(ascent=1020, descent=-300)
    fb.setupNameTable(
        dict(
            familyName=family,
            styleName="Regular",
            uniqueFontIdentifier=f"{family} 1.000",
            fullName=f"{family} Regular",
            psName=name,
            version="Version 1.000",
        )
    )
    fb.setupOS2(
        sTypoAscender=1020, sTypoDescender=-300, usWinAscent=1020, usWinDescent=300
    )
    fb.setupPost(isFixedPitch=1)
    target = Path(__file__).with_name(name + ".ttf")
    fb.save(target)
    with TTFont(target) as font:
        assert font.getBestCmap() == cmap
        assert all(font["hmtx"][name][0] == 600 for name in cmap.values())


if __name__ == "__main__":
    build()
