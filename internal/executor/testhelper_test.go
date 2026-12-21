package executor

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"dingofs-test/internal/portlease"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if len(os.Args) == 2 && os.Args[1] == "--tmpl" && os.Getenv("TEST_DEV_TEMPLATE") == "1" {
		fmt.Println("--log_v=0\n# --empty=\n--secret=abc")
		os.Exit(1)
	}
	if len(os.Args) == 2 && os.Args[1] == "version" {
		os.Exit(0)
	}
	if len(os.Args) > 1 && os.Args[1] == "--internal-port-lease" {
		if err := portlease.Serve(os.Stdin, os.Stdout); err != nil {
			os.Exit(2)
		}
		os.Exit(0)
	}
	if len(os.Args) > 1 && os.Args[1] == "--internal-check-local" {
		if err := ServeCheckLocal(os.Stdin); err != nil {
			os.Exit(2)
		}
		os.Exit(0)
	}
	if len(os.Args) > 1 && os.Args[1] == "--internal-prepare-local" {
		if err := ServePrepareLocal(os.Stdin, os.Stdout); err != nil {
			os.Exit(2)
		}
		os.Exit(0)
	}
	if len(os.Args) > 1 && os.Args[1] == "--internal-helper" {
		// The test binary alone substitutes identity discovery, never target I/O.
		os.Exit(testServe())
	}
	_ = os.Setenv("GORACE", os.Getenv("GORACE")+" atexit_sleep_ms=0")
	os.Exit(m.Run())
}
func testServe() int {
	hostID := os.Getenv("DINGOFS_TEST_FIXTURE_HOST_ID")
	if hostID == "" {
		hostID = "fixture-host"
	}
	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadBytes('\n')
	if err != nil {
		return 1
	}
	f, err := decode(line)
	if err != nil {
		return 1
	}
	if err := serve(context.Background(), io.MultiReader(bytes.NewReader(line), reader), faultWriter{mode: f.ActorID, out: os.Stdout, spec: f.Spec}, func(m, o string) (Identity, error) {
		id := uint64(99)
		if b, e := os.ReadFile(filepath.Join(m, ".fixture-mount-id")); e == nil {
			id, _ = strconv.ParseUint(strings.TrimSpace(string(b)), 10, 64)
		}
		if name := filepath.Base(m); name == "client1" || name == "client2" || name == "client3" {
			if name == "client1" {
				if _, err := os.Stat(filepath.Join(m, ".fixture-writer-unavailable")); err == nil {
					return Identity{}, syscall.ENOTCONN
				}
			}
			if name == "client2" {
				if _, err := os.Stat(filepath.Join(m, ".fixture-reader-unavailable")); err == nil {
					return Identity{}, fmt.Errorf("fixture reader unavailable")
				}
				id = 100
			}
			if name == "client3" {
				id = 101
			}
			return Identity{MountID: id, Root: "/", FSType: "fuse.dingofs", Source: "DingoFS:fixture", Device: fmt.Sprintf("0:%d", id), HostID: hostID}, nil
		}
		if os.Getenv("DINGOFS_TEST_FIXTURE_DINGOFS") == "1" {
			return Identity{MountID: id, Root: "/", FSType: "fuse.dingofs", Source: "DingoFS:fixture", Device: fmt.Sprintf("0:%d", id), HostID: hostID}, nil
		}
		return Identity{MountID: id, Root: m, FSType: "fixture", Source: "temporary-directory", HostID: hostID}, nil
	}); err != nil {
		return 1
	}
	return 0
}
func startTestHelper(t *testing.T) (*Supervisor, string) {
	t.Helper()
	return startTestHelperWithTimeout(t, time.Second)
}

func startTestHelperWithTimeout(t *testing.T, timeout time.Duration) (*Supervisor, string) {
	t.Helper()
	mount := t.TempDir()
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	s, err := Start(context.Background(), bin, StartSpec{RunID: "run-test", SessionID: "session-test", InstanceID: "instance-test", ActorID: "client", Mount: mount, OutputDir: t.TempDir(), RequestTimeout: timeout})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = s.Close(ctx)
	})
	return s, mount
}
func TestMissingFilePreservesTargetErrno(t *testing.T) {
	s, _ := startTestHelper(t)
	b, r, err := s.ReadFile(context.Background(), "missing")
	if err != nil || r.Errno != int(syscall.ENOENT) || len(b) != 0 {
		t.Fatalf("data=%q result=%+v error=%v", b, r, err)
	}
}

