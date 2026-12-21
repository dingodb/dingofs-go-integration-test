package environment

import (
	"context"
	"dingofs-test/internal/configfile"
	"strings"
	"testing"
)

type clientHistoryDriver struct{ recordingDriver }

func (d *clientHistoryDriver) Start(ctx context.Context, g GroupSpec, c ClientSpec) (Resource, error) {
	r, err := d.recordingDriver.Start(ctx, g, c)
	r.ID = g.SessionID + "-" + c.Role
	r.ConfigFile = &configfile.Snapshot{Path: "/work/client.conf", Kind: "generated_config", Flags: map[string]string{"cache_dir": r.CacheDir, "log_dir": "/logs", "vfs_dummy_server_port": "12000", "private": "do-not-show"}}
	return r, err
}
func TestClientReadyEventsAndHistory(t *testing.T) {
	g := group(t)
	m := NewManager()
	var lines []string
	m.ClientNotify = func(s string) { lines = append(lines, s) }
	s, err := m.Prepare(t.Context(), g, &clientHistoryDriver{})
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Running(); err != nil {
		t.Fatal(err)
	}
	if _, err = s.RestartRole(t.Context(), "client2", true); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(t.Context()); err != nil {
		t.Fatal(err)
	}
	if len(lines) != 3 || !strings.Contains(lines[2], "/logs/console.log") || !strings.Contains(lines[0], "/work/client.conf") || strings.Contains(lines[0], "do-not-show") {
		t.Fatal(lines)
	}
	rows := s.ClientConfigEvidence()
	if len(rows) != 3 || rows[2].Generation != 2 || !rows[2].ReusedCache || rows[1].StoppedAt.IsZero() || rows[2].StoppedAt.IsZero() || rows[1].StoppedAt.After(rows[2].StartedAt) {
		t.Fatal(rows)
	}
}
