package metascale

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Sample the two client processes only when explicitly supplied. A local
// runner's descriptor count cannot establish reclamation by a FUSE daemon.
type Sample struct {
	PID        int
	Start      string
	CPUTicks   int64
	FD, RSSKiB int64
}

func readSample(pid int) (Sample, error) {
	base := fmt.Sprintf("/proc/%d/", pid)
	var cpu int64
	start := func() (string, error) {
		b, e := os.ReadFile(base + "stat")
		if e != nil {
			return "", e
		}
		// comm can contain whitespace and ')'. Field 3 starts after the final ')'.
		tail := strings.LastIndexByte(string(b), ')')
		fields := strings.Fields(string(b[tail+1:]))
		if tail < 0 || len(fields) < 20 {
			return "", fmt.Errorf("invalid stat for pid %d", pid)
		}
		u, e := strconv.ParseInt(fields[11], 10, 64)
		if e != nil {
			return "", e
		}
		v, e := strconv.ParseInt(fields[12], 10, 64)
		cpu = u + v
		return fields[19], e
	}
	before, e := start()
	if e != nil {
		return Sample{}, e
	}
	entries, e := os.ReadDir(base + "fd")
	if e != nil {
		return Sample{}, e
	}
	mem, e := os.ReadFile(base + "statm")
	if e != nil {
		return Sample{}, e
	}
	fields := strings.Fields(string(mem))
	if len(fields) < 2 {
		return Sample{}, fmt.Errorf("invalid statm for pid %d", pid)
	}
	rss, e := strconv.ParseInt(fields[1], 10, 64)
	if e != nil || rss <= 0 {
		return Sample{}, fmt.Errorf("invalid RSS for pid %d", pid)
	}
	after, e := start()
	if e != nil || before != after {
		return Sample{}, fmt.Errorf("process changed during sample pid=%d: %v", pid, e)
	}
	return Sample{pid, before, cpu, int64(len(entries)), rss * int64(os.Getpagesize()) / 1024}, nil
}

func (s Sample) compare(base Sample, fdLimit, rssLimit int64) error {
	if s.Start != base.Start {
		return fmt.Errorf("process identity changed")
	}
	if fdLimit >= 0 && s.FD-base.FD > fdLimit {
		return fmt.Errorf("FD growth %d exceeds %d", s.FD-base.FD, fdLimit)
	}
	if rssLimit >= 0 && s.RSSKiB-base.RSSKiB > rssLimit {
		return fmt.Errorf("RSS growth %d KiB exceeds %d KiB", s.RSSKiB-base.RSSKiB, rssLimit)
	}
	return nil
}

func samples(pids []int, base []Sample) ([]Sample, error) {
	var out []Sample
	seen := map[int]bool{}
	for i, pid := range pids {
		if pid <= 0 || seen[pid] {
			return nil, fmt.Errorf("invalid or duplicate PID %d", pid)
		}
		seen[pid] = true
		s, e := readSample(pid)
		if e != nil {
			return nil, e
		}
		if base != nil && s.Start != base[i].Start {
			return nil, fmt.Errorf("process %d changed", pid)
		}
		out = append(out, s)
	}
	return out, nil
}

type Snapshot struct {
	ID                           string
	Offline                      bool
	At                           time.Time
	Processes                    []Sample
	Rounds, Operations           int
	OPS                          float64
	P95Round, P99Round, MaxRound time.Duration
	Calls                        map[string]CallStats
}
type metrics struct {
	mu          sync.Mutex
	rounds, ops int
	latencies   []time.Duration
	calls       map[string][]time.Duration
}

type CallStats struct {
	Count         int
	P95, P99, Max time.Duration
}

func summarize(ds []time.Duration) CallStats {
	n := len(ds)
	if n == 0 {
		return CallStats{}
	}
	sort.Slice(ds, func(i, k int) bool { return ds[i] < ds[k] })
	return CallStats{n, ds[(95*n-1)/100], ds[(99*n-1)/100], ds[n-1]}
}
func (m *metrics) record(op string, d time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.calls == nil {
		m.calls = map[string][]time.Duration{}
	}
	m.calls[op] = append(m.calls[op], d)
}
func (j *job) timed(op string, fn func() error) error {
	if e := j.ctx.Err(); e != nil {
		return e
	}
	start := time.Now()
	err := fn()
	elapsed := time.Since(start)
	j.stats.record(op, elapsed)
	if err != nil {
		return fmt.Errorf("%s at %s: %w", op, start.Format(time.RFC3339Nano), err)
	}
	if j.opts.RequestTimeout > 0 && elapsed > j.opts.RequestTimeout {
		return fmt.Errorf("%s exceeded %s in %s", op, j.opts.RequestTimeout, elapsed)
	}
	return nil
}

func (m *metrics) add(d time.Duration, count int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rounds++
	m.ops += count
	m.latencies = append(m.latencies, d)
}
func (j *job) monitor(pids []int, stop <-chan struct{}) error {
	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	last := time.Now()
	for {
		final := false
		select {
		case <-stop:
			final = true
		case <-tick.C:
		}
		if j.opts.Progress != nil {
			ss, e := samples(pids, j.report.Baseline)
			if e != nil {
				return e
			}
			now := time.Now()
			m := &j.stats
			m.mu.Lock()
			s := Snapshot{ID: j.ID, Offline: j.opts.Offline, At: now, Processes: ss, Rounds: m.rounds, Operations: m.ops, OPS: float64(m.ops) / now.Sub(last).Seconds()}
			calls := m.calls
			m.calls = nil
			ds := m.latencies
			m.latencies = nil
			m.ops = 0
			m.mu.Unlock()
			rounds := summarize(ds)
			s.P95Round, s.P99Round, s.MaxRound = rounds.P95, rounds.P99, rounds.Max
			s.Calls = map[string]CallStats{}
			for name, values := range calls {
				s.Calls[name] = summarize(values)
			}
			if e = j.opts.Progress(s); e != nil {
				return e
			}
			last = now
		}
		if final {
			return nil
		}
	}
}