func TestBoundaryHelperOperations(t *testing.T) {
	s, _ := startTestHelper(t)
	ctx := context.Background()
	if r, err := s.WriteFile(ctx, "payload", []byte("aaaaaaaa")); err != nil || r.Errno != 0 {
		t.Fatalf("write=%+v err=%v", r, err)
	}
	if r, err := s.WriteAtSync(ctx, "payload", 3, []byte("BC")); err != nil || r.Errno != 0 || r.Bytes != 2 {
		t.Fatalf("pwrite=%+v err=%v", r, err)
	}
	if r, err := s.TruncateSync(ctx, "payload", 5); err != nil || r.Errno != 0 {
		t.Fatalf("truncate=%+v err=%v", r, err)
	}
	b, r, err := s.ReadAt(ctx, "payload", 0, 8)
	if err != nil || r.Errno != 0 || string(b) != "aaaBC" {
		t.Fatalf("read=%q %+v %v", b, r, err)
	}
	hash, size, r, err := s.DigestFile(ctx, "payload")
	want := sha256.Sum256([]byte("aaaBC"))
	if err != nil || r.Errno != 0 || size != 5 || hash != hex.EncodeToString(want[:]) {
		t.Fatalf("digest=%s size=%d %+v %v", hash, size, r, err)
	}
}

func TestReadBeyondEightMiBPreservesExtraByteAndHelper(t *testing.T) {
	s, _ := startTestHelper(t)
	ctx := context.Background()
	if r, err := s.WriteFile(ctx, "payload", []byte("prefix")); err != nil || r.Errno != 0 {
		t.Fatalf("write: %+v %v", r, err)
	}
	const size = (8 << 20) + 1
	if r, err := s.Truncate(ctx, "payload", size); err != nil || r.Errno != 0 {
		t.Fatalf("truncate: %+v %v", r, err)
	}
	got, r, err := s.ReadFile(ctx, "payload")
	if err != nil || r.Errno != 0 || len(got) != size || string(got[:6]) != "prefix" || got[size-1] != 0 {
		t.Fatalf("read: length=%d result=%+v err=%v", len(got), r, err)
	}
	meta, r, err := s.Stat(ctx, "payload")
	if err != nil || r.Errno != 0 || meta.Size != size {
		t.Fatalf("helper unavailable after read: metadata=%+v result=%+v err=%v", meta, r, err)
	}
}
func TestHelperRoundtripAndIsolation(t *testing.T) {
	s, mount := startTestHelper(t)
	ctx := context.Background()
	data := make([]byte, 140000)
	for i := range data {
		data[i] = byte(i)
	}
	r, err := s.WriteFile(ctx, "file", data)
	if err != nil || r.Errno != 0 || r.Bytes != int64(len(data)) {
		t.Fatalf("%+v %v", r, err)
	}
	b, r, err := s.ReadFile(ctx, "file")
	if err != nil || r.Errno != 0 || string(b) != string(data) {
		t.Fatal("roundtrip", r, err)
	}
	if _, err = s.WriteFile(ctx, "../escape", data); err == nil {
		t.Fatal("allowed traversal")
	}
	if _, err = os.Stat(filepath.Join(mount, ".dingofs-test", "run-test", "instance-test", "file")); err != nil {
		t.Fatal(err)
	}
}

func TestCacheStatsAndDirectReadStayBoundToOwnedMount(t *testing.T) {
	s, mount := startTestHelper(t)
	ctx := context.Background()
	data := make([]byte, 65536)
	for i := range data {
		data[i] = byte(i)
	}
	if r, err := s.WriteFile(ctx, "payload", data); err != nil || r.Errno != 0 {
		t.Fatalf("write: %+v %v", r, err)
	}
	stats := "dingo_version : \"main-test\"\n" +
		"dingofs_remote_cache_cluster_range_total_bytes : 100\n" +
		"dingofs_remote_cache_hit_count : 1\n" +
		"dingofs_remote_cache_miss_count : 0\n" +
		"dingofs_disk_cache_group_load_total_bytes : 0\n" +
		"dingofs_disk_cache_0_stage_blocks : 2\n"
	if err := os.WriteFile(filepath.Join(mount, ".stats"), []byte(stats), 0600); err != nil {
		t.Fatal(err)
	}
	got, r, err := s.CacheStats(ctx)
	if err != nil || r.Errno != 0 || string(got) != stats {
		t.Fatalf("stats=%q result=%+v err=%v", got, r, err)
	}
	got, r, err = s.ReadFileDirect(ctx, "payload")
	if err != nil || r.Errno != 0 || !bytes.Equal(got, data) {
		t.Fatalf("direct read bytes=%d result=%+v err=%v", len(got), r, err)
	}
	path := filepath.Join(mount, ".dingofs-test", "run-test", "instance-test", "payload")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(mount, ".stats"), path); err != nil {
		t.Fatal(err)
	}
	if _, r, err = s.ReadFileDirect(ctx, "payload"); err == nil && r.Errno == 0 {
		t.Fatal("direct read followed replaced owned file")
	}
}

func TestClearLocalCacheRequiresDedicatedPort(t *testing.T) {
	s, _ := startTestHelper(t)
	if _, err := s.ClearLocalCache(context.Background()); err == nil {
		t.Fatal("cache clear accepted without dedicated API port")
	}
}
