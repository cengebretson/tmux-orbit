package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
)

// Diagnostics never open the picker, run custom providers or install anything.
// Only print known fields. Subprocess errors can contain paths and credentials.
type doctorCheck struct{ status, name, detail string }

type doctorReport struct {
	checks []doctorCheck
	out    io.Writer
	failed bool
}

func (d *doctorReport) row(status, name, detail string) {
	if status == "FAIL" {
		d.failed = true
	}
	d.checks = append(d.checks, doctorCheck{status, name, detail})
	if d.out != nil {
		fmt.Fprintf(d.out, "  %-5s  %-13s %s\n", status, name, detail)
	}
}

func runDoctor(args []string, out io.Writer) int {
	flags := flag.NewFlagSet("orbit doctor", flag.ContinueOnError)
	flags.SetOutput(out)
	offline := flags.Bool("offline", false, "skip the GitHub network probe")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		flags.Usage()
		return 2
	}
	d := doctorReport{out: out}
	fmt.Fprintf(out, "Orbit %s  ·  %s/%s\n\n", strings.TrimSpace(version), runtime.GOOS, runtime.GOARCH)
	d.check(*offline)
	if d.failed {
		return 1
	}
	return 0
}

func (d *doctorReport) check(offline bool) {
	if _, err := exec.LookPath("orbit"); err != nil {
		d.row("INFO", "Command", "orbit missing from PATH · check ~/.local/bin")
	} else {
		d.row("OK", "Command", "orbit available on PATH")
	}
	if _, err := exec.LookPath("git"); err != nil {
		d.row("WARN", "Git", "install Git for PR discovery and local cleanup")
	} else {
		d.row("OK", "Git", "available")
	}
	origin, err := tm("display-message", "-p", "#{session_id}:#{window_id}.#{pane_id}")
	if err != nil || origin == "" {
		if _, err := exec.LookPath("tmux"); err != nil {
			d.row("FAIL", "tmux", "install tmux and start a session")
		} else {
			d.row("FAIL", "tmux", "server unavailable · start tmux or check the socket")
		}
	} else {
		clients, err := tm("list-clients", "-F", "#{client_pid}")
		if err != nil || clients == "" {
			d.row("FAIL", "tmux", "attach a client before opening Orbit")
		} else {
			count := 1 + strings.Count(clients, "\n")
			detail := "1 attached client"
			if count > 1 {
				detail = fmt.Sprintf("%d attached clients · use --client to select one", count)
			}
			d.row("OK", "tmux", detail)
		}
		c := configurePulls(origin)
		switch c.provider {
		case "github":
			d.github(c, offline)
		case "custom":
			d.row("INFO", "PR provider", "custom · skipped execution")
		default:
			d.row("INFO", "PR provider", "disabled · Workspace is available without GitHub")
		}
	}
	d.symbols()
}

func doctorInterval(interval time.Duration) string {
	if interval%time.Minute == 0 {
		return fmt.Sprintf("%dm", interval/time.Minute)
	}
	return interval.String()
}

func (d *doctorReport) github(c pullConfig, offline bool) {
	d.row("OK", "PR provider", fmt.Sprintf("GitHub · %s · refresh %s", c.scope, doctorInterval(c.interval)))
	token := githubToken()
	if token == "" {
		d.row("FAIL", "GitHub", "missing credentials · run gh auth login")
	} else if offline {
		d.row("INFO", "GitHub", "credentials found · network check skipped")
	} else {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		d.probe(ctx, authenticatedTrees(token))
	}
	if token != "" {
		d.pullCaches(c, token)
	}
	if c.backgroundServer == "" {
		d.row("INFO", "Worker", "disabled · optional")
		return
	}
	if !ids.MatchString(c.backgroundServer) {
		d.row("FAIL", "Worker", "invalid tmux server ID")
		return
	}
	socket := branchSocket(c.backgroundServer)
	if socket == "" {
		d.row("FAIL", "Worker", "user cache directory unavailable")
		return
	}
	lock := strings.TrimSuffix(socket, ".sock") + ".lock"
	if !workerLocked(lock) {
		d.row("FAIL", "Worker", "enabled but not running · reload your tmux configuration to start it")
	} else {
		base, limit := workerInterval(c.interval, 0), workerInterval(c.interval, 2)
		interval := doctorInterval(base)
		if base != limit {
			interval += "–" + doctorInterval(limit)
		}
		d.row("OK", "Worker", "running · "+interval+" between scans")
	}
	if token != "" {
		hints := loadHints(hintPath(c.backgroundServer, token), time.Now())
		if hints.At.IsZero() {
			d.row("WARN", "Cleanup cache", "missing or expired · allow a scan to finish")
		} else {
			d.row("OK", "Cleanup cache", fmt.Sprintf("%d rows · %s old", len(hints.Rows), time.Since(hints.At).Round(time.Second)))
		}
	}
}

