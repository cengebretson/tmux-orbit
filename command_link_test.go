package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCommandLink(t *testing.T) {
	for _, scenario := range []string{"source", "plugin", "existing", "dangling", "other", "disabled"} {
		t.Run(scenario, func(t *testing.T) {
			home, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			t.Setenv("HOME", home)
			t.Setenv("PATH", home)
			t.Setenv("ORBIT_AUTO_LINK", "1")
			dest := filepath.Join(home, ".local", "bin", "orbit")
			write := func(path string) {
				if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte("fixture"), 0755); err != nil {
					t.Fatal(err)
				}
			}
			exe := filepath.Join(home, "project", "tmux-orbit")
			want := exe
			switch scenario {
			case "plugin":
				exe = filepath.Join(home, "project", ".bin", "tmux-orbit-1.0.0")
				want = filepath.Join(home, "project", "scripts", "launch.sh")
				write(want)
			case "existing":
				write(dest)
			case "dangling":
				if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
					t.Fatal(err)
				}
				want = "unavailable"
				if err := os.Symlink(want, dest); err != nil {
					t.Fatal(err)
				}
			case "other":
				write(filepath.Join(home, "orbit"))
			case "disabled":
				t.Setenv("ORBIT_AUTO_LINK", "0")
			}
			write(exe)
			for range 2 {
				if err := linkOrbitCommand(exe); err != nil {
					t.Fatal(err)
				}
			}
			switch scenario {
			case "disabled", "other":
				if _, err := os.Lstat(dest); !os.IsNotExist(err) {
					t.Fatal("unexpected link")
				}
			case "existing":
				if b, err := os.ReadFile(dest); err != nil || string(b) != "fixture" {
					t.Fatal("existing command changed")
				}
			default:
				if path, err := os.Readlink(dest); err != nil || path != want {
					t.Fatal(path, err)
				}
			}
		})
	}
}
