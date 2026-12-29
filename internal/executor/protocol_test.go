package executor

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func digestForTest(data []byte) string { sum := sha256.Sum256(data); return hex.EncodeToString(sum[:]) }

func TestHandshakeIncludesStableProcessIdentity(t *testing.T) {
	s, _ := startTestHelper(t)
	identity := s.ProcessIdentity()
	if identity.User == "" || identity.UID < 0 || identity.GID < 0 {
		t.Fatalf("incomplete process identity: %+v", identity)
	}
	if !slices.IsSorted(identity.Groups) {
		t.Fatalf("groups are not sorted: %+v", identity)
	}
	for i := 1; i < len(identity.Groups); i++ {
		if identity.Groups[i] == identity.Groups[i-1] {
			t.Fatalf("duplicate process group: %+v", identity)
		}
	}
	before := identity
	if _, _, err := s.Stat(context.Background(), "missing"); err != nil {
		t.Fatal(err)
	}
	if after := s.ProcessIdentity(); !slices.Equal(after.Groups, before.Groups) || after.User != before.User || after.UID != before.UID || after.GID != before.GID {
		t.Fatalf("process identity changed after handshake: before=%+v after=%+v", before, after)
	}
}

func TestStatReportsInodeForIdentityChecks(t *testing.T) {
	s, _ := startTestHelper(t)
	ctx := context.Background()
	if r, e := s.WriteFile(ctx, "inode", []byte("data")); e != nil || r.Errno != 0 {
		t.Fatalf("write: %+v %v", r, e)
	}
	meta, r, e := s.Stat(ctx, "inode")
	if e != nil || r.Errno != 0 || meta.Inode == 0 {
		t.Fatalf("inode unavailable: %+v %+v %v", meta, r, e)
	}
}

