package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type runtimeInfo struct {
	activity, containers, hook, ports, names string
}
type dockerTree struct {
	ID, Name        string
	Mounts          []struct{ Type, Source string }
	State           struct{ Running bool }
	NetworkSettings struct {
		Ports map[string][]struct{ HostPort string }
	}
}
type activityScan struct {
	paths       []string
	containers  []dockerTree
	issue, hook string
}

func localActivity(ctx context.Context) activityScan {
	return processActivity(ctx).withContainers(ctx)
}

func processActivity(ctx context.Context) activityScan {
	var a activityScan
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if bin, e := exec.LookPath("lsof"); e == nil {
		// One snapshot for the whole list. Do not read process arguments.
		out, err := exec.CommandContext(ctx, bin, "-nP", "-Fn", "-u", fmt.Sprint(os.Getuid())).Output()
		if err != nil {
			a.issue = "Process scan unavailable"
		} else {
			for line := range strings.SplitSeq(string(out), "\n") {
				if strings.HasPrefix(line, "n/") {
					a.paths = append(a.paths, line[1:])
				}
			}
		}
	}
	return a
}

func (a activityScan) withContainers(ctx context.Context) activityScan {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	a.hook = os.Getenv("ORBIT_STACK_HOOK")
	if a.hook != "" {
		if !filepath.IsAbs(a.hook) {
			a.issue = "Invalid stack hook"
		}
		return a
	}
	mode := os.Getenv("ORBIT_DOCKER")
	if mode == "0" {
		return a
	}
	if mode != "1" {
		if _, err := exec.LookPath("docker"); err != nil {
			return a
		}
	}
	if mode == "1" {
		a.issue = first(a.issue, "Docker unavailable")
	}
	if host := os.Getenv("DOCKER_HOST"); host != "" && !strings.HasPrefix(host, "unix://") {
		return a
	}
	docker := func(args ...string) ([]byte, error) { return exec.CommandContext(ctx, "docker", args...).Output() }
	endpoint, err := docker("context", "inspect", "--format", "{{.Endpoints.docker.Host}}")
	if err != nil || !strings.HasPrefix(string(endpoint), "unix://") {
		return a
	}
	a.issue = first(a.issue, "Docker unavailable")
	ids, err := docker("ps", "-q", "--no-trunc")
	if err != nil {
		if mode != "1" && a.issue == "Docker unavailable" {
			a.issue = ""
		}
		return a
	}
	if names := strings.Fields(string(ids)); len(names) > 0 {
		// Request only mount, state and port data. Never capture the environment.
		const format = "{\"ID\":{{json .Id}},\"Name\":{{json .Name}},\"Mounts\":{{json .Mounts}},\"State\":{\"Running\":{{.State.Running}}},\"NetworkSettings\":{\"Ports\":{{json .NetworkSettings.Ports}}}}"
		raw, err := docker(append([]string{"inspect", "--format", format}, names...)...)
		if err != nil {
			return a
		}
		for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
			var c dockerTree
			if json.Unmarshal([]byte(line), &c) != nil || !validCommit(c.ID) || len(c.ID) != 64 {
				return a
			}
			a.containers = append(a.containers, c)
		}
		if len(a.containers) != len(names) {
			return a
		}
	}
	if a.issue == "Docker unavailable" {
		a.issue = ""
	}
	return a
}
func (a activityScan) check(ctx context.Context, path string) runtimeInfo {
	if a.issue != "" {
		return runtimeInfo{activity: a.issue}
	}
	path = filepath.Clean(path)
	var ids, ports, names []string
	for _, c := range a.containers {
		if !c.State.Running {
			continue
		}
		for _, m := range c.Mounts {
			if m.Type != "bind" || !inTree(filepath.Clean(m.Source), path) {
				continue
			}
			ids = append(ids, c.ID)
			names = append(names, strings.TrimPrefix(c.Name, "/"))
			for _, list := range c.NetworkSettings.Ports {
				for _, p := range list {
					ports = append(ports, p.HostPort)
				}
			}
			break
		}
	}
	if len(ids) > 0 {
		slices.Sort(ids)
		slices.Sort(ports)
		slices.Sort(names)
		return runtimeInfo{activity: fmt.Sprintf("Docker · %d running", len(ids)), containers: strings.Join(ids, " "), names: strings.Join(names, ", "), ports: strings.Join(slices.Compact(ports), ", ")}
	}
	if a.hook != "" {
		ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		v, err := exec.CommandContext(ctx, a.hook, "status", path).Output()
		status := strings.TrimSpace(string(v))
		if err != nil || status == "" || safe(status) != status || len(status) > 120 {
			return runtimeInfo{activity: "Stack status unknown"}
		}
		if status != "idle" {
			return runtimeInfo{activity: "Stack · " + status, hook: a.hook}
		}
	}
	for _, p := range a.paths {
		if inTree(p, path) {
			return runtimeInfo{activity: "Open in process"}
		}
	}
	return runtimeInfo{}
}
func (t worktree) canStop() bool { return t.containers != "" || t.hook != "" }
func (t worktree) stopStack(ctx context.Context) cleanupOutcome {
	if !t.canStop() || t.branchOnly || t.path == "" {
		return skippedCleanup("Stop blocked")
	}
	trees, err := linkedTrees(ctx, t.root)
	if err != nil || !slices.ContainsFunc(trees, func(v worktree) bool { return v.path == t.path && v.head == t.head && v.branch == t.branch }) {
		return skippedCleanup("Checkout changed · refresh")
	}
	current := localActivity(ctx).check(ctx, t.path)
	if current != t.runtimeInfo {
		return skippedCleanup("Runtime changed · refresh")
	}
	var cmd *exec.Cmd
	if t.hook != "" {
		cmd = exec.CommandContext(ctx, t.hook, "stop", t.path, strings.TrimPrefix(t.activity, "Stack · "))
	} else {
		cmd = exec.CommandContext(ctx, "docker", append([]string{"stop"}, strings.Fields(t.containers)...)...)
	}
	if cmd.Run() != nil {
		return failedCleanup("Stop failed · refresh runtime")
	}
	after := localActivity(ctx).check(ctx, t.path)
	if after.activity != "" && after.activity != "Open in process" {
		return failedCleanup("Stop unverified · " + after.activity)
	}
	return completedCleanup("Stopped stack · checkout kept")
}
