package tests

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Sample the two client processes only when explicitly supplied. A local
// runner's descriptor count cannot establish reclamation by a FUSE daemon.
type scaleSample struct {
	start      string
	fd, rssKiB int64
}

func readScaleSample(pid int) (scaleSample, error) {
	base := fmt.Sprintf("/proc/%d/", pid)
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
		return fields[19], nil
	}
	before, e := start()
	if e != nil {
		return scaleSample{}, e
	}
	entries, e := os.ReadDir(base + "fd")
	if e != nil {
		return scaleSample{}, e
	}
	mem, e := os.ReadFile(base + "statm")
	if e != nil {
		return scaleSample{}, e
	}
	fields := strings.Fields(string(mem))
	if len(fields) < 2 {
		return scaleSample{}, fmt.Errorf("invalid statm for pid %d", pid)
	}
	rss, e := strconv.ParseInt(fields[1], 10, 64)
	if e != nil || rss <= 0 {
		return scaleSample{}, fmt.Errorf("invalid RSS for pid %d", pid)
	}
	after, e := start()
	if e != nil || before != after {
		return scaleSample{}, fmt.Errorf("process changed during sample pid=%d: %v", pid, e)
	}
	return scaleSample{before, int64(len(entries)), rss * int64(os.Getpagesize()) / 1024}, nil
}

func (s scaleSample) compare(base scaleSample, fdLimit, rssLimit int64) error {
	if s.start != base.start {
		return fmt.Errorf("process identity changed")
	}
	if fdLimit >= 0 && s.fd-base.fd > fdLimit {
		return fmt.Errorf("FD growth %d exceeds %d", s.fd-base.fd, fdLimit)
	}
	if rssLimit >= 0 && s.rssKiB-base.rssKiB > rssLimit {
		return fmt.Errorf("RSS growth %d KiB exceeds %d KiB", s.rssKiB-base.rssKiB, rssLimit)
	}
	return nil
}

type scaleMonitor struct {
	pids              []int
	initial           []scaleSample
	fdLimit, rssLimit int64
}

func (m *scaleMonitor) sample(t *testing.T, round int, phase string) {
	t.Helper()
	for i, pid := range m.pids {
		sample, e := readScaleSample(pid)
		if e != nil {
			t.Fatal(e)
		}
		if phase == "baseline" {
			m.initial = append(m.initial, sample)
		}
		baseline := m.initial[i]
		fdLimit, rssLimit := int64(-1), int64(-1)
		if i > 0 && phase == "settled" {
			fdLimit, rssLimit = m.fdLimit, m.rssLimit
		}
		t.Logf("at=%s round=%d phase=%s role=%s pid=%d start=%s fd=%d fd_delta=%d rss_kib=%d rss_delta_kib=%d", time.Now().UTC().Format(time.RFC3339Nano), round, phase, []string{"runner", "writer", "reader"}[i], pid, sample.start, sample.fd, sample.fd-baseline.fd, sample.rssKiB, sample.rssKiB-baseline.rssKiB)
		if err := sample.compare(baseline, fdLimit, rssLimit); err != nil {
			t.Fatalf("pid=%d phase=%s: %v", pid, phase, err)
		}
	}
}

func TestScaleResourceChecks(t *testing.T) {
	base := scaleSample{"start", 10, 100}
	for _, bad := range []scaleSample{{"other", 10, 100}, {"start", 12, 100}, {"start", 10, 111}} {
		if bad.compare(base, 1, 10) == nil {
			t.Fatalf("accepted %+v", bad)
		}
	}
	if err := (scaleSample{"start", 11, 110}).compare(base, 1, 10); err != nil {
		t.Fatal(err)
	}
	m := scaleMonitor{pids: []int{os.Getpid()}}
	m.sample(t, 0, "baseline")
	m.sample(t, 1, "settled")
}
