package main

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

type doctorPanel struct {
	version string
	checks  []doctorCheck
	at      time.Time
}

type doctorResult struct {
	dialog *dialog
	doctorPanel
}

// Each request owns a distinct dialog. Late results cannot reopen or
// overwrite a panel after the user leaves and comes back.
func (m *model) openDoctor() tea.Cmd {
	d := &dialog{key: "doctor", doctor: &doctorPanel{}}
	m.overlay = d
	return func() tea.Msg {
		var report doctorReport
		report.check(false)
		return doctorResult{d, doctorPanel{version: strings.TrimSpace(version), checks: report.checks, at: time.Now()}}
	}
}

func (m *model) doctorKey(d *dialog, k string) tea.Cmd {
	if d.doctor.at.IsZero() {
		return nil
	}
	if k == "f8" {
		return m.openDoctor()
	}
	box := d.bounds(m.innerWidth(), m.bodyHeight())
	page := max(1, box.height-4)
	end := max(0, len(d.doctor.lines(box.width-2))-page)
	d.index = min(end, d.index)
	switch k {
	case "down":
		d.index++
	case "up":
		d.index--
	case "pgdown":
		d.index += page
	case "pgup":
		d.index -= page
	case "home":
		d.index = 0
	case "end":
		d.index = end
	}
	d.index = max(0, min(d.index, end))
	return nil
}

func (p *doctorPanel) lines(w int) []string {
	if p.at.IsZero() {
		return []string{paint("  Checking your setup…", muted, crust, false)}
	}
	var lines []string
	for _, c := range p.checks {
		color := map[string]string{"OK": green, "INFO": muted, "WARN": peach, "FAIL": red}[c.status]
		label := paint(fmt.Sprintf("  %-5s ", c.status), color, crust, true) + paint(fmt.Sprintf("%-14s", c.name), text, crust, true)
		indent := 22
		if w < 52 {
			lines = append(lines, label)
			indent = 4
			label = "    "
		}
		for i, part := range strings.Split(ansi.Wrap(safe(c.detail), max(1, w-indent-2), ""), "\n") {
			if i > 0 {
				label = strings.Repeat(" ", indent)
			}
			lines = append(lines, label+paint(part, muted, crust, false))
		}
	}
	return lines
}

func (p *doctorPanel) page(w, height, index int) []string {
	rows := make([]string, max(0, height-2))
	if len(rows) == 0 {
		return rows
	}
	title := "  Orbit Doctor"
	if w >= 50 && p.version != "" {
		title += "  ·  " + p.version
	}
	right := ""
	if !p.at.IsZero() {
		right = p.at.Format("15:04:05") + "  "
	}
	rows[0] = pair(paint(title, sapphire, crust, true), paint(right, muted, crust, false), w, crust)
	if len(rows) < 2 {
		return rows
	}
	lines := p.lines(w)
	size := max(1, height-4)
	start := min(index, max(0, len(lines)-size))
	stop := min(len(lines), start+size)
	copy(rows[1:], lines[start:stop])
	if height >= 5 {
		summary, fg := "Checking…", muted
		if !p.at.IsZero() {
			issues := 0
			for _, c := range p.checks {
				if c.status == "WARN" || c.status == "FAIL" {
					issues++
				}
			}
			summary, fg = "All clear", green
			if issues > 0 {
				summary, fg = fmt.Sprintf("Needs attention · %d", issues), peach
			}
		}
		count := ""
		if len(lines) > size {
			count = fmt.Sprintf("%d–%d / %d  ", start+1, stop, len(lines))
		}
		rows[len(rows)-1] = pair(paint("  "+summary, fg, crust, true), paint(count, muted, crust, false), w, crust)
	}
	return rows
}
