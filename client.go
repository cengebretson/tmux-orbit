package main

import (
	"crypto/sha256"
	"fmt"
	"strings"
)

// A tty may be reused. Scope the option names to the tty and the values to
// its attachment, so a new client never inherits a previous client's jumps.
type orbitClient struct {
	name, key, attachment, origin, tty string
}

func clientFor(name string) (orbitClient, error) {
	data, err := tm("list-clients", "-F", "#{client_name}\t#{client_pid}.#{client_created}\t#{session_id}:#{window_id}.#{pane_id}\t#{client_tty}")
	if err != nil {
		return orbitClient{}, err
	}
	for _, line := range strings.Split(data, "\n") {
		parts := strings.Split(line, "\t")
		if len(parts) == 4 && parts[0] == name {
			sum := sha256.Sum256([]byte(name))
			return orbitClient{name, fmt.Sprintf("@orbit_client_%x_", sum[:8]), parts[1], parts[2], parts[3]}, nil
		}
	}
	return orbitClient{}, fmt.Errorf("Orbit client is no longer attached")
}

func (c orbitClient) read(field string) string {
	v, err := tm("show-options", "-gqv", c.key+field)
	if err != nil {
		return ""
	}
	value, ok := strings.CutPrefix(v, c.attachment+" ")
	if !ok {
		return ""
	}
	return value
}

func (c orbitClient) save(field, value string) error {
	_, err := tm("set-option", "-gq", c.key+field, c.attachment+" "+value)
	return err
}

func (c orbitClient) jump(target string) error {
	if _, err := tm("switch-client", "-c", c.name, "-t", target); err != nil {
		return err
	}
	if target == c.origin || strings.HasSuffix(target, ":") && strings.HasPrefix(c.origin, target) || strings.HasPrefix(c.origin, target+".") {
		return nil
	}
	return c.save("back", c.origin)
}

// Resolve against the current, exclusion-filtered snapshot. Never fall back
// to a window index or a different parent of a linked pane.
func backTarget(ps []pane, target string) string {
	for _, p := range ps {
		if p.target() == target {
			return target
		}
	}
	return ""
}

func (c orbitClient) jumpBack() error {
	snap := load()
	if snap.err != nil {
		return snap.err
	}
	target := backTarget(snap.panes, c.read("back"))
	if target == "" {
		_, err := tm("display-message", "-c", c.name, "Orbit · No previous pane available")
		return err
	}
	return c.jump(target)
}
