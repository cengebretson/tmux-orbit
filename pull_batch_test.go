package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"testing"
	"time"
)

func TestPullBatchOrder(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	// Make the first batch wait for the last. A serial implementation times out.
	last := make(chan struct{})
	do := func(ctx context.Context, q string, v map[string]any, out any) error {
		if q != pullNodesQuery {
			return errors.New("wrong query")
		}
		ids := v["ids"].([]string)
		if len(ids) != 20 {
			return fmt.Errorf("unexpected batch size %d", len(ids))
		}
		switch ids[0] {
		case "1":
			select {
			case <-last:
			case <-ctx.Done():
				return ctx.Err()
			}
		case "61":
			close(last)
		}
		var nodes []ghPull
		for _, id := range ids {
			number, _ := strconv.Atoi(id)
			nodes = append(nodes, ghPull{ID: id, Number: number, State: "OPEN"})
		}
		raw, err := json.Marshal(map[string]any{"nodes": nodes})
		if err != nil {
			return err
		}
		return json.Unmarshal(raw, out)
	}
	var ids []string
	for i := 1; i <= 80; i++ {
		ids = append(ids, strconv.Itoa(i))
	}
	rows, err := pullDetailsPage(ctx, do, ids, true)
	if err != nil || len(rows) != len(ids) {
		t.Fatal(len(rows), err)
	}
	for i, r := range rows {
		if r.NodeID != ids[i] || r.Number != i+1 || !r.ForReview {
			t.Fatal(i, r)
		}
	}
}

func TestPullBatchFailure(t *testing.T) {
	for _, raw := range []string{"", `{"nodes":[]}`, `{"nodes":[null]}`, `{"nodes":[{"id":"other","state":"OPEN","number":1}]}`, `{"nodes":[{"id":"b","state":"CLOSED","number":2}]}`} {
		do := func(_ context.Context, q string, v map[string]any, out any) error {
			if q == pullQuery {
				if v["after"] == nil {
					return json.Unmarshal([]byte(`{"search":{"nodes":[{"id":"a"}],"pageInfo":{"hasNextPage":true,"endCursor":"next"}}}`), out)
				}
				return json.Unmarshal([]byte(`{"search":{"nodes":[{"id":"b"}]}}`), out)
			}
			if v["ids"].([]string)[0] == "a" {
				return json.Unmarshal([]byte(`{"nodes":[{"id":"a","state":"OPEN","number":1}]}`), out)
			}
			if raw == "" {
				return context.DeadlineExceeded
			}
			return json.Unmarshal([]byte(raw), out)
		}
		if rows, err := queryPulls(t.Context(), do, "org/app"); err == nil || len(rows) != 0 {
			t.Fatal("partial response would replace cached data", raw)
		}
	}
}

func TestPullBudgetCancellation(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	entered := make(chan struct{}, pullConcurrency)
	release := make(chan struct{})
	done := make(chan error, pullConcurrency)
	do := limitPullQueries(func(ctx context.Context, _ string, _ map[string]any, _ any) error {
		entered <- struct{}{}
		select {
		case <-release:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})
	for range pullConcurrency {
		go func() { done <- do(ctx, "", nil, nil) }()
	}
	for range pullConcurrency {
		select {
		case <-entered:
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
	expired, stop := context.WithCancel(ctx)
	stop()
	if err := do(expired, "", nil, nil); !errors.Is(err, context.Canceled) || len(entered) != 0 {
		t.Fatal("cancelled query reached GitHub")
	}
	close(release)
	for range pullConcurrency {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	if err := do(ctx, "", nil, nil); err != nil {
		t.Fatal(err)
	}
}

func TestPullIndexValidation(t *testing.T) {
	for _, raw := range []string{`{}`, `{"search":{"nodes":null}}`, `{"search":{"nodes":[null]}}`, `{"search":{"nodes":[{"id":"a"},{"id":"a"}]}}`} {
		do := func(_ context.Context, q string, _ map[string]any, out any) error {
			if q != pullQuery {
				return errors.New("unexpected details")
			}
			return json.Unmarshal([]byte(raw), out)
		}
		if _, err := queryPulls(t.Context(), do, ""); err == nil {
			t.Errorf("accepted %s", raw)
		}
	}
}