func TestProtocolOperationViewUsesMountRootWithoutOwningIt(t *testing.T) {
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	mount := t.TempDir()
	s, err := Start(context.Background(), bin, StartSpec{RunID: "run", SessionID: "session", InstanceID: "view", ActorID: "client2", Mount: mount, OutputDir: t.TempDir(), RequestTimeout: time.Second, OperationViewRoot: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.WriteFile(context.Background(), "payload", []byte("view")); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(mount); err != nil {
		t.Fatalf("operation view root removed: %v", err)
	}
	if _, err = os.Stat(filepath.Join(mount, "payload")); !os.IsNotExist(err) {
		t.Fatalf("operation view payload retained: %v", err)
	}
}

func TestHelperReadsFourMiBAndTruncatesAcrossFrameBoundary(t *testing.T) {
	s, _ := startTestHelper(t)
	ctx := context.Background()
	data := bytes.Repeat([]byte("a"), 4<<20)
	if result, err := s.WriteFile(ctx, "payload", data); err != nil || result.Bytes != int64(len(data)) {
		t.Fatalf("large write: %+v %v", result, err)
	}
	actual, result, err := s.ReadFile(ctx, "payload")
	if err != nil || result.Bytes != int64(len(data)) || !bytes.Equal(actual, data) {
		t.Fatalf("large read: n=%d err=%v", len(actual), err)
	}
	cut := int64((1 << 20) + 1)
	if result, err = s.Truncate(ctx, "payload", cut); err != nil || result.Errno != 0 {
		t.Fatalf("truncate: %+v %v", result, err)
	}
	actual, result, err = s.ReadFile(ctx, "payload")
	if err != nil || result.Bytes != cut || !bytes.Equal(actual, data[:cut]) {
		t.Fatalf("truncated read: n=%d err=%v", len(actual), err)
	}
}

func TestWriteSyncOpenKeepsDescriptorUntilRelease(t *testing.T) {
	s, mount := startTestHelper(t)
	ctx := context.Background()
	data := bytes.Repeat([]byte("sync"), 1<<20)
	result, err := s.WriteFileSyncOpen(ctx, "payload", data)
	if err != nil || result.Errno != 0 || result.Bytes != int64(len(data)) {
		t.Fatalf("write and sync: %+v %v", result, err)
	}
	actual, err := os.ReadFile(filepath.Join(mount, ".dingofs-test", "run-test", "instance-test", "payload"))
	if err != nil || !bytes.Equal(actual, data) {
		t.Fatalf("read while writer descriptor open: %v", err)
	}
	if meta, op, err := s.Stat(ctx, "payload"); err != nil || op.Errno != 0 || meta.Size != int64(len(data)) || meta.ModTimeUnixNano <= 0 {
		t.Fatalf("synced descriptor metadata before close: %+v %+v %v", meta, op, err)
	}
	result, err = s.ReleaseFile(ctx)
	if err != nil || result.Errno != 0 {
		t.Fatalf("release: %+v %v", result, err)
	}
}

func TestRetainedInstanceCanBeReclaimedAfterHelperRestart(t *testing.T) {
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	mount, output := t.TempDir(), t.TempDir()
	spec := StartSpec{RunID: "run-test", SessionID: "session-a", InstanceID: "remount", ActorID: "client1", Mount: mount, OutputDir: output, RequestTimeout: time.Second}
	first, err := Start(context.Background(), bin, spec)
	if err != nil {
		t.Fatal(err)
	}
	data, token := []byte("persistent-data"), "random-owner-token"
	if r, e := first.WriteFile(context.Background(), "payload", data); e != nil || r.Errno != 0 {
		t.Fatalf("payload: %+v %v", r, e)
	}
	if r, e := first.WriteFile(context.Background(), ".owner", []byte(token)); e != nil || r.Errno != 0 {
		t.Fatalf("marker: %+v %v", r, e)
	}
	first.Retain()
	if err := first.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	spec.SessionID = "session-b"
	spec.Reclaim, spec.ReclaimToken, spec.ReclaimSHA256, spec.ReclaimSize = true, token, digestForTest(data), int64(len(data))
	second, err := Start(context.Background(), bin, spec)
	if err != nil {
		t.Fatal(err)
	}
	actual, result, err := second.ReadFile(context.Background(), "payload")
	if err != nil || result.Errno != 0 || !bytes.Equal(actual, data) {
		t.Fatalf("reclaimed read: %+v %v", result, err)
	}
	if err := second.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(mount, ".dingofs-test", "run-test", "remount")); !os.IsNotExist(err) {
		t.Fatalf("namespace retained after reclaim: %v", err)
	}
}

func TestMetadataOperationsUseSupervisedHelper(t *testing.T) {
	s, _ := startTestHelper(t)
	ctx := context.Background()
	if _, err := s.WriteFile(ctx, "old", []byte("data")); err != nil {
		t.Fatal(err)
	}
	before, result, err := s.Stat(ctx, "old")
	if err != nil || result.Errno != 0 || before.Size != 4 {
		t.Fatalf("stat: %+v %+v %v", before, result, err)
	}
	result, err = s.Rename(ctx, "old", "new")
	if err != nil || result.Errno != 0 {
		t.Fatalf("rename: %+v %v", result, err)
	}
	names, result, err := s.ReadDir(ctx)
	if err != nil || result.Errno != 0 || len(names) != 1 || names[0] != "new" {
		t.Fatalf("readdir: %v %+v %v", names, result, err)
	}
	_, result, err = s.Stat(ctx, "old")
	if err != nil || result.Errno != int(syscall.ENOENT) {
		t.Fatalf("old path still visible: %+v %v", result, err)
	}
}

func TestRenameReplaceUsesSupervisedHelper(t *testing.T) {
	s, _ := startTestHelper(t)
	ctx := context.Background()
	for _, item := range []struct{ name, value string }{{"target", "old"}, {"staged", "new"}} {
		if result, err := s.WriteFile(ctx, item.name, []byte(item.value)); err != nil || result.Errno != 0 {
			t.Fatalf("write %s: %+v %v", item.name, result, err)
		}
	}
	if result, err := s.RenameReplace(ctx, "staged", "target"); err != nil || result.Errno != 0 {
		t.Fatalf("replace: %+v %v", result, err)
	}
	data, result, err := s.ReadFile(ctx, "target")
	if err != nil || result.Errno != 0 || string(data) != "new" {
		t.Fatalf("target: %q %+v %v", data, result, err)
	}
}

func TestStrictFrames(t *testing.T) {
	for _, s := range []string{`{"unexpected":true}`, `{} {}`, strings.Repeat("x", maxFrame+1)} {
		if _, err := decode([]byte(s)); err == nil {
			t.Fatal("accepted invalid frame")
		}
	}
	for _, change := range []func(*frame){func(f *frame) { f.Seq = 3 }, func(f *frame) { f.RunID = "other" }, func(f *frame) { f.Op = "arbitrary" }, func(f *frame) { f.Version = Protocol + 1 }, func(f *frame) { f.Version = Protocol - 1 }} {
		spec := StartSpec{RunID: "r", SessionID: "s", InstanceID: "i", ActorID: "a", Mount: t.TempDir(), ProbeOnly: true}
		first := frame{header: header{Version: Protocol, Build: Build, RunID: "r", SessionID: "s", InstanceID: "i", ActorID: "a", Seq: 1, Op: "hello"}, Spec: &spec}
		next := first
		next.Seq = 2
		next.Op = "close"
		change(&next)
		var in, out bytes.Buffer
		_ = encode(&in, first)
		_ = encode(&in, next)
		if err := serve(context.Background(), &in, &out, func(string, string) (Identity, error) { return Identity{MountID: 1}, nil }); err == nil {
			t.Fatal("accepted invalid protocol")
		}
	}
}

func TestHandshakeRejectsChangedPreparedHostIdentity(t *testing.T) {
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	mount := t.TempDir()
	_, err = Start(context.Background(), bin, StartSpec{RunID: "run", SessionID: "session", InstanceID: "host-change", ActorID: "client", Mount: mount, OutputDir: t.TempDir(), RequestTimeout: time.Second, ExpectedIdentity: &Identity{MountID: 99, Root: mount, FSType: "fixture", Source: "temporary-directory", HostID: "different-host"}})
	if err == nil || !strings.Contains(err.Error(), "prepared mount identity changed") {
		t.Fatalf("changed host identity accepted: %v", err)
	}
	if _, err = os.Stat(filepath.Join(mount, ".dingofs-test", "run", "host-change")); !os.IsNotExist(err) {
		t.Fatalf("case namespace created despite identity mismatch: %v", err)
	}
}

type faultWriter struct {
	mode string
	out  io.Writer
	spec *StartSpec
}

func (w faultWriter) Write(b []byte) (int, error) {
	var f frame
	if json.Unmarshal(bytes.TrimSpace(b), &f) != nil {
		return w.out.Write(b)
	}
	// The controller-kill test checks these exact helper process identities after
	// killing its own child. Capture them after the successful case handshake.
	if dir := os.Getenv("DINGOFS_TEST_FSYNC_RUNNER_DIR"); dir != "" && f.Op == "hello" && f.Error == "" && w.spec != nil && !w.spec.ProbeOnly {
		stat, err := os.ReadFile("/proc/self/stat")
		if err != nil {
			return 0, err
		}
		if err := os.WriteFile(filepath.Join(dir, f.InstanceID+"-"+f.ActorID+".stat"), stat, 0600); err != nil {
			return 0, err
		}
	}
	if (f.Op == "write_seeded_sync_open" || f.Op == "write_sync") && w.spec != nil && f.Error == "" && f.Result.Errno == 0 && os.Getenv("DINGOFS_TEST_TRUNCATE_FSYNC_REPLY") == "1" {
		// The streamed writer also emits intermediate acknowledgements. Drop
		// the reply only once the fixture's entire 4 MiB file exists.
		payload := filepath.Join(w.spec.Mount, ".dingofs-test", f.RunID, f.InstanceID, "payload")
		if info, err := os.Stat(payload); err == nil && info.Size() == 4<<20 {
			_, _ = w.out.Write(b[:len(b)/2])
			os.Exit(9)
		}
	}
	// Simulate only the DingoFS upload log. The writer, restart and retained
	// manifest verification use actual independent helpers and local files.
	if f.Op == "publish_mutation" && w.spec != nil && f.Result.Errno == 0 && f.Error == "" && os.Getenv("DINGOFS_TEST_RANDOM_PUT") == "1" {
		log := filepath.Join(filepath.Dir(w.spec.Mount), "log", "block_access_1001_fixture.log")
		if err := os.WriteFile(log, []byte("async_put_block (fs/blocks/0/1/1001_0_4096, 4096) : OK <0.1>\n"), 0600); err != nil {
			return 0, err
		}
	}
	if f.Op == "rewrite_shared_sync" && w.spec != nil && w.spec.InstanceID == "handoff-lost" && f.Result.Errno == 0 && f.Error == "" {
		os.Exit(9)
	}
	coldDigest := f.Op == "digest_first_open" && w.mode == "client3"
	measuredRead := f.Op == "read_direct" || coldDigest
	if w.spec != nil && f.Result.Errno == 0 && (f.Op == "write" || measuredRead) {
		if mode, err := os.ReadFile(filepath.Join(w.spec.Mount, ".fixture-joint-normal")); err == nil && (!coldDigest || string(mode) == "cold-digest") {
			// The target still returns the correct data. For neighbour-hit,
			// credit only the second file to remote cache, and both reads to VFS.
			remoteBytes, vfsBytes := f.Result.Bytes, f.Result.Bytes
			if string(mode) == "neighbour-hit" && measuredRead && f.Result.Bytes > 0 {
				other, err := os.ReadFile(filepath.Join(w.spec.Mount, ".fixture-neighbour"))
				if err != nil {
					return 0, err
				}
				remoteBytes = int64(len(other))
				vfsBytes += remoteBytes
			}
			path := filepath.Join(w.spec.Mount, ".stats")
			raw, _ := os.ReadFile(path)
			lines := strings.Split(string(raw), "\n")
			for i, line := range lines {
				key, value, _ := strings.Cut(line, ":")
				key = strings.TrimSpace(key)
				n, _ := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
				increment := int64(0)
				if f.Op == "write" && (key == "dingofs_remote_cache_cluster_cache_total_bytes" || key == "dingofs_block_write_block_bps_total_count") {
					increment = f.Result.Bytes
				}
				if measuredRead {
					switch key {
					case "dingofs_remote_cache_cluster_range_total_bytes":
						increment = remoteBytes
					case "dingofs_vfs_read_bps_total_count":
						if string(mode) == "missing-vfs" {
							lines[i] = ""
							continue
						}
						increment = vfsBytes
					case "dingofs_block_read_block_bps_total_count":
						if string(mode) == "object-fallback" {
							increment = f.Result.Bytes
						}
					}
				}
				if measuredRead && key == "dingofs_remote_cache_hit_count" && f.Result.Bytes > 0 {
					increment = 1
				}
				if increment > 0 {
					lines[i] = fmt.Sprintf("%s: %d", key, n+increment)
				}
			}
			if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0600); err != nil {
				return 0, err
			}
		}
	}
	if f.Op == "mkdir" && w.mode == "mkdir-die" {
		os.Exit(9)
	}
	if f.Op == "publish_mutation" && w.mode == "mutation-die" {
		os.Exit(9)
	}
	if f.Op == "append" && w.mode == "append-die" {
		os.Exit(9)
	}
	if f.Op == "hello" && w.mode == "handshake-stall" {
		_, _ = io.Copy(io.Discard, os.Stdin)
		return w.out.Write(b)
	}
	if f.Op == "close" && w.spec != nil && !w.spec.ProbeOnly {
		delayPath := filepath.Join(w.spec.Mount, ".fixture-close-delay-"+f.ActorID)
		if value, err := os.ReadFile(delayPath); err == nil {
			if delay, err := time.ParseDuration(string(value)); err == nil {
				_ = os.Remove(delayPath)
				_ = os.WriteFile(filepath.Join(w.spec.Mount, ".fixture-close-started-"+f.ActorID), nil, 0600)
				time.Sleep(delay)
			}
		}
		if _, e := os.Stat(filepath.Join(w.spec.Mount, ".fixture-change-on-close")); e == nil {
			_ = os.WriteFile(filepath.Join(w.spec.Mount, ".fixture-mount-id"), []byte("100"), 0600)
		}
	}
	if f.Op == "write" {
		switch w.mode {
		case "die":
			os.Exit(9)
		case "stall":
			_, _ = io.Copy(io.Discard, os.Stdin)
			return 0, io.ErrClosedPipe
		case "late":
			_, _ = io.Copy(io.Discard, os.Stdin)
			return w.out.Write(b)
		case "stderr":
			for i := 0; i < 200; i++ {
				_, _ = os.Stderr.Write(bytes.Repeat([]byte("x"), 4096))
			}
		}
	}
	if (f.Op == "write_sync" || f.Op == "rename_replace") && w.mode == "mutation-die" {
		os.Exit(9)
	}
	if w.mode == "lose-"+f.Op {
		os.Exit(9)
	}
	return w.out.Write(b)
}

