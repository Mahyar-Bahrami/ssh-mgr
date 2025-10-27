package ping

import (
	"context"
	"net"
	"time"

	"ssh-mgr/internal/config_man"
)

type Result struct {
	Up      bool
	Latency time.Duration
	Err     error
}

func CheckTCP(ctx context.Context, addr string, timeout time.Duration) Result {
	start := time.Now()
	dialer := &net.Dialer{}
	dctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	conn, err := dialer.DialContext(dctx, "tcp", addr)
	if err != nil {
		return Result{Up: false, Err: err}
	}
	_ = conn.Close()
	return Result{Up: true, Latency: time.Since(start)}
}

// CheckMany check hosts simultaneously
func CheckMany(ctx context.Context, servers []config_man.Server, timeout time.Duration, workers int) []Result {
	if workers < 1 {
		workers = 8
	}
	type job struct{ idx int }
	jobs := make(chan job)
	res := make([]Result, len(servers))

	worker := func() {
		for j := range jobs {
			addr := servers[j.idx].Address() // host:port
			res[j.idx] = CheckTCP(ctx, addr, timeout)
		}
	}

	for i := 0; i < workers; i++ {
		go worker()
	}
	for i := range servers {
		jobs <- job{idx: i}
	}
	close(jobs)

	time.Sleep(timeout + 50*time.Millisecond)
	return res
}
