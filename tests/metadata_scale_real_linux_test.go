//go:build realenv

package tests

import (
	"os"
	"strconv"
	"testing"
	"time"

	"dingofs-test/internal/drivers/posix"
)

// Use two independent mounts of a dedicated test volume on the same host.
// No implicit target, automatic escalation of scale, or concurrent cluster changes.
func TestMetadataScale(t *testing.T) {
	mounts := [2]string{os.Getenv("DINGOFS_SCALE_A"), os.Getenv("DINGOFS_SCALE_B")}
	if mounts == [2]string{} {
		t.Skip("set DINGOFS_SCALE_A and DINGOFS_SCALE_B for a dedicated test filesystem")
	}
	count, err := strconv.Atoi(os.Getenv("DINGOFS_SCALE_FILES"))
	if err != nil || (count != 10000 && count != 100000 && count != 1000000) {
		t.Fatal("explicitly select DINGOFS_SCALE_FILES=10000, 100000 or 1000000")
	}
	var duration time.Duration
	if value := os.Getenv("DINGOFS_SCALE_DURATION"); value != "" {
		duration, err = time.ParseDuration(value)
		if err != nil || duration <= 0 {
			t.Fatal("DINGOFS_SCALE_DURATION must be a positive duration")
		}
	}
	settle := 10 * time.Second
	if v := os.Getenv("DINGOFS_SCALE_SETTLE"); v != "" {
		settle, err = time.ParseDuration(v)
		if err != nil || settle <= 0 {
			t.Fatal("DINGOFS_SCALE_SETTLE must be positive")
		}
	}
	limit := func(name string) int64 {
		v := os.Getenv(name)
		if v == "" {
			return -1
		}
		n, e := strconv.ParseInt(v, 10, 64)
		if e != nil || n < 0 {
			t.Fatalf("invalid %s", name)
		}
		return n
	}
	monitor := scaleMonitor{pids: []int{os.Getpid()}, fdLimit: limit("DINGOFS_SCALE_MAX_FD_GROWTH"), rssLimit: limit("DINGOFS_SCALE_MAX_RSS_KIB_GROWTH")}
	if os.Getenv("DINGOFS_SCALE_PID_A") != "" || os.Getenv("DINGOFS_SCALE_PID_B") != "" || monitor.fdLimit >= 0 || monitor.rssLimit >= 0 {
		for _, key := range []string{"DINGOFS_SCALE_PID_A", "DINGOFS_SCALE_PID_B"} {
			pid, e := strconv.Atoi(os.Getenv(key))
			if e != nil || pid <= 0 || pid == os.Getpid() || pid == monitor.pids[len(monitor.pids)-1] {
				t.Fatal("supply two distinct client PIDs")
			}
			monitor.pids = append(monitor.pids, pid)
		}
	}
	if monitor.fdLimit < 0 || monitor.rssLimit < 0 {
		t.Log("client resource thresholds incomplete, functional run only")
	}
	monitor.sample(t, 0, "baseline")
	start := time.Now()
	var original [2]posix.Identity
	for round := 1; ; round++ {
		a, err := posix.Probe(mounts[0], "")
		if err != nil {
			t.Fatal(err)
		}
		b, err := posix.Probe(mounts[1], "")
		if err != nil {
			t.Fatal(err)
		}
		if a.FSType != "fuse.dingofs" || b.FSType != a.FSType || a.Source != b.Source || a.Root != b.Root || a.Device == b.Device {
			t.Fatal("expected two independent DingoFS mounts of the same volume and root")
		}
		if round == 1 {
			original = [2]posix.Identity{a, b}
		}
		if original != [2]posix.Identity{a, b} {
			t.Fatal("mount identity changed between rounds")
		}
		instance := scaleRound(t, mounts, count, 10*time.Second)
		monitor.sample(t, round, "cleanup")
		if t.Failed() {
			return
		}
		if time.Since(start) >= duration {
			t.Logf("rounds=%d workload=%s settle=%s", round, time.Since(start), settle)
			time.Sleep(settle)
			for i, mount := range mounts {
				id, e := posix.Probe(mount, "")
				if e != nil || id != original[i] {
					t.Fatalf("mount %d changed: %v", i, e)
				}
				if e = scaleResidue(mount, instance); e != nil {
					t.Error(e)
				}
			}
			monitor.sample(t, round, "settled")
			return
		}
	}
}
