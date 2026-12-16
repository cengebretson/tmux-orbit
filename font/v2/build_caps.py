# /// script
# requires-python = ">=3.10"
# dependencies = ["fonttools==4.69.1"]
# ///
"""Optional Ghostty tab caps, separate from the general Orbit icon font."""

from pathlib import Path

from fontTools.fontBuilder import FontBuilder
from fontTools.pens.ttGlyphPen import TTGlyphPen
from fontTools.ttLib import TTFont


def cap(right):
    # Ghostty fits Powerline glyphs to the full cell, including added line
    # spacing. Overlap the matching tab background slightly at the join.
    pen = TTGlyphPen(None)

    def point(x, y):
        return (600 - x if right else x, y)

    pen.moveTo(point(610, 1310))
    pen.lineTo(point(350, 1310))
    pen.qCurveTo(point(0, 1310), point(0, 960))
    pen.lineTo(point(0, -240))
    pen.qCurveTo(point(0, -590), point(350, -590))
    pen.lineTo(point(610, -590))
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
    fb = FontBuilder(1000, isTTF=True)
    fb.font.recalcTimestamp = False
    fb.font["head"].created = fb.font["head"].modified = 3800000000
    fb.setupGlyphOrder(list(glyphs))
    fb.setupCharacterMap(cmap)
    fb.setupGlyf(glyphs)
    fb.setupHorizontalMetrics({name: (600, 0) for name in glyphs})
    fb.setupHorizontalHeader(ascent=1020, descent=-300)
    fb.setupNameTable(
        dict(
            familyName="Orbit Caps",
            styleName="Regular",
            uniqueFontIdentifier="Orbit Caps 1.000",
            fullName="Orbit Caps Regular",
            psName="OrbitCaps-Regular",
            version="Version 1.000",
        )
    )
    fb.setupOS2(
        sTypoAscender=1020, sTypoDescender=-300, usWinAscent=1020, usWinDescent=300
    )
    fb.setupPost(isFixedPitch=1)
    target = Path(__file__).with_name("OrbitCaps-Regular.ttf")
    fb.save(target)
    with TTFont(target) as font:
        assert font.getBestCmap() == cmap
        assert all(font["hmtx"][name][0] == 600 for name in cmap.values())


if __name__ == "__main__":
    build()
