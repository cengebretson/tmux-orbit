package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// The worker serves its own recent branch results and file blockers.
// The socket accepts only a digest, never a query, path or credential.
type branchReply struct {
	at    time.Time
	ready chan struct{}
	data  []byte
}
type branchReplies struct {
	mu       sync.Mutex
	rows     map[[32]byte]*branchReply
	blockers map[[32]byte]inspection
}

const branchTTL = 30 * time.Second

func branchSocket(server string) string {
	if !ids.MatchString(server) {
		return ""
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "tmux-orbit", "cleanup-v1", server+".sock")
}

func branchKey(token, query string, vars map[string]any) [32]byte {
	data, _ := json.Marshal([]any{token, query, vars})
	return sha256.Sum256(data)
}

func (r *branchReplies) publish(token string, do graphQuery) graphQuery {
	r.mu.Lock()
	r.rows = make(map[[32]byte]*branchReply)
	r.mu.Unlock()
	return func(ctx context.Context, q string, v map[string]any, out any) error {
		if _, ok := v["b0"]; !ok {
			return do(ctx, q, v, out)
		}
		reply := &branchReply{at: time.Now(), ready: make(chan struct{})}
		key := branchKey(token, q, v)
		r.mu.Lock()
		r.rows[key] = reply
		r.mu.Unlock()
		defer close(reply.ready)
		err := do(ctx, q, v, out)
		if err == nil {
			reply.data, _ = json.Marshal(out)
		}
		return err
	}
}

// Called under the worker's per-server lock. Socket failure only disables sharing.
func (r *branchReplies) listen(path string) net.Listener {
	if path == "" || !checkPrivate(filepath.Dir(path)) {
		return nil
	}
	if info, err := os.Lstat(path); err == nil && info.Mode()&os.ModeSocket != 0 {
		os.Remove(path)
	}
	l, err := net.Listen("unix", path)
	if err != nil {
		return nil
	}
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			go r.serve(conn)
		}
	}()
	return l
}

func (r *branchReplies) serve(conn net.Conn) {
	defer conn.Close()
	deadline := time.Now().Add(time.Second)
	conn.SetDeadline(deadline)
	var key [32]byte
	if _, err := io.ReadFull(conn, key[:]); err != nil {
		return
	}
	r.mu.Lock()
	reply := r.rows[key]
	cached, found := r.blockers[key]
	r.mu.Unlock()
	if found {
		if b, ok := cached.blocker(time.Now()); ok {
			json.NewEncoder(conn).Encode(b)
		}
		return
	}
	if reply == nil {
		return
	}
	select {
	case <-reply.ready:
		if time.Since(reply.at) < branchTTL {
			conn.Write(reply.data)
		}
	case <-time.After(time.Until(deadline)):
	}
}

func sharedBranches(path, token string, do graphQuery) graphQuery {
	if path == "" || !checkPrivate(filepath.Dir(path)) {
		return do
	}
	return func(ctx context.Context, q string, v map[string]any, out any) error {
		// Always fetch a fresh open PR index, including every cursor.
		if _, ok := v["b0"]; ok {
			key := branchKey(token, q, v)
			if data := readWorkerReply(ctx, path, key); json.Valid(data) && json.Unmarshal(data, out) == nil {
				return nil
			}
		}
		return do(ctx, q, v, out)
	}
}

func readWorkerReply(ctx context.Context, path string, key [32]byte) []byte {
	deadline := time.Now().Add(time.Second)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	dialer := net.Dialer{Deadline: deadline}
	c, err := dialer.DialContext(ctx, "unix", path)
	if err != nil {
		return nil
	}
	defer c.Close()
	c.SetDeadline(deadline)
	if _, err = c.Write(key[:]); err != nil {
		return nil
	}
	data, err := io.ReadAll(io.LimitReader(c, 4<<20))
	if err != nil {
		return nil
	}
	return data
}
