package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestDisposablePatterns(t *testing.T) {
	for _, name := range []string{"client/node_modules/", ".pytest_cache/", "locale/en/foo.mo", "lib/build/", "app/dist/", "cache/__pycache__/"} {
		if !disposableMatch(name, defaultDisposable) {
			t.Error(name)
		}
	}
	for _, name := range []string{"dist", "node_modules", ".env", "media/", "lib/distinct/", "local.sqlite", "data/", "uploads/file.mo", "cache.zip"} {
		if disposableMatch(name, defaultDisposable) {
			t.Error(name)
		}
	}
	for _, name := range []string{".env.worktree", "db.sqlite3", "media/", "backup.key", "secrets/", "uploads/"} {
		if disposableMatch(name, []string{"*", "*/"}) {
			t.Error(name)
		}
	}
	if !disposableMatch("client/generated/", []string{"client/generated/"}) || disposableMatch("other/generated/", []string{"client/generated/"}) {
		t.Fatal("relative path matching")
	}
}
func TestGeneratedDirectoryGuards(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "dist")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{".env", "db.sqlite", "uploads", ".git", "link"} {
		path := filepath.Join(dir, name)
		if name == "link" {
			err = os.Symlink(root, path)
		} else {
			err = os.WriteFile(path, []byte("local"), 0600)
		}
		if err != nil {
			t.Fatal(err)
		}
		if generatedSafe(context.Background(), root, "dist/") {
			t.Error(name)
		}
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
}
