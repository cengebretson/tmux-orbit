package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// orbitFont and orbitRanges must match the mapping printed by scripts/install-font.sh.
// The Powerline slots added by --caps are optional, so doctor does not require them.
const (
	orbitFont   = "Orbit Symbols 3.0"
	orbitRanges = "U+F5000-U+F502F,U+F5100-U+F51FC,U+F5700-U+F5705,U+F5800-U+F586F,U+FDD0-U+FDD7"
)

// parseRange reads U+XXXX or U+XXXX-U+YYYY.
func parseRange(s string) (lo, hi rune, ok bool) {
	from, to, ranged := strings.Cut(strings.TrimSpace(s), "-")
	if !ranged {
		to = from
	}
	var ends [2]rune
	for i, point := range []string{from, to} {
		digits, found := strings.CutPrefix(strings.ToUpper(strings.TrimSpace(point)), "U+")
		n, err := strconv.ParseInt(digits, 16, 32)
		if !found || err != nil || n < 0 || n > 0x10FFFF {
			return 0, 0, false
		}
		ends[i] = rune(n)
	}
	return ends[0], ends[1], ends[0] <= ends[1]
}

// missingRanges returns the Orbit ranges that a Ghostty config does not fully map
// to Orbit Symbols. Ghostty gives the last matching entry precedence.
func missingRanges(config string) []string {
	type mapping struct {
		lo, hi rune
		orbit  bool
	}
	var maps []mapping
	for line := range strings.Lines(config) {
		key, value, _ := strings.Cut(line, "=")
		if strings.TrimSpace(key) != "font-codepoint-map" {
			continue
		}
		ranges, family, found := strings.Cut(strings.Trim(strings.TrimSpace(value), `"`), "=")
		if !found {
			continue
		}
		orbit := strings.EqualFold(strings.TrimSpace(family), orbitFont)
		for _, r := range strings.Split(ranges, ",") {
			if lo, hi, ok := parseRange(r); ok {
				maps = append(maps, mapping{lo, hi, orbit})
			}
		}
	}
	mapped := func(c rune) bool {
		for i := len(maps) - 1; i >= 0; i-- {
			if c >= maps[i].lo && c <= maps[i].hi {
				return maps[i].orbit
			}
		}
		return false
	}
	var missing []string
	for _, want := range strings.Split(orbitRanges, ",") {
		lo, hi, _ := parseRange(want)
		for c := lo; c <= hi; c++ {
			if !mapped(c) {
				missing = append(missing, want)
				break
			}
		}
	}
	return missing
}

// ghosttyAttached reports whether this shell or any tmux client runs in Ghostty.
func ghosttyAttached() bool {
	if os.Getenv("TERM_PROGRAM") == "ghostty" || strings.Contains(os.Getenv("TERM"), "ghostty") {
		return true
	}
	clients, err := tm("list-clients", "-F", "#{client_termname} #{client_termtype}")
	return err == nil && strings.Contains(strings.ToLower(clients), "ghostty")
}

// ghosttyBinary finds Ghostty on PATH or in the usual macOS application folders.
func ghosttyBinary() string {
	if path, err := exec.LookPath("ghostty"); err == nil {
		return path
	}
	home, _ := os.UserHomeDir()
	for _, root := range []string{"/Applications", filepath.Join(home, "Applications")} {
		path := filepath.Join(root, "Ghostty.app", "Contents", "MacOS", "ghostty")
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			return path
		}
	}
	return ""
}

// ghosttyMapping checks that Ghostty maps every Orbit range to the installed font.
// +show-config resolves included files and prints settings without opening a window.
func (d *doctorReport) ghosttyMapping() {
	if !ghosttyAttached() {
		return
	}
	binary := ghosttyBinary()
	if binary == "" {
		d.row("INFO", "Ghostty map", "not checked · Ghostty runs on another computer")
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	config, err := exec.CommandContext(ctx, binary, "+show-config").Output()
	if err != nil {
		d.row("INFO", "Ghostty map", "not checked · could not read the Ghostty configuration")
		return
	}
	d.ghosttyRanges(string(config))
}

func (d *doctorReport) ghosttyRanges(config string) {
	missing := missingRanges(config)
	switch len(missing) {
	case 0:
		d.row("OK", "Ghostty map", "covers all Orbit Symbols ranges")
	case strings.Count(orbitRanges, ",") + 1:
		d.row("WARN", "Ghostty map", "not set · run scripts/install-font.sh to print it")
	default:
		d.row("WARN", "Ghostty map", "missing "+strings.Join(missing, ", ")+" · run scripts/install-font.sh to print the full line")
	}
}
