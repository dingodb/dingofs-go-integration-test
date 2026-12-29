package cachegroup

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func TestOwnedCacheStartupKeepsOnlyVerifiedVersions(t *testing.T) {
	helper, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(helper)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "dingo-cache")
	if err = os.WriteFile(path, raw, 0700); err != nil {
		t.Fatal(err)
	}
	node := &localNode{resource: NodeResource{Directory: dir, Node: Node{Binary: path}}}
	defer node.close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for _, reply := range []string{"main-123456789 [local]", "error: unrelated diagnostic", "main-123456789 [local]", "main-987654321 [local]"} {
		t.Setenv("CACHE_TEST_VERSION_REPLY", reply)
		if _, err := node.start(ctx); err != nil {
			t.Fatal(err)
		}
		if err := node.stop(ctx, syscall.SIGKILL); err != nil {
			t.Fatal(err)
		}
	}
	node.recordVersion([]byte("stale-process [local]"))
	if !equalStrings(node.resource.BinaryVersions, []string{"main-123456789 [local]", "main-987654321 [local]"}) {
		t.Fatalf("unexpected cache binary versions: %q", node.resource.BinaryVersions)
	}
}

func TestDiskUsageRejectsChangedProcessBeforeObservation(t *testing.T) {
	var called atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called.Store(true)
		_, _ = w.Write([]byte("dingofs_disk_cache_0_used_bytes: 42\n"))
	}))
	defer server.Close()
	host, port, _ := net.SplitHostPort(strings.TrimPrefix(server.URL, "http://"))
	p, _ := strconv.Atoi(port)
	r := NodeResource{SessionID: "s", Role: "member1", MemberID: "m", PID: os.Getpid(), StartToken: "wrong-process", Running: true, Node: Node{ListenIP: host, ListenPort: p}}
	n := &localNode{initialized: true, resource: r}
	if _, err := n.call(context.Background(), nodeRequest{Version: cacheNodeVersion, Op: "disk_usage", Resource: r}); err == nil {
		t.Fatal("stale process identity accepted")
	}
	if _, err := n.call(context.Background(), nodeRequest{Version: cacheNodeVersion, Op: "expire_cache", Resource: r}); err == nil {
		t.Fatal("expired an unowned process")
	}
	if called.Load() {
		t.Fatal("unowned metrics queried")
	}
}

func TestCacheVarAllowlistAndExactParsing(t *testing.T) {
	for _, name := range []string{"dingofs_disk_cache_0_cache_full", "dingofs_disk_cache_1_cache_full"} {
		if !allowedCacheVar(name) {
			t.Fatalf("allowed var rejected: %s", name)
		}
	}
	for _, name := range []string{"dingofs_disk_cache_2_cache_full", "dingofs_disk_cache_0_used_bytes", "../vars"} {
		if allowedCacheVar(name) {
			t.Fatalf("unsafe var accepted: %s", name)
		}
	}
	if got, err := parseCacheVar([]byte("other: 9\ndingofs_disk_cache_0_cache_full : 1\n"), "dingofs_disk_cache_0_cache_full"); err != nil || got != "1" {
		t.Fatalf("value=%q err=%v", got, err)
	}
	if _, err := parseCacheVar([]byte("dingofs_disk_cache_1_cache_full: 0\n"), "dingofs_disk_cache_0_cache_full"); err == nil {
		t.Fatal("wrong index satisfied query")
	}
}

