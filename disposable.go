package main

import (
	"context"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var defaultDisposable = []string{".venv/", ".cache/", "test-results/", "node_modules/", ".pytest_cache/", "__pycache__/", ".vite/", "dist/", "build/", "coverage/", "*.pyc", "*.mo"}

// Only the primary checkout's local Git config can replace the defaults.
// An empty override disables disposal. Never read patterns from the branch.
func disposableRules(ctx context.Context, root string) ([]string, bool) {
	raw, err := treeGit(ctx, root, "config", "--local", "--null", "--get-all", "orbit.disposable")
	if err != nil {
		if e, ok := err.(*exec.ExitError); ok && e.ExitCode() == 1 {
			return defaultDisposable, true
		}
		return nil, false
	}
	rules := strings.Split(strings.TrimSuffix(raw, "\x00"), "\x00")
	for _, rule := range rules {
		if rule == "" {
			return nil, len(rules) == 1
		}
		pattern := strings.TrimSuffix(rule, "/")
		if !filepath.IsLocal(pattern) || filepath.Clean(pattern) != pattern || pattern == "." || safe(pattern) != pattern {
			return nil, false
		}
		if _, err := filepath.Match(pattern, ""); err != nil {
			return nil, false
		}
	}
	return rules, true
}

func protectedIgnored(name string) bool {
	for _, part := range strings.Split(strings.ToLower(name), "/") {
		switch part {
		case "media", "uploads", "secrets", ".git", ".hg", ".svn", ".ssh", ".aws", ".gnupg", ".netrc", ".npmrc", ".pypirc", ".kube", "id_rsa", "id_ed25519", "pg_version", "ibdata1", "dump.rdb":
			return true
		}
		if strings.HasPrefix(part, ".env") {
			return true
		}
		switch filepath.Ext(part) {
		case ".db", ".sqlite", ".sqlite3", ".sql", ".dump", ".pem", ".key", ".p12", ".pfx", ".crt", ".jks", ".kdbx":
			return true
		}
	}
	return false
}

func disposableMatch(name string, rules []string) bool {
	dir := strings.HasSuffix(name, "/")
	path := strings.TrimSuffix(name, "/")
	if protectedIgnored(path) {
		return false
	}
	for _, rule := range rules {
		if strings.HasSuffix(rule, "/") != dir {
			continue
		}
		pattern := strings.TrimSuffix(rule, "/")
		candidate := path
		if !strings.Contains(pattern, "/") {
			candidate = filepath.Base(path)
		}
		if ok, _ := filepath.Match(pattern, candidate); ok {
			return true
		}
	}
	return false
}

func generatedSafe(ctx context.Context, root, name string) bool {
	path := filepath.Join(root, name)
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil || resolved != path {
		return false
	}
	info, err := os.Lstat(path)
	if err != nil || info.IsDir() != strings.HasSuffix(name, "/") {
		return false
	}
	if !info.IsDir() {
		return info.Mode().IsRegular()
	}
	kind := filepath.Base(path)
	if kind == ".venv" {
		return pythonEnv(ctx, root, path)
	}
	return filepath.WalkDir(path, func(p string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if protectedIgnored(entry.Name()) {
			return fs.ErrPermission
		}
		if entry.Type()&os.ModeSymlink != 0 {
			if kind == "node_modules" && workspaceLink(root, p) {
				return nil
			}
			// Package managers put executable links in node_modules/.bin.
			// WalkDir never follows those links.
			if filepath.Base(filepath.Dir(p)) == ".bin" && filepath.Base(filepath.Dir(filepath.Dir(p))) == "node_modules" {
				return nil
			}
			return fs.ErrPermission
		}
		if !entry.IsDir() && (!entry.Type().IsRegular() || !knownOutput(kind, entry.Name())) {
			return fs.ErrPermission
		}
		return nil
	}) == nil
}

type ignoredPlan struct {
	copies, generated string
	uniqueEnv         bool
	blockedPath       string
}

func (t worktree) planIgnored(ctx context.Context) (ignoredPlan, bool) {
	if !filepath.IsAbs(t.root) || !filepath.IsAbs(t.path) || inTree(t.root, t.path) || t.ignored == "" {
		return ignoredPlan{}, false
	}
	rules, ok := disposableRules(ctx, t.root)
	if !ok {
		return ignoredPlan{}, false
	}
	for _, name := range strings.Split(t.ignored, "\x00") {
		if strings.HasPrefix(strings.ToLower(filepath.Base(name)), ".env") && (filepath.Base(name) != name || !sameRegularFile(filepath.Join(t.root, name), filepath.Join(t.path, name))) {
			return ignoredPlan{uniqueEnv: true, blockedPath: name}, false
		}
	}
	var copies, generated []string
	for _, name := range strings.Split(t.ignored, "\x00") {
		path := strings.TrimSuffix(name, "/")
		if ctx.Err() != nil || !filepath.IsLocal(path) || filepath.Clean(path) != path || path == "." || safe(name) != name {
			return ignoredPlan{}, false
		}
		if len(rules) > 0 && len(copies) < 32 && filepath.Base(name) != name && t.outputCopy(name) {
			copies = append(copies, name)
			continue
		}
		if disposableMatch(name, rules) || len(rules) > 0 && t.generatedMarker(ctx, name) {
			generated = append(generated, name)
			continue
		}
		if protectedIgnored(name) && !strings.HasPrefix(strings.ToLower(name), ".env") || filepath.Base(name) != name || len(copies) >= 32 || !sameRegularFile(filepath.Join(t.root, name), filepath.Join(t.path, name)) {
			return ignoredPlan{blockedPath: name}, false
		}
		copies = append(copies, name)
	}
	head, err := treeGit(ctx, t.path, "rev-parse", "--verify", "HEAD")
	if err != nil || head != t.head {
		return ignoredPlan{}, false
	}
	ref, err := treeGit(ctx, t.path, "symbolic-ref", "--quiet", "HEAD")
	if err != nil || ref != "refs/heads/"+t.branch {
		return ignoredPlan{}, false
	}
	for _, name := range generated {
		if !generatedSafe(ctx, t.path, name) {
			return ignoredPlan{blockedPath: name}, false
		}
	}
	return ignoredPlan{copies: strings.Join(copies, "\x00"), generated: strings.Join(generated, "\x00")}, true
}

func (t worktree) recheckIgnored(ctx context.Context) bool {
	plan, ok := t.planIgnored(ctx)
	if !ok || plan != t.plan {
		return false
	}
	status, err := treeGit(ctx, t.path, "status", "--porcelain=v1", "-z", "--untracked-files=normal", "--ignored=matching", "--ignore-submodules=none")
	return err == nil && status == "!! "+strings.ReplaceAll(t.ignored, "\x00", "\x00!! ")+"\x00"
}
