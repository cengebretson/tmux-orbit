package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Keep the short command independent of TPM's versioned binary cache.
func ensureOrbitCommand() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return linkOrbitCommand(exe)
}

func linkOrbitCommand(exe string) error {
	if os.Getenv("ORBIT_AUTO_LINK") == "0" {
		return nil
	}
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return err
	}
	dest := filepath.Join(home, ".local", "bin", "orbit")
	if _, err := os.Lstat(dest); !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if _, err := exec.LookPath("orbit"); !errors.Is(err, exec.ErrNotFound) {
		return nil
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return err
	}
	target := exe
	if dir := filepath.Dir(exe); filepath.Base(dir) == ".bin" && strings.HasPrefix(filepath.Base(exe), "tmux-orbit-") {
		target = filepath.Join(filepath.Dir(dir), "scripts", "launch.sh")
		info, err := os.Stat(target)
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
			return nil
		}
	} else if filepath.Base(exe) != "tmux-orbit" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		return err
	}
	if err := os.Symlink(target, dest); !errors.Is(err, os.ErrExist) {
		return err
	}
	return nil
}
