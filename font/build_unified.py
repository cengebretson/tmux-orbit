# /// script
# requires-python = ">=3.10"
# dependencies = ["fonttools==4.69.1"]
# ///
"""Assemble the single installable Orbit font from the original glyph sets."""

from pathlib import Path

from fontTools.fontBuilder import FontBuilder
from fontTools.pens.ttGlyphPen import TTGlyphPen
from fontTools.ttLib import TTFont

ROOT = Path(__file__).resolve().parent
TARGET = ROOT / "OrbitSymbols3-Regular.ttf"
SOURCES = {
    "classic": ROOT / "OrbitSymbols-Regular.ttf",
    "orby": ROOT / "v2/OrbitSymbols25-Regular.ttf",
    "caps": ROOT / "v2/OrbitCaps-Regular.ttf",
    "compact": ROOT / "v2/OrbitCompact-Regular.ttf",
    "underline": ROOT / "v2/OrbitUnderline-Regular.ttf",
}
EXPECTED = {
    *range(0xF5000, 0xF5030),
    *range(0xF5100, 0xF51EF),
    *range(0xF5700, 0xF5706),
    0xE0B9, 0xE0BB, 0xE0BD, 0xE0BF,
}


# These icons precede two blanks. Keep their centers and baseline aligned
# with the other Orby icons while using more of the available space.
NAV_SCALE = {"orbit": 1.19, "overview": 1.17, "terminal": 1.15, "agents": 1.14}


def enlarge_navigation(glyph, source, factor):
    x = (glyph.xMin + glyph.xMax) / 2
    glyph.coordinates.translate((-x, -360))
    glyph.coordinates.scale((factor, factor))
    glyph.coordinates.translate((x, 360))
    glyph.coordinates.toInt()
    glyph.recalcBounds(source["glyf"])
    assert 0 <= glyph.xMin and glyph.xMax < 900
    return glyph.xMax + 24, glyph.xMin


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
                if group == "orby" and original in NAV_SCALE:
                    advance, bearing = enlarge_navigation(glyph, source, NAV_SCALE[original])
                if 0xF5700 <= code <= 0xF5705:
                    glyph = fit_underline(code, glyph, source)
                    bearing = 0
                glyphs[name] = glyph
                metrics[name] = advance, bearing
    assert cmap.keys() == EXPECTED
    fb = FontBuilder(1000, isTTF=True)
    fb.font.recalcTimestamp = False
    fb.font["head"].created = fb.font["head"].modified = 3800000000
    fb.font["head"].fontRevision = 3.001
    fb.setupGlyphOrder(list(glyphs))
    fb.setupCharacterMap(cmap)
    fb.setupGlyf(glyphs)
    fb.setupHorizontalMetrics(metrics)
    fb.setupHorizontalHeader(ascent=900, descent=-200)
    fb.setupNameTable(dict(
        familyName="Orbit Symbols 3.0",
        styleName="Regular",
        uniqueFontIdentifier="Orbit Symbols 3.001",
        fullName="Orbit Symbols 3.0 Regular",
        psName="OrbitSymbols3-Regular",
        version="Version 3.001",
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
