package orch

import "sync"

type CmdResult struct {
	Cmd  string
	Code int
	Err  error
}

// RunConcurrent runs cmds via run() over a bounded pool of `pool` workers.
// failFast does not cancel in-flight work but stops launching after the first
// failure. Results are returned in input order.
func RunConcurrent(cmds []string, run func(string) (int, error), failFast bool, pool int) []CmdResult {
	if pool < 1 {
		pool = 1
	}
	res := make([]CmdResult, len(cmds))
	sem := make(chan struct{}, pool)
	var wg sync.WaitGroup
	var mu sync.Mutex
	stop := false
	for i, c := range cmds {
		mu.Lock()
		if failFast && stop {
			mu.Unlock()
			res[i] = CmdResult{Cmd: c, Code: -1}
			continue
		}
		mu.Unlock()
		wg.Add(1)
		sem <- struct{}{}
		go func(idx int, cmd string) {
			defer wg.Done()
			defer func() { <-sem }()
			code, err := run(cmd)
			res[idx] = CmdResult{Cmd: cmd, Code: code, Err: err}
			if err != nil && failFast {
				mu.Lock()
				stop = true
				mu.Unlock()
			}
		}(i, c)
	}
	wg.Wait()
	return res
}

type Opts struct {
	UntilOK bool
	Max     int // 0 = unbounded (caller should still cap)
}

// Loop runs `run` repeatedly. With UntilOK it stops the first time run returns
// code 0. Max bounds the iteration count. Returns the number of iterations run.
func Loop(o Opts, run func() (int, error)) int {
	n := 0
	for {
		if o.Max > 0 && n >= o.Max {
			return n
		}
		n++
		code, _ := run()
		if o.UntilOK && code == 0 {
			return n
		}
		if !o.UntilOK && o.Max == 0 {
			return n // single shot if no loop condition given
		}
	}
}