func TestCacheVarRequestsPlainTextFromAssignedMember(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/vars/*disk_cache*" || r.Header.Get("User-Agent") != "curl/8.0" || r.Header.Get("Accept") != "text/plain" {
			_, _ = w.Write([]byte("<html>cache metrics</html>"))
			return
		}
		_, _ = w.Write([]byte("dingofs_disk_cache_0_cache_full : 1\r\n"))
	}))
	defer server.Close()
	host, port, _ := net.SplitHostPort(strings.TrimPrefix(server.URL, "http://"))
	p, _ := strconv.Atoi(port)
	resource := NodeResource{GroupName: "test-group", MemberID: "test-member", SessionID: "test-session", StartToken: "test-process", Node: Node{ListenIP: host, ListenPort: p}}
	got, err := readCacheVarEvidence(context.Background(), &resource, "dingofs_disk_cache_0_cache_full")
	if err != nil || got != "1" {
		t.Fatalf("got=%q err=%v", got, err)
	}
	if len(resource.DiskMetrics) != 1 {
		t.Fatal("missing raw snapshot")
	}
	snapshot := resource.DiskMetrics[0]
	if snapshot.Endpoint != net.JoinHostPort(host, port) || snapshot.GroupName != resource.GroupName || snapshot.MemberID != resource.MemberID || snapshot.SessionID != resource.SessionID || snapshot.StartToken != resource.StartToken || snapshot.CapturedAt.IsZero() || !strings.Contains(snapshot.Raw, "cache_full : 1") {
		t.Fatalf("incorrect evidence: %+v", snapshot)
	}
}

func TestCacheLogMarkerAllowlist(t *testing.T) {
	for _, m := range []string{"stop(cache=Y", "90.00", "95.00"} {
		if !allowedCacheLogMarker(m) {
			t.Fatalf("marker rejected: %s", m)
		}
	}
	for _, m := range []string{".*", "90", "Disk usage"} {
		if allowedCacheLogMarker(m) {
			t.Fatalf("marker accepted: %s", m)
		}
	}
}

func TestNodeFlagsRenderMultipleCacheDirectories(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "session", "member1")
	r := NodeResource{Directory: dir, DiskLayout: DiskLayout{Directories: []DiskDirectory{{Index: 0}, {Index: 1}}}, Node: Node{ListenIP: "127.0.0.1", ListenPort: 51020}, MemberID: "id", GroupName: "group"}
	flags, _, err := nodeFlags(r, []string{"127.0.0.1:6700"})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(dir, "data-0") + "," + filepath.Join(dir, "data-1")
	if flags["cache_dir"] != want {
		t.Fatalf("cache_dir=%q want=%q", flags["cache_dir"], want)
	}
}

func TestNodeFlagsRenderCapacityQualifiedDirectories(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "session", "member1")
	r := NodeResource{Directory: dir, DiskLayout: DiskLayout{Directories: []DiskDirectory{{Index: 0, CapacityBytes: 10240}, {Index: 1, CapacityBytes: 20480}}}, Node: Node{ListenIP: "127.0.0.1", ListenPort: 51020}, MemberID: "id", GroupName: "group"}
	flags, _, err := nodeFlags(r, []string{"127.0.0.1:6700"})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(dir, "data-0") + ":10240," + filepath.Join(dir, "data-1") + ":20480"
	if flags["cache_dir"] != want {
		t.Fatalf("cache_dir=%q want=%q", flags["cache_dir"], want)
	}
}

func TestLocalNodeOwnsDiskFixtureLifecycle(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()
	root := filepath.Join(t.TempDir(), "work")
	dir := filepath.Join(root, "fixture-session", "member1")
	r := NodeResource{
		Role:       "member1",
		MemberID:   "fixture-member",
		SessionID:  "fixture-session",
		GroupName:  "fixture-group",
		Endpoint:   net.JoinHostPort("127.0.0.1", strconv.Itoa(port)),
		Directory:  dir,
		ConfigPath: filepath.Join(dir, "cache.conf"),
		Node: Node{
			ID: "fixture-node", Binary: "/bin/true", WorkRoot: root,
			ListenIP: "127.0.0.1", ListenPort: port,
		},
		DiskLayout: DiskLayout{
			Directories:    []DiskDirectory{{Index: 0, Path: filepath.Join(dir, "data-0")}},
			FreeSpaceRatio: .10,
			Fixture:        true,
		},
	}
	ops := &fakeDiskFixtureOps{free: 100 << 20, total: 500 << 20}
	node := &localNode{fixtureOps: ops}
	got, err := node.call(context.Background(), nodeRequest{Version: cacheNodeVersion, Op: "init", Resource: r})
	if err != nil {
		t.Fatal(err)
	}
	if got.DiskFixture == nil || got.DiskFixture.Device != 77 {
		t.Fatalf("fixture evidence=%+v", got.DiskFixture)
	}
	if _, err = node.call(context.Background(), nodeRequest{Version: cacheNodeVersion, Op: "release", Resource: got}); err != nil {
		t.Fatal(err)
	}
	wantTail := []string{"exists", "device", "remove-filler", "unmount", "detach", "remove"}
	if len(ops.calls) < len(wantTail) || !equalStrings(ops.calls[len(ops.calls)-len(wantTail):], wantTail) {
		t.Fatalf("cleanup calls=%v", ops.calls)
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestCacheLogMarkerReadsOwnedLogDirectory(t *testing.T) {
	dir := t.TempDir()
	os.Mkdir(filepath.Join(dir, "log"), 0700)
	os.WriteFile(filepath.Join(dir, "process.log"), []byte("startup only"), 0600)
	os.WriteFile(filepath.Join(dir, "log", "dingo-cache.info.log.test"), []byte("space%(90.22/90.00), stop(cache=Y,stage=N)\n"), 0600)
	r := NodeResource{Directory: dir}
	found, err := readCacheLogMarkerEvidence(&r, "stop(cache=Y")
	if err != nil || !found || len(r.ObservedLogEntries) != 1 {
		t.Fatalf("found=%v err=%v evidence=%v", found, err, r.ObservedLogEntries)
	}
	found, err = readCacheLogMarker(r, "95.00")
	if err != nil || found {
		t.Fatalf("wrong threshold matched: %v %v", found, err)
	}
}

func TestDiskThresholdMarkerBelongsToStopEvent(t *testing.T) {
	for _, line := range []string{
		"space%(90.00/95.00), inode%(0.01/90.00), stop(cache=Y,stage=Y)",
		"space%(97.00/90.00), stop(cache=N,stage=N)",
		"unrelated 90.00 stop(cache=Y,stage=Y)",
	} {
		if matchesDiskThresholdLine(line, "90.00") || matchesDiskThresholdLine(line, "stop(cache=Y,stage=Y)") {
			t.Fatalf("accepted unrelated marker in %q", line)
		}
	}
	line := "space%(97.00/90.00), inode%(0.01/90.00), stop(cache=Y,stage=Y)"
	if !matchesDiskThresholdLine(line, "90.00") || !matchesDiskThresholdLine(line, "stop(cache=Y,stage=Y)") {
		t.Fatal("missing matching stop event")
	}
}

func TestBuiltinCacheLayers(t *testing.T) {
	r := NodeResource{Directory: t.TempDir(), Node: Node{BaseConfig: "templates/remote-cache.conf", ListenIP: "127.0.0.1", ListenPort: 51020}, MemberID: "member", GroupName: "group", OverrideFlags: map[string]string{"log_v": "2", "id": "wrong"}}
	flags, base, err := nodeFlags(r, []string{"127.0.0.1:6700"})
	if err != nil {
		t.Fatal(err)
	}
	if base == nil || base.Path != "templates/remote-cache.conf" || len(base.SHA256) != 64 || flags["id"] != "member" || flags["log_v"] != "2" {
		t.Fatal("unexpected cache merge")
	}
}

func TestSplitCacheLifecycle(t *testing.T) {
	base := t.TempDir()
	n := Node{ID: "slot", Binary: "/bin/true", ListenIP: "127.0.0.1", ListenPort: 52032, WorkRoot: filepath.Join(base, "work")}
	n.Paths.CacheRoot = filepath.Join(base, "cache")
	n.Paths.LogRoot = filepath.Join(base, "logs")
	o := SessionOptions{Pool: Pool{Nodes: []Node{n}, GroupPrefix: "split"}, Members: []string{"member1"}}
	r := sessionResources(o, "split-session")[0]
	node := &localNode{}
	defer node.close()
	got, err := node.call(t.Context(), nodeRequest{Version: cacheNodeVersion, Op: "init", Resource: r})
	if err != nil {
		t.Fatal(err)
	}
	data := filepath.Join(n.Paths.CacheRoot, r.SessionID, r.Role, "data")
	logs := filepath.Join(n.Paths.LogRoot, r.SessionID, r.Role, "log")
	if got.ConfigFile.Flags["cache_dir"] != data || got.ConfigFile.Flags["log_dir"] != logs {
		t.Fatal("unexpected generated directories")
	}
	if _, err = os.Stat(data); err != nil {
		t.Fatal(err)
	}
	if _, err = node.call(t.Context(), nodeRequest{Version: cacheNodeVersion, Op: "release", Resource: got}); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(data); !os.IsNotExist(err) {
		t.Fatal("cache data retained")
	}
	if _, err = os.Stat(logs); err != nil {
		t.Fatal("logs lost")
	}
}

func TestBoundedCapacityMetric(t *testing.T) {
	const name = "dingofs_disk_cache_0_capacity"
	if !allowedCacheVar(name) {
		t.Fatal("missing bounded member capacity")
	}
	if got, e := parseCacheVar([]byte(name+" : 2097152\n"), name); e != nil || got != "2097152" {
		t.Fatalf("%q %v", got, e)
	}
	for _, v := range []string{"0", "-1", "2 MiB", "unknown", "18446744073709551616"} {
		if _, e := parseCacheVar([]byte(name+": "+v), name); e == nil {
			t.Fatalf("accepted %q", v)
		}
	}
}

func TestBoundedCacheFlags(t *testing.T) {
	r := NodeResource{DiskLayout: DiskLayout{CacheSizeMiB: 2}}
	flags, _, e := nodeFlags(r, nil)
	if e != nil || flags["cache_size_mb"] != "2" {
		t.Fatalf("capacity=%s err=%v", flags["cache_size_mb"], e)
	}
	for _, bad := range []NodeResource{
		{DiskLayout: DiskLayout{CacheSizeMiB: -1}},
		{DiskLayout: DiskLayout{CacheSizeMiB: 2, Fixture: true}},
		{DiskLayout: r.DiskLayout, OverrideFlags: map[string]string{"cache_size_mb": "16"}},
	} {
		if _, _, e = nodeFlags(bad, nil); e == nil {
			t.Fatal("invalid or conflicting capacity accepted")
		}
	}
}
