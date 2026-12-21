package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dingofs-test/internal/configfile"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/report"
)

func TestClientLookupDuringRunAndAfterRestart(t *testing.T) {
	base := t.TempDir()
	id, sid := strings.Repeat("a", 32), strings.Repeat("b", 32)
	dir := filepath.Join(base, id)
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	save := func(name string, x any) {
		b, err := json.Marshal(x)
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(dir, name), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	tm := func(n int) time.Time { return time.Unix(int64(n), 0).UTC() }
	save("report.json", report.Report{RunID: id, Cases: []report.CaseResult{{GroupID: "g", ID: "before"}, {GroupID: "g", ID: "during"}, {GroupID: "g", ID: "after"}}})
	var tasks []map[string]any
	for i, name := range []string{"before", "during", "after"} {
		tasks = append(tasks, map[string]any{"case_id": name, "instance_id": "inst-" + name, "session_id": sid, "group_id": "g", "started_at": tm(2 + i*4), "recorded_at": tm(5 + i*4)})
	}
	delete(tasks[2], "recorded_at")
	save("progress.json", map[string]any{"run_id": id, "tasks": tasks})
	event := func(n, pid int, action, instance string) any {
		s := &configfile.Snapshot{Kind: "generated_config", Path: "/" + instance + "/client.conf", Flags: map[string]string{"cache_dir": "/old/cache", "log_dir": "/" + instance + "/log", "private_option": "dont-show"}}
		return map[string]any{"group_id": "g", "profile": "demo", "Action": action, "At": tm(n), "Resource": environment.Resource{Host: "user@host", Role: "client1", PID: pid, Owned: true, ID: instance, ConfigFile: s, CacheDir: "/old/cache", Path: "/" + instance + "/mount"}}
	}
	save(sid+"-resources.json", []any{event(1, 101, "started", "old"), event(7, 101, "role-restart-stopped", "old"), event(8, 102, "role-restart-started", "new")})
	query := func(args ...string) string {
		var out, log bytes.Buffer
		if code := clientsCommand(append([]string{"--output", base}, args...), &out, &log); code != 0 {
			t.Fatal(log.String())
		}
		if strings.Contains(out.String(), "dont-show") {
			t.Fatal("exposed private parameter")
		}
		return out.String()
	}
	for _, tc := range []struct {
		name     string
		old, new bool
	}{{"before", true, false}, {"during", true, true}, {"inst-after", false, true}} {
		got := query("--case", tc.name, "--conf", "--run", "aaaa")
		if strings.Contains(got, "/old/client.conf") != tc.old || strings.Contains(got, "/new/client.conf") != tc.new {
			t.Fatal(got)
		}
	}
	got := query("--last", "--role", "client1", "--logs")
	if !strings.Contains(got, "/new/log/console.log") || strings.Contains(got, "/old/log") || strings.Contains(got, "client.conf") {
		t.Fatal(got)
	}
	var data struct{ Clients []report.ClientView }
	if err := json.Unmarshal([]byte(query("--history", "--format", "json")), &data); err != nil || len(data.Clients) != 2 || !data.Clients[1].ReusedCache || data.Clients[1].PID != 102 {
		t.Fatal(err, data)
	}
	if err := os.Mkdir(filepath.Join(base, "aaaa"+strings.Repeat("c", 28)), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "aaaa"+strings.Repeat("c", 28), "report.json"), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if clientsCommand([]string{"--output", base, "--run", "aaa"}, &b, &b) == 0 || !strings.Contains(b.String(), "不唯一") {
		t.Fatal(b.String())
	}
}

func TestDevClientDetails(t *testing.T) {
	t.Chdir(t.TempDir())
	x, err := newExecution(nil)
	if err != nil {
		t.Fatal(err)
	}
	x.Batches = []devBatch{{Cases: []devCase{{ID: "test", Clients: []report.ClientView{{Role: "client1", Config: "/demo/client.conf", Flags: map[string]string{"log_dir": "/demo/log"}}}}}}}
	if err = x.save(); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(x.dir, "report.html"))
	if err != nil || !bytes.Contains(b, []byte("/demo/client.conf")) || !bytes.Contains(b, []byte("客户端运行环境")) {
		t.Fatal(err)
	}
}
