package main

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/csv"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// A virtual environment can also contain editable source or private data.
// Require a tracked lock, normal venv scaffolding, and package RECORD hashes
// for installed files. Never run the environment's interpreter.
func pythonEnv(ctx context.Context, root, path string) bool {
	if !regularIn(path, "pyvenv.cfg") {
		return false
	}
	cfg, err := os.ReadFile(filepath.Join(path, "pyvenv.cfg"))
	if err != nil || !strings.HasPrefix(string(cfg), "home = ") || !strings.Contains(string(cfg), "\nversion = ") {
		return false
	}
	locked := false
	for _, lock := range []string{"uv.lock", "poetry.lock", "Pipfile.lock", "requirements.lock"} {
		dir := filepath.Dir(path)
		if !regularIn(dir, lock) {
			continue
		}
		rel, err := filepath.Rel(root, filepath.Join(dir, lock))
		if err != nil {
			return false
		}
		if _, err = treeGit(ctx, root, "--literal-pathspecs", "ls-files", "--error-unmatch", "--", rel); err == nil {
			locked = true
			break
		}
	}
	if !locked {
		return false
	}
	files := map[string]bool{}
	hashes := map[string]string{}
	err = filepath.WalkDir(path, func(p string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		rel := strings.TrimPrefix(p, path+"/")
		cert := strings.HasSuffix(p, "/site-packages/pip/_vendor/certifi/cacert.pem")
		if protectedIgnored(entry.Name()) && !cert {
			return fs.ErrPermission
		}
		if entry.IsDir() {
			return nil
		}
		if entry.Type()&os.ModeSymlink != 0 && filepath.Dir(rel) == "bin" && strings.HasPrefix(entry.Name(), "python") && strings.Trim(strings.TrimPrefix(entry.Name(), "python"), ".0123456789") == "" {
			return nil
		}
		if !entry.Type().IsRegular() {
			return fs.ErrPermission
		}
		switch rel {
		case "pyvenv.cfg", "bin/activate", "bin/activate.fish", "bin/activate.csh", "bin/Activate.ps1":
			return nil
		}
		if strings.HasSuffix(rel, ".pyc") && filepath.Base(filepath.Dir(rel)) == "__pycache__" {
			return nil
		}
		if entry.Name() == "RECORD" && strings.HasSuffix(filepath.Dir(p), ".dist-info") && filepath.Base(filepath.Dir(filepath.Dir(p))) == "site-packages" {
			return readPackageRecord(path, p, hashes)
		}
		files[p] = true
		return nil
	})
	if err != nil || len(hashes) == 0 || len(files) == 0 {
		return false
	}
	for p := range files {
		if ctx.Err() != nil || hashes[p] == "" || !matchesPackageHash(p, hashes[p]) {
			return false
		}
	}
	return true
}

func readPackageRecord(root, path string, hashes map[string]string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	records := csv.NewReader(io.LimitReader(f, 8<<20))
	records.FieldsPerRecord = 3
	for {
		row, err := records.Read()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if !strings.HasPrefix(row[1], "sha256=") {
			continue
		}
		target := filepath.Join(filepath.Dir(filepath.Dir(path)), row[0])
		if !inTree(target, root) {
			return fs.ErrPermission
		}
		hashes[target] = row[1]
	}
}

func matchesPackageHash(path, expected string) bool {
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()
	sum := sha256.New()
	_, err = io.Copy(sum, file)
	return err == nil && expected == "sha256="+base64.RawURLEncoding.EncodeToString(sum.Sum(nil))
}