func TestLostSyncWriteAndRenameReplaceAreUnknown(t *testing.T) {
	for _, tc := range []struct {
		name, op, path string
		data, want     []byte
	}{
		{"fsynced write", "write_sync", "payload", []byte("written"), []byte("written")},
		{"partial sync write", "write_sync", "payload", bytes.Repeat([]byte("p"), (64<<10)+1), bytes.Repeat([]byte("p"), 64<<10)},
		{"rename replacement", "rename_replace", "target", []byte("new version"), []byte("new version")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bin, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			mount := t.TempDir()
			s, err := Start(context.Background(), bin, StartSpec{RunID: "run", SessionID: "session", InstanceID: "instance", ActorID: "mutation-die", Mount: mount, OutputDir: t.TempDir(), RequestTimeout: time.Second})
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close(context.Background())
			if tc.op == "rename_replace" {
				for name, data := range map[string][]byte{"staged": tc.data, "target": []byte("old version")} {
					result, err := s.WriteFile(context.Background(), name, data)
					if err != nil || result.Errno != 0 {
						t.Fatalf("prepare %s: result=%+v err=%v", name, result, err)
					}
				}
				_, err = s.RenameReplace(context.Background(), "staged", "target")
			} else {
				_, err = s.WriteFileSyncOpen(context.Background(), "payload", tc.data)
			}
			if err == nil {
				t.Fatal("accepted a lost mutation response")
			}
			if tc.op == "write_sync" && !errors.Is(err, ErrMutationUnknown) {
				t.Errorf("lost sync write did not return unknown outcome: %v", err)
			}
			requests := 0
			for _, event := range s.Events() {
				if event.Op == tc.op {
					requests++
					if !event.Unknown {
						t.Errorf("lost mutation was not marked unknown: %+v", event)
					}
				}
			}
			if requests != 1 {
				t.Fatalf("mutation request count=%d, want 1 without retry", requests)
			}
			actual, err := os.ReadFile(filepath.Join(mount, ".dingofs-test", "run", "instance", tc.path))
			if err != nil || !bytes.Equal(actual, tc.want) {
				t.Fatalf("mutation did not reach target: bytes=%d want=%d err=%v", len(actual), len(tc.want), err)
			}
		})
	}
}

