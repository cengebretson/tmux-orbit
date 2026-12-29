package main

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Recovery metadata stays outside tracked files. A completed snapshot is
// published only after every entry has passed a separate read and CRC check.
type recovery struct {
	root, branch, ref, oid, file string
	bytes                        int64
}

func recoveryDir(ctx context.Context, root string) (string, error) {
	dir, err := treeGit(ctx, root, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil || !filepath.IsAbs(dir) {
		return "", fmt.Errorf("missing repository")
	}
	return filepath.Join(dir, "orbit-recovery"), nil
}
func checkPrivate(path string) bool {
	s, err := os.Lstat(path)
	return err == nil && s.IsDir() && s.Mode().Perm()&0077 == 0
}
func (t worktree) snapshot(ctx context.Context) (recovery, error) {
	var v recovery
	dir, err := recoveryDir(ctx, t.root)
	if err != nil || !filepath.IsAbs(t.path) || inTree(dir, t.path) || !validCommit(t.head) {
		return v, fmt.Errorf("invalid repository")
	}
	if err = os.Mkdir(dir, 0700); err != nil && !os.IsExist(err) {
		return v, err
	}
	if !checkPrivate(dir) {
		return v, fmt.Errorf("unsafe directory")
	}
	source, err := os.OpenRoot(t.path)
	if err != nil {
		return v, err
	}
	defer source.Close()
	f, err := os.CreateTemp(dir, "pending-")
	if err != nil {
		return v, err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	z := zip.NewWriter(f)
	if err = z.SetComment(t.branch + "\n" + t.head); err != nil {
		return v, err
	}
	err = fs.WalkDir(source.FS(), ".", func(name string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if name == "." {
			return nil
		}
		if d.Name() == ".git" {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		s, e := d.Info()
		if e != nil {
			return e
		}
		h, e := zip.FileInfoHeader(s)
		if e != nil {
			return e
		}
		h.Name = name
		if d.IsDir() {
			h.Name += "/"
		} else if s.Mode().IsRegular() {
			h.Method = zip.Deflate
		}
		w, e := z.CreateHeader(h)
		if e != nil {
			return e
		}
		switch {
		case d.IsDir():
			return nil
		case s.Mode()&os.ModeSymlink != 0:
			dest, e := source.Readlink(name)
			if e != nil {
				return e
			}
			_, e = io.WriteString(w, dest)
			return e
		case s.Mode().IsRegular():
			file, e := source.Open(name)
			if e != nil {
				return e
			}
			defer file.Close()
			stat, e := file.Stat()
			if e != nil || !os.SameFile(s, stat) {
				return fmt.Errorf("file replaced")
			}
			n, e := io.Copy(w, file)
			if e != nil {
				return e
			}
			after, e := file.Stat()
			if e != nil || n != s.Size() || !after.ModTime().Equal(s.ModTime()) {
				return fmt.Errorf("file changed")
			}
			return nil
		default:
			return fmt.Errorf("special file")
		}
	})
	if err != nil {
		return v, err
	}
	if err = z.Close(); err != nil {
		return v, err
	}
	if err = f.Sync(); err != nil {
		return v, err
	}
	if err = f.Close(); err != nil {
		return v, err
	}
	if err = readSnapshot(ctx, f.Name(), nil); err != nil {
		return v, err
	}
	stat, err := os.Stat(f.Name())
	if err != nil {
		return v, err
	}
	dest := filepath.Join(dir, time.Now().UTC().Format("20060102T150405Z")+"-"+filepath.Base(f.Name())+".zip")
	if err = os.Link(f.Name(), dest); err != nil {
		return v, err
	}
	return recovery{root: t.root, branch: t.branch, oid: t.head, file: dest, bytes: stat.Size()}, nil
}

// Extract into a newly created private directory, never over an existing
// checkout. Links are created last and are never followed during extraction.
func readSnapshot(ctx context.Context, path string, dst *os.Root) error {
	z, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	defer z.Close()
	links := map[string]string{}
	for _, f := range z.File {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		name := strings.TrimSuffix(f.Name, "/")
		if !fs.ValidPath(name) || strings.Contains("/"+strings.ToLower(name)+"/", "/.git/") {
			return fmt.Errorf("invalid entry")
		}
		if f.FileInfo().IsDir() {
			if dst != nil {
				if err = dst.MkdirAll(name, 0700); err != nil {
					return err
				}
			}
			continue
		}
		r, e := f.Open()
		if e != nil {
			return e
		}
		if dst == nil {
			_, e = io.Copy(io.Discard, r)
		} else if f.Mode()&os.ModeSymlink != 0 {
			var b []byte
			b, e = io.ReadAll(io.LimitReader(r, 65537))
			if len(b) > 65536 {
				e = fmt.Errorf("link too long")
			}
			links[name] = string(b)
		} else {
			var out *os.File
			out, e = dst.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, f.Mode().Perm()&0700)
			if e == nil {
				_, e = io.Copy(out, r)
				if closeErr := out.Close(); e == nil {
					e = closeErr
				}
			}
		}
		r.Close()
		if e != nil {
			return e
		}
	}
	for name, target := range links {
		if err = dst.Symlink(target, name); err != nil {
			return err
		}
	}
	return nil
}
func (v recovery) restore(ctx context.Context) cleanupOutcome {
	if v.file != "" {
		dir, err := recoveryDir(ctx, v.root)
		s, e := os.Lstat(v.file)
		if err != nil || e != nil || !s.Mode().IsRegular() || !checkPrivate(dir) || filepath.Dir(v.file) != dir {
			return failedCleanup("Backup unavailable")
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return failedCleanup("Home unavailable")
		}
		path, err := os.MkdirTemp(home, "orbit-restored-")
		if err != nil {
			return failedCleanup("Cannot create restore directory")
		}
		root, err := os.OpenRoot(path)
		if err == nil {
			defer root.Close()
			err = readSnapshot(ctx, v.file, root)
		}
		if err != nil {
			return failedCleanup("Incomplete restore · " + path)
		}
		return completedCleanup("Restored files · " + path)
	}
	t := worktree{root: v.root, branch: v.branch, head: v.oid}
	if !validCommit(v.oid) || v.ref != t.archiveRef() || !t.archiveAvailable(ctx) {
		return skippedCleanup("Restore blocked · branch in use")
	}
	src := "refs/heads/" + v.branch
	if _, err := treeGit(ctx, v.root, "check-ref-format", src); err != nil {
		return skippedCleanup("Invalid branch")
	}
	input := fmt.Sprintf("start\noption no-deref\nverify %s %s\noption no-deref\ncreate %s %s\nprepare\ncommit\n", v.ref, v.oid, src, v.oid)
	if _, err := treeGitInput(ctx, v.root, input, "update-ref", "--stdin"); err != nil {
		return skippedCleanup("Restore blocked · name taken or archive changed")
	}
	return completedCleanup("Restored branch · " + safe(v.branch))
}
func recoveries(ctx context.Context, root string) ([]recovery, error) {
	var entries []recovery
	raw, err := treeGit(ctx, root, "for-each-ref", "--format=%(refname) %(objectname)", "refs/orbit/archive/")
	if err != nil {
		return nil, err
	}
	for _, line := range strings.Split(raw, "\n") {
		ref, oid, ok := strings.Cut(line, " ")
		if !ok || !validCommit(oid) || !strings.HasSuffix(ref, "/"+oid) {
			continue
		}
		branch := strings.TrimSuffix(strings.TrimPrefix(ref, "refs/orbit/archive/"), "/"+oid)
		entries = append(entries, recovery{root: root, branch: branch, ref: ref, oid: oid})
	}
	dir, err := recoveryDir(ctx, root)
	if err != nil {
		return entries, err
	}
	if checkPrivate(dir) {
		files, err := os.ReadDir(dir)
		if err != nil {
			return entries, err
		}
		for _, f := range files {
			if !f.Type().IsRegular() || !strings.HasSuffix(f.Name(), ".zip") {
				continue
			}
			name := filepath.Join(dir, f.Name())
			z, e := zip.OpenReader(name)
			if e != nil {
				continue
			}
			branch, oid, _ := strings.Cut(z.Comment, "\n")
			z.Close()
			if !validCommit(oid) {
				continue
			}
			s, e := f.Info()
			if e != nil {
				continue
			}
			entries = append(entries, recovery{root: root, branch: branch, oid: oid, file: name, bytes: s.Size()})
		}
	}
	return entries, nil
}

// Preserve distinct commits formerly reachable only through a local reflog.
func logPins(ctx context.Context, t worktree, dir, ref string) (string, error) {
	log, err := treeGit(ctx, dir, "reflog", "show", "--format=%H", ref)
	if err != nil {
		return "", err
	}
	var out strings.Builder
	prefix := fmt.Sprintf("refs/orbit/recovery/%x/%s/", sha256.Sum256([]byte(t.branch+"\x00"+ref)), t.head)
	// A previous attempt may have pinned the log before a final safety check stopped removal.
	existing, err := treeGit(ctx, dir, "for-each-ref", "--format=%(refname)", prefix)
	if err != nil {
		return "", err
	}
	pinned := make(map[string]bool)
	for _, name := range strings.Fields(existing) {
		pinned[name] = true
	}
	seen := map[string]bool{t.head: true}
	for _, h := range strings.Fields(log) {
		if seen[h] {
			continue
		}
		if !validCommit(h) {
			return "", fmt.Errorf("invalid reflog")
		}
		seen[h] = true
		op := "create"
		if pinned[prefix+h] {
			op = "verify"
		}
		fmt.Fprintf(&out, "option no-deref\n%s %s %s\n", op, prefix+h, h)
	}
	return out.String(), nil
}
