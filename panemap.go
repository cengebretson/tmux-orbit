package main

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// Use the separator cell shared by neighboring panes as their boundary.
func (m *model) windowMap(r row, w, h int) []string {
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
	cols, rows := w-4, min(11, max(5, h/2))
	type rect struct {
		x, y, end, bottom int
		pane              pane
	}
	var boxes []rect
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
		boxes = append(boxes, rect{x, y, end, bottom, p})
	}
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
		line.WriteString(paint("  ", text, base, false))
		for x := 0; x < cols; {
			if mask := grid[y*cols+x]; mask != 0 {
				line.WriteString(paint(string(glyph[mask]), muted, base, false))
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
				bg, fg := base, text
				if on {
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
		lines = append(lines, fill(line.String(), w, base))
	}
	return lines
}