func TestSyncWriteTargetErrnoIsKnown(t *testing.T) {
	s, _ := startTestHelper(t)
	result, err := s.WriteFileSyncOpen(context.Background(), "missing/payload", []byte("data"))
	if err != nil || result.Errno != int(syscall.ENOENT) {
		t.Fatalf("target errno was not preserved: result=%+v err=%v", result, err)
	}
	for _, event := range s.Events() {
		if event.Op == "write_sync" && (event.Unknown || event.Error != "" || event.Result.Errno != int(syscall.ENOENT)) {
			t.Fatalf("known target failure classified as unknown: %+v", event)
		}
	}
}

func TestLostWriteIsUnknownAndNotRetried(t *testing.T) {
	for _, mode := range []string{"die", "stall", "late", "stderr"} {
		t.Run(mode, func(t *testing.T) {
			bin, _ := os.Executable()
			mount := t.TempDir()
			s, err := Start(context.Background(), bin, StartSpec{RunID: "run", SessionID: "session", InstanceID: "instance", ActorID: mode, Mount: mount, OutputDir: t.TempDir(), RequestTimeout: time.Second})
			if err != nil {
				t.Fatal(err)
			}
			_, err = s.WriteFile(context.Background(), "payload", []byte("written"))
			if mode != "stderr" && err == nil {
				t.Fatal("lost response accepted")
			}
			events := s.Events()
			writes := 0
			for _, e := range events {
				if e.Op == "write" {
					writes++
					if mode != "stderr" && !e.Unknown {
						t.Fatal("missing unknown")
					}
				}
			}
			if writes != 1 {
				t.Fatal("write retried")
			}
			start := time.Now()
			_ = s.Close(context.Background())
			if time.Since(start) > 5*time.Second {
				t.Fatal("unbounded shutdown")
			}
			if len(s.stderr.String()) > 65536 {
				t.Fatal("stderr unbounded")
			}
			if mode != "stderr" {
				b, e := os.ReadFile(filepath.Join(mount, ".dingofs-test", "run", "instance", "payload"))
				if e != nil || string(b) != "written" {
					t.Fatal("fixture did not perform write", e)
				}
			}
		})
	}
}
func TestCleanupPreservesUnknown(t *testing.T) {
	s, mount := startTestHelper(t)
	dir := filepath.Join(mount, ".dingofs-test", "run-test", "instance-test")
	if err := os.WriteFile(filepath.Join(dir, "sentinel"), []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(context.Background()); err == nil {
		t.Fatal("cleanup silently ignored unowned file")
	}
	if _, err := os.Stat(filepath.Join(dir, "sentinel")); err != nil {
		t.Fatal("sentinel removed", err)
	}
}

func TestReaderHelperJoinsWriterNamespaceWithoutOwningIt(t *testing.T) {
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	mount, output := t.TempDir(), t.TempDir()
	writer, err := Start(context.Background(), bin, StartSpec{RunID: "run", SessionID: "session", InstanceID: "shared", ActorID: "client1", Mount: mount, OutputDir: output, RequestTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = writer.WriteFile(context.Background(), "payload", []byte("writer-data")); err != nil {
		t.Fatal(err)
	}
	reader, err := Start(context.Background(), bin, StartSpec{RunID: "run", SessionID: "session", InstanceID: "shared", ActorID: "client2", Mount: mount, OutputDir: output, RequestTimeout: time.Second, JoinExisting: true})
	if err != nil {
		t.Fatal(err)
	}
	b, _, err := reader.ReadFile(context.Background(), "payload")
	if err != nil || string(b) != "writer-data" {
		t.Fatalf("reader data=%q err=%v", b, err)
	}
	if err = reader.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(filepath.Join(mount, ".dingofs-test", "run", "shared", "payload")); err != nil {
		t.Fatalf("reader removed writer namespace: %v", err)
	}
	if err = writer.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(filepath.Join(mount, ".dingofs-test", "run", "shared")); !os.IsNotExist(err) {
		t.Fatalf("writer namespace remains: %v", err)
	}
}

func TestCrossHostHelpersUseTraversableNamespace(t *testing.T) {
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	mount, output := t.TempDir(), t.TempDir()
	writer, err := Start(context.Background(), bin, StartSpec{RunID: "cross", SessionID: "session", InstanceID: "shared", ActorID: "client1", Mount: mount, OutputDir: output, RequestTimeout: time.Second, CrossHost: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = writer.WriteFile(context.Background(), "payload", []byte("version-one")); err != nil {
		t.Fatal(err)
	}
	reader, err := Start(context.Background(), bin, StartSpec{RunID: "cross", SessionID: "session", InstanceID: "shared", ActorID: "client2", Mount: mount, OutputDir: output, RequestTimeout: time.Second, JoinExisting: true, CrossHost: true})
	if err != nil {
		t.Fatal(err)
	}
	b, _, err := reader.ReadFile(context.Background(), "payload")
	if err != nil || string(b) != "version-one" {
		t.Fatalf("cross-host reader data=%q err=%v", b, err)
	}
	path := filepath.Join(mount, ".dingofs-test-cross-host", "cross", "shared", "payload")
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0644 {
		t.Fatalf("shared file unavailable or private: %v %v", info, err)
	}
	if err = reader.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err = writer.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestCrossHostJoinerCanMutateOnlyWhenExplicitlyAllowed(t *testing.T) {
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	mount, output := t.TempDir(), t.TempDir()
	writer, err := Start(context.Background(), bin, StartSpec{RunID: "cross-write", SessionID: "session", InstanceID: "shared", ActorID: "client1", Mount: mount, OutputDir: output, RequestTimeout: time.Second, CrossHost: true})
	if err != nil {
		t.Fatal(err)
	}
	joiner, err := Start(context.Background(), bin, StartSpec{RunID: "cross-write", SessionID: "session", InstanceID: "shared", ActorID: "client2", Mount: mount, OutputDir: output, RequestTimeout: time.Second, JoinExisting: true, CrossHost: true, AllowSharedMutation: true})
	if err != nil {
		t.Fatal(err)
	}
	if result, writeErr := joiner.WriteFile(context.Background(), "client2-probe", []byte("probe")); writeErr != nil || result.Errno != 0 {
		t.Fatalf("explicit shared mutation failed: %+v %v", result, writeErr)
	}
	if result, removeErr := joiner.Remove(context.Background(), "client2-probe"); removeErr != nil || result.Errno != 0 {
		t.Fatalf("joiner could not clean its own file: %+v %v", result, removeErr)
	}
	if err = joiner.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err = writer.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestSharedMutationRequiresCrossHostJoin(t *testing.T) {
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	_, err = Start(context.Background(), bin, StartSpec{RunID: "invalid-shared-write", SessionID: "session", InstanceID: "instance", ActorID: "client2", Mount: t.TempDir(), OutputDir: t.TempDir(), RequestTimeout: time.Second, AllowSharedMutation: true})
	if err == nil || !strings.Contains(err.Error(), "shared mutation requires cross-host join") {
		t.Fatalf("invalid shared mutation accepted: %v", err)
	}
}

func TestPublicationSyncInstanceDir(t *testing.T) {
	s, _ := startTestHelper(t)
	if op, err := s.SyncInstanceDir(t.Context()); err != nil || op.Errno != 0 {
		t.Fatalf("sync instance: %+v %v", op, err)
	}
}
