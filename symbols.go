package main

import (
	_ "embed"
	"strings"
)

const orbyBase = 0xF5100

var orbyNames = [...]string{"visor", "scout", "mini"}

// One letter per 200 ms tick. a–p select faces and q–x select satellite positions.
//
//go:embed font/v2/loop.txt
var loopText string

var orbyLoop = strings.TrimSpace(loopText)

// Expressions shared by every Orby style, in font order.
const (
	orbyAwake    = 0
	orbySleep    = 10
	orbySurprise = 12
)

func orbyGlyph(variant, expression int) string {
	if variant == 0 {
		if expression >= 16 {
			expression = 0
		}
		return string(rune(symbolBase + expression))
	}
	offset := [...]int{0, 0, 48, 64}[variant] + expression
	if expression >= 16 {
		offset = 80 + 8*(variant-1) + expression - 16
	}
	return string(rune(orbyBase + offset))
}

// Only translate glyphs selected by Orbit. Never rewrite user text or pane captures.
const sessionIcon = "\uf12e" // Nerd Font puzzle piece

const symbolBase = 0xF5000

// Offsets follow font/build.py. The first 16 slots are the robot faces.
var symbolIndex = map[string]int{
	"󰚩": 0, "◉": 16, "󰕮": 17, "󰆍": 18, "": 18, "agents": 19,
	"󰋚": 20, "": 21, "󱐋": 22, "": 23, "󰈈": 24, "": 25, "✓": 25,
	"○": 26, "󰒲": 27, "★": 28, "": 28, "󰉋": 29, "": 29, "󰊢": 30, "": 30,
	"": 32, "◧": 33, "◫": 34, "": 35, "󰓹": 36, "↵": 37, "▶": 38,
	"×": 39, "󰍃": 40, "✳": 41, "▼": 42, "collapse": 43, "?": 44, "copy": 45, "◆": 46, "✦": 47,
}

func (m *model) symbol(standard string) string {
	if !m.plain && m.icons.pinned != "" && (standard == "★" || standard == "") {
		return m.icons.pinned
	}
	if m.orbitSymbols && !m.plain {
		if standard == sessionIcon {
			return "\U000F51E4" // @orbit_header_session in font/v2/header.conf
		}
		if i, ok := symbolIndex[standard]; ok {
			if m.orby > 0 {
				if i == 0 {
					i = 104
				} // Codex has a separate identity glyph.
				return string(rune(orbyBase + i))
			}
			return string(rune(symbolBase + i))
		}
	}
	return standard
}

func (m *model) disclosure(closed bool) string {
	if closed && m.orbitSymbols && !m.plain {
		return m.symbol("collapse")
	}
	return m.symbol(disclosure(closed))
}

// Each frame lasts 200ms. Pause between gestures so the face stays readable.
var faceLoop = [...]int{
	0, 0, 0, 0, 0, 0, 0, 1, 0, 0,
	2, 2, 2, 0, 0, 3, 3, 3, 0, 0,
	4, 4, 4, 4, 0, 0, 0, 5, 5, 5,
	0, 0, 0, 0, 1, 0, 0, 0, 0, 0,
	6, 6, 6, 7, 7, 7, 8, 8, 9, 0,
}

func (m *model) face() string {
	i := 0
	if m.orby > 0 {
		if !m.static && len(m.icons.frames) > 0 {
			i = int(orbyLoop[m.now.UnixMilli()/200%int64(len(orbyLoop))] - 'a')
		}
		return orbyGlyph(m.orby, i)
	}
	if !m.static && len(m.icons.frames) > 0 {
		i = faceLoop[m.now.UnixMilli()/200%int64(len(faceLoop))]
	}
	return string(rune(symbolBase + i))
}
