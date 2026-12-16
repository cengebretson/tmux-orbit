package main

import (
	"github.com/charmbracelet/x/ansi"
	"strconv"
	"strings"
)

// Read the resolved animation so Attention's built-in styles work too.
const statusFormat = "#{@tmux_attention_icon_input}\t#{@tmux_attention_icon_blocked}\t#{@tmux_attention_icon_review}\t#{@tmux_attention_icon_done}\t#{@tmux_attention_icon_idle}\t#{@tmux_attention_icon_snoozed}\t#{@tmux_attention_icon_working}\t#{@tmux_attention_working_animation}\t#{@tmux_attention_working_spinner}\t#{@tmux_attention_icon_pinned}"

type statusIcons struct {
	input, blocked, review, done, idle, snoozed, working, pinned string
	frames                                                       []string
	period                                                       int64
}

func defaultIcons() statusIcons {
	return statusIcons{input: "󱐋", blocked: "", review: "󰈈", done: "", idle: "○", snoozed: "󰒲", working: "✦", frames: []string{"✧", "✦", "✶", "✦"}, period: 200}
}

func parseIcons(raw string) statusIcons {
	icons := defaultIcons()
	fields := strings.Split(raw, "\t")
	if len(fields) != 10 {
		return icons
	}
	for i, dest := range []*string{&icons.input, &icons.blocked, &icons.review, &icons.done, &icons.idle, &icons.snoozed, &icons.working} {
		if glyph := safe(fields[i]); ansi.StringWidth(glyph) == 1 {
			*dest = glyph
		}
	}
	if pin := safe(fields[9]); ansi.StringWidth(pin) == 1 && strings.TrimSpace(pin) != "" {
		icons.pinned = pin
	}
	if fields[7] == "off" {
		icons.frames = nil
		return icons
	}
	if fields[7] != "on" {
		return icons
	}
	icons.frames = nil
	ticks, body, ok := strings.Cut(strings.TrimPrefix(fields[8], "#{A/"), ":")
	n, err := strconv.ParseInt(ticks, 10, 32)
	if !ok || err != nil || n < 1 || !strings.HasSuffix(body, "}") {
		return icons
	}
	frames := strings.Split(strings.TrimSuffix(body, "}"), ",")
	for i, f := range frames {
		frames[i] = safe(f)
		if ansi.StringWidth(frames[i]) != 1 {
			return icons
		}
	}
	icons.frames = frames
	icons.period = n * 100
	return icons
}

func (m *model) workingGlyph() string {
	if m.plain {
		return "●"
	}
	if m.orbitSymbols {
		return m.face()
	}
	if m.static || len(m.icons.frames) == 0 {
		return m.icons.working
	}
	return m.icons.frames[(m.now.UnixMilli()/m.icons.period)%int64(len(m.icons.frames))]
}
