package main

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

func mapSize(w, h int) (int, int) { return w - 4, min(11, max(5, h/2)) }

type paneBox struct {
	x, y, end, bottom int
	pane              pane
}

// Use the separator cell shared by neighboring panes as their boundary.
func (m *model) mapBoxes(r row, w, h int) []paneBox {
	var panes []pane
	width, height := 0, 0
	for _, p := range m.ps {
		if p.session != r.session || p.window != r.window {
			continue
		}
		if p.width <= 0 || p.height <= 0 || p.x < 0 || p.y < 0 {
			return nil
		}
		width = max(width, p.x+p.width+1)
		height = max(height, p.y+p.height+1)
		panes = append(panes, p)
	}
	if len(panes) < 2 || w < 24 {
		return nil
	}
	cols, rows := mapSize(w, h)
	var boxes []paneBox
	covered := 0
	for _, p := range panes {
		x := p.x * (cols - 1) / width
		y := p.y * (rows - 1) / height
		end := (p.x + p.width + 1) * (cols - 1) / width
		bottom := (p.y + p.height + 1) * (rows - 1) / height
		if end-x < 4 || bottom-y < 2 {
			return nil
		}
		for _, b := range boxes {
			if x < b.end && end > b.x && y < b.bottom && bottom > b.y {
				return nil
			}
		}
		covered += (end - x) * (bottom - y)
		boxes = append(boxes, paneBox{x, y, end, bottom, p})
	}
	// Never expose hidden click targets if geometry is incomplete.
	if covered != (cols-1)*(rows-1) {
		return nil
	}
	return boxes
}

func (m *model) windowMap(r row, w, h int) []string {
	boxes := m.mapBoxes(r, w, h)
	if len(boxes) == 0 {
		return nil
	}
	cols, rows := mapSize(w, h)
	// Join edges by combining north, east, south and west bits at intersections.
	grid := make([]byte, rows*cols)
	for _, b := range boxes {
		for _, y := range []int{b.y, b.bottom} {
			for x := b.x; x < b.end; x++ {
				grid[y*cols+x] |= 2
				grid[y*cols+x+1] |= 8
			}
		}
		for _, x := range []int{b.x, b.end} {
			for y := b.y; y < b.bottom; y++ {
				grid[y*cols+x] |= 4
				grid[(y+1)*cols+x] |= 1
			}
		}
	}
	glyph := []rune(" │─╰││╭├─╯─┴╮┤┬┼")
	lines := make([]string, 0, rows)
	for y := 0; y < rows; y++ {
		var line strings.Builder
		line.WriteString(paint("  ", text, mantle, false))
		for x := 0; x < cols; {
			if mask := grid[y*cols+x]; mask != 0 {
				line.WriteString(paint(string(glyph[mask]), muted, mantle, false))
				x++
				continue
			}
			found := false
			for _, b := range boxes {
				if x != b.x+1 || y <= b.y || y >= b.bottom {
					continue
				}
				p := b.pane
				on := r.kind == leaf && p.id == r.id || r.kind == window && p.focused
				bg, fg := mantle, text
				if m.hoverPane == p.target() {
					bg, fg = tint(mauve), lavender
				} else if on {
					bg, fg = tint(blue), sapphire
				}
				label := ""
				center := (b.y + b.bottom) / 2
				tracked := p.running || p.claimed || p.state != ""
				if y == center {
					name := first(p.label, p.command)
					if tracked {
						name = p.agent
					}
					label = p.number + " " + name
					if on {
						label = "›" + label
					}
				} else if y == center+1 && tracked {
					label = p.status()
					fg = hue(p)
				}
				space := b.end - x
				line.WriteString(fill(paint(ansi.Truncate(label, space, "…"), fg, bg, on), space, bg))
				x = b.end
				found = true
				break
			}
			if !found {
				return nil
			}
		}
		lines = append(lines, fill(line.String(), w, mantle))
	}
	return append(lines, fill(paint("  Click a pane to jump", muted, mantle, false), w, mantle))
}

// Coordinates are relative to the body, after the header and outer margins.
func (m *model) mapTarget(x, y int) string {
	r := m.selected()
	if m.tab != workspace || !m.preview || m.terminal || m.err != nil || r.key == "" || r.kind == session || r.single {
		return ""
	}
	w, h := m.panelWidth(), m.bodyHeight()-2
	x -= m.leftWidth() + m.gap() + 1
	if x < 0 || x >= w || y < 1 || y > h {
		return ""
	}
	// The window summary and the pane location each occupy one line.
	y -= 2
	if h >= 10 {
		y--
	}
	if m.offset > 0 {
		y += min(m.offset, len(m.details(w, h))-h)
	}
	x -= 2
	for _, b := range m.mapBoxes(r, w, h) {
		if x > b.x && x < b.end && y > b.y && y < b.bottom {
			return b.pane.target()
		}
	}
	return ""
}
