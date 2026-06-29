package orch

import (
	"errors"
	"sync/atomic"
	"testing"
)

func TestRunConcurrentAll(t *testing.T) {
	var n int32
	run := func(cmd string) (int, error) { atomic.AddInt32(&n, 1); return 0, nil }
	res := RunConcurrent([]string{"a", "b", "c"}, run, false, 2)
	if len(res) != 3 || atomic.LoadInt32(&n) != 3 {
		t.Fatalf("expected 3 runs, got %d results / %d calls", len(res), n)
	}
}

func TestRunConcurrentFailFast(t *testing.T) {
	run := func(cmd string) (int, error) {
		if cmd == "boom" {
			return 1, errors.New("boom")
		}
		return 0, nil
	}
	res := RunConcurrent([]string{"ok", "boom", "ok2"}, run, true, 1)
	failed := 0
	for _, r := range res {
		if r.Err != nil {
			failed++
		}
	}
	if failed == 0 {
		t.Fatal("fail-fast run should record the failure")
	}
}

func TestLoopUntilOK(t *testing.T) {
	calls := 0
	run := func() (int, error) {
		calls++
		if calls >= 3 {
			return 0, nil
		}
		return 1, nil
	}
	n := Loop(Opts{UntilOK: true, Max: 10}, run)
	if calls != 3 || n != 3 {
		t.Fatalf("loop should stop on first OK at call 3, got calls=%d n=%d", calls, n)
	}
}

func TestLoopMaxBound(t *testing.T) {
	calls := 0
	run := func() (int, error) { calls++; return 1, nil } // never OK
	Loop(Opts{UntilOK: true, Max: 4}, run)
	if calls != 4 {
		t.Fatalf("loop should stop at Max=4, got %d", calls)
	}
}
