package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGhosttyMissingRanges(t *testing.T) {
	full := "font-codepoint-map = " + orbitRanges + "=" + orbitFont + "\n"
	for name, tc := range map[string]struct{ config, missing string }{
		"complete":         {full, ""},
		"quoted":           {`font-codepoint-map = "` + orbitRanges + "=" + orbitFont + "\"\n", ""},
		"one per line":     {"font-codepoint-map = " + strings.ReplaceAll(orbitRanges, ",", "="+orbitFont+"\nfont-codepoint-map = ") + "=" + orbitFont, ""},
		"unset":            {"font-family = JetBrains Mono\n", orbitRanges},
		"old release":      {strings.Replace(full, ",U+FDD0-U+FDD7", "", 1), "U+FDD0-U+FDD7"},
		"partial range":    {strings.Replace(full, "U+F51FC", "U+F51EE", 1), "U+F5100-U+F51FC"},
		"other font":       {strings.Replace(full, orbitFont, "Orbit Caps", 1), orbitRanges},
		"later override":   {full + "font-codepoint-map = U+F5700=Other\n", "U+F5700-U+F5705"},
		"later correction": {"font-codepoint-map = U+F5700=Other\n" + full, ""},
		"malformed":        {"font-codepoint-map = nonsense\nfont-codepoint-map = U+ZZ=" + orbitFont + "\n" + full, ""},
	} {
		if got := strings.Join(missingRanges(tc.config), ","); got != tc.missing {
			t.Errorf("%s: got %q, want %q", name, got, tc.missing)
		}
	}
}

// The installer, README and doctor each carry the ranges. Keep them in step.
func TestGhosttyRangesMatchInstaller(t *testing.T) {
	for _, path := range []string{"scripts/install-font.sh", "README.md"} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), orbitRanges) || !strings.Contains(string(data), orbitFont) {
			t.Errorf("%s does not contain the ranges doctor checks", path)
		}
	}
}

func TestDoctorGhosttyMapping(t *testing.T) {
	for name, tc := range map[string]struct{ terminal, script, expected string }{
		"other terminal": {"xterm-kitty", "exit 1", ""},
		"current":        {"xterm-ghostty", "echo 'font-codepoint-map = " + orbitRanges + "=" + orbitFont + "'", "OK"},
		"outdated":       {"xterm-ghostty", "echo 'font-codepoint-map = U+F5000-U+F586F=" + orbitFont + "'", "missing U+FDD0-U+FDD7"},
		"unset":          {"xterm-ghostty", "echo 'theme = private-value'", "not set"},
		"unreadable":     {"xterm-ghostty", "echo private-value; echo private-value >&2; exit 1", "could not read"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("PATH", dir)
			t.Setenv("TERM", tc.terminal)
			t.Setenv("TERM_PROGRAM", "")
			script := "#!/bin/sh\n[ \"$1\" = +show-config ] || exit 9\n" + tc.script + "\n"
			if err := os.WriteFile(filepath.Join(dir, "ghostty"), []byte(script), 0700); err != nil {
				t.Fatal(err)
			}
			var out strings.Builder
			d := doctorReport{out: &out}
			d.ghosttyMapping()
			if d.failed || !strings.Contains(out.String(), tc.expected) || (tc.expected == "") != (out.Len() == 0) {
				t.Fatalf("%q", out.String())
			}
			if strings.Contains(out.String(), "private-value") || strings.Contains(out.String(), dir) {
				t.Fatal("leaked configuration: " + out.String())
			}
		})
	}
}
