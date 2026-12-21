package report

import (
	"bytes"
	"dingofs-test/internal/configfile"
	"testing"
	"time"
)

func TestClientDetailsUseCaseWindow(t *testing.T) {
	r := regressionRun("demo", time.Now(), Pass)
	c := &r.Cases[0]
	c.SessionID = "session"
	c.ClientWindowStart = time.Unix(100, 0)
	c.ClientWindowEnd = time.Unix(110, 0)
	for i := 0; i < 3; i++ {
		r.ClientConfigs = append(r.ClientConfigs, ClientConfigEvidence{GroupID: c.GroupID, SessionID: c.SessionID, Role: "client1", PID: 100 + i, Generation: i + 1, StartedAt: time.Unix(90+int64(i)*10, 0), StoppedAt: time.Unix(100+int64(i)*10, 0), Status: "generated", Snapshot: &configfile.Snapshot{Path: "/work/client.conf", Flags: map[string]string{"cache_dir": "/disk/cache", "log_dir": "/disk/log", "private_option": "never-print"}}})
	}
	b, err := RenderHTML(r)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(b, []byte("客户端运行环境")) || bytes.Contains(b, []byte("never-print")) {
		t.Fatal("missing details or leaked flag")
	}
	p := portalPayload(t, b).Runs[0]
	if ids := p.Tasks[0].ClientIndexes; len(ids) != 1 || ids[0] != 1 || p.Instances[1].Console != "/disk/log/console.log" {
		t.Fatal(ids)
	}
}
