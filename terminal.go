package main

import (
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
)

// tmux resolves a session or window target to its active pane, which can
// differ from the first matching pane used to build the tree row.
func (r row) previewSource(ps []pane) pane {
	if r.kind != leaf && r.key != "" {
		for _, p := range ps {
			if p.session == r.session && p.focused &&
				((r.kind == session && p.current) || (r.kind == window && p.window == r.window)) {
				return p
			}
		}
	}
	return r.pane
}

func capturePane(gen int, target string) tea.Cmd {
	return func() tea.Msg {
		raw, err := tm("capture-pane", "-p", "-e", "-S", "-60", "-t", target)
		if err != nil {
			return captured{gen, "Terminal unavailable"}
		}
		return captured{gen, terminalText(raw)}
	}
}

// Rebuild only printable text and SGR styles. A capture may change color
// mid-line or carry it over a newline. Each rendered line must stand alone.
func terminalText(raw string) string {
	var out, run strings.Builder
	var style uv.Style
	flush := func() {
		if run.Len() == 0 {
			return
		}
		out.WriteString(style.Styled(run.String()))
		run.Reset()
	}
	parser := ansi.NewParser()
	parser.SetHandler(ansi.Handler{
		Print: func(r rune) {
			if !unicode.IsControl(r) {
				run.WriteRune(r)
			}
		},
		Execute: func(b byte) {
			if b == '\n' {
				flush()
				out.WriteByte('\n')
			}
		},
		HandleCsi: func(cmd ansi.Cmd, params ansi.Params) {
			if cmd != 'm' {
				return
			}
			flush()
			uv.ReadStyle(params, &style)
			style.Attrs &^= uv.AttrBlink | uv.AttrRapidBlink
		},
	})
	parser.Parse([]byte(raw))
	flush()
	return strings.TrimRight(out.String(), "\n")
}
