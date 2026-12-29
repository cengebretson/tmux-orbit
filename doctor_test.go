package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestDoctorNoServer(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PATH", home)
	t.Setenv("ORBIT_PLAIN", "1")
	var out strings.Builder
	if got := runDoctor([]string{"--offline"}, &out); got != 1 || !strings.Contains(out.String(), "install tmux") || !strings.Contains(out.String(), "plain text") {
		t.Fatal(got, out.String())
	}
	if entries, _ := os.ReadDir(home); len(entries) != 0 {
		t.Fatal("doctor wrote to HOME")
	}
	if runDoctor([]string{"unexpected"}, &out) != 2 || runDoctor([]string{"--help"}, &out) != 0 {
		t.Fatal("usage exit status")
	}
}

func TestDoctorCustomProviderIsNotExecuted(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	t.Setenv("ORBIT_SYMBOLS", "secret-value")
	t.Setenv("ORBIT_PLAIN", "0")
	t.Setenv("PROVIDER", filepath.Join(dir, "private-provider"))
	if err := os.WriteFile(os.Getenv("PROVIDER"), []byte("#!/bin/sh\n: > \"$PROVIDER.called\"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "tmux"), []byte(`#!/bin/sh
case "$1" in
 list-clients) printf '123\n' ;;
 display-message)
 case "$3" in
 *session_id*) echo 'session:window.pane' ;;
 *) printf 'on\tcustom\tworkspace\ton\t120\t%s\toff\t123\n' "$PROVIDER" ;;
 esac ;;
esac
`), 0700); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if runDoctor(nil, &out) != 0 || !strings.Contains(out.String(), "custom") || strings.Contains(out.String(), "secret-value") || strings.Contains(out.String(), dir) {
		t.Fatal(out.String())
	}
	if _, err := os.Stat(os.Getenv("PROVIDER") + ".called"); !os.IsNotExist(err) {
		t.Fatal("custom provider executed")
	}
}

func TestDoctorGitHubProbe(t *testing.T) {
	for _, tc := range []struct {
		response, expected string
		failed             bool
	}{
		{`{"rateLimit":{"remaining":123}}`, "123 GraphQL", false},
		{`{"rateLimit":{"remaining":0}}`, "exhausted", false},
		{`{}`, "unavailable", true},
		{"", "unavailable", true},
	} {
		var out strings.Builder
		d := doctorReport{out: &out}
		d.probe(context.Background(), func(_ context.Context, q string, _ map[string]any, result any) error {
			if q != "query { rateLimit { remaining } }" {
				t.Fatal(q)
			}
			if tc.response == "" {
				return errors.New("private-value")
			}
			return json.Unmarshal([]byte(tc.response), result)
		})
		if d.failed != tc.failed || !strings.Contains(out.String(), tc.expected) || strings.Contains(out.String(), "private-value") {
			t.Fatal(out.String())
		}
	}
}

func TestDoctorWorkerLock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "worker.lock")
	if workerLocked(path) {
		t.Fatal("absent worker")
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if workerLocked(path) {
		t.Fatal("stale lock")
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		t.Fatal(err)
	}
	if !workerLocked(path) || !workerLocked(path) {
		t.Fatal("lost live lock")
	}
}