func workerLocked(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	// A stale lock file survives shutdown. Only a live exclusive lock counts.
	return errors.Is(syscall.Flock(int(f.Fd()), syscall.LOCK_SH|syscall.LOCK_NB), syscall.EWOULDBLOCK)
}

func (d *doctorReport) probe(ctx context.Context, do graphQuery) {
	var data struct{ RateLimit *struct{ Remaining int } }
	if do == nil || do(ctx, "query { rateLimit { remaining } }", nil, &data) != nil || data.RateLimit == nil {
		d.row("FAIL", "GitHub", "API unavailable · check connectivity and gh auth status")
		return
	}
	if data.RateLimit.Remaining == 0 {
		d.row("WARN", "GitHub", "GraphQL quota exhausted")
		return
	}
	d.row("OK", "GitHub", fmt.Sprintf("connected · %d GraphQL points remaining", data.RateLimit.Remaining))
}

func (d *doctorReport) pullCaches(c pullConfig, token string) {
	snap := load()
	if snap.err != nil {
		d.row("WARN", "PR cache", "cannot list panes")
		return
	}
	var dirs []string
	current := ""
	for _, p := range snap.panes {
		dirs = append(dirs, p.directory())
		if p.target() == c.origin {
			current = p.directory()
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	_, repos := discoverPulls(ctx, dirs, c, current)
	if ctx.Err() != nil || len(repos) == 0 {
		d.row("WARN", "PR cache", "no GitHub repository detected in scope")
		return
	}
	total, valid := 0, 0
	var oldest time.Duration
	for name := range repos {
		keys := []string{name}
		if c.reviews {
			keys = append(keys, reviewPrefix+name)
		}
		for _, k := range keys {
			total++
			var header struct{ At time.Time }
			data, err := os.ReadFile(cacheFile(token, k))
			if err != nil || json.Unmarshal(data, &header) != nil {
				continue
			}
			age := time.Since(header.At)
			if age >= 0 && age < 24*time.Hour {
				valid++
				oldest = max(oldest, age)
			}
		}
	}
	if valid == 0 {
		d.row("WARN", "PR cache", "empty or expired · open PRs and press F8")
		return
	}
	status := "OK"
	if valid != total || oldest > max(c.interval, 15*time.Minute) {
		status = "WARN"
	}
	d.row(status, "PR cache", fmt.Sprintf("%d/%d searches cached · oldest %s", valid, total, oldest.Round(time.Second)))
}

func (d *doctorReport) symbols() {
	if os.Getenv("ORBIT_PLAIN") == "1" {
		d.row("INFO", "Symbols", "plain text · ORBIT_PLAIN=1")
		return
	}
	name, set := os.LookupEnv("ORBIT_SYMBOLS")
	if !set {
		raw, _ := tm("show-environment", "-g", "ORBIT_SYMBOLS")
		name, _ = strings.CutPrefix(raw, "ORBIT_SYMBOLS=")
	}
	switch name {
	case "", "0":
		d.row("INFO", "Symbols", "standard · Orbit Symbols optional")
		return
	case "1":
		name = "classic"
	case "visor", "scout", "mini":
	default:
		d.row("WARN", "Symbols", "unknown ORBIT_SYMBOLS preset")
		return
	}
	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, "Library", "Fonts")
	if runtime.GOOS == "linux" {
		dir = filepath.Join(first(os.Getenv("XDG_DATA_HOME"), filepath.Join(home, ".local", "share")), "fonts")
	}
	info, err := os.Stat(filepath.Join(dir, "OrbitSymbols3-Regular.ttf"))
	if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		d.row("WARN", "Symbols", name+" · font missing · check user fonts or run scripts/install-font.sh")
	} else {
		d.row("OK", "Symbols", name+" · font present · confirm with orbit --symbol-preview")
	}
	d.ghosttyMapping()
}
