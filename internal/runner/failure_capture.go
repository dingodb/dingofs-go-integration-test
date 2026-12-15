package runner

import (
	"context"
	"time"

	"dingofs-test/internal/configfile"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

// Only the generated configuration of a managed launch is eligible.
// The offline renderer must never open a path supplied by an archived report.
func collectFailureLogs(g environment.GroupSpec, configs []report.ClientConfigEvidence) []report.LogExcerpt {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	done := make(chan []report.LogExcerpt, 1)
	go func() {
		var out []report.LogExcerpt
		for n := len(configs) - 1; n >= 0 && len(out) < 8 && ctx.Err() == nil; n-- {
			c := configs[n]
			if c.Status != "generated" || c.Snapshot == nil || c.Snapshot.Kind != "generated_config" {
				continue
			}
			entry := report.LogExcerpt{Role: c.Role, Host: c.Host, ConfigSHA256: c.Snapshot.SHA256}
			switch {
			case c.Host != "":
				entry.Note = "未确认远端客户端归属，仅记录日志目录"
				for _, client := range g.Clients {
					if client.Role != c.Role || client.Host != c.Host || c.GroupID != g.ID || c.SessionID != g.SessionID || c.SessionID == "" {
						continue
					}
					entry.Text, entry.Note = executor.RemoteConsoleTail(ctx, remoteEndpoint(g, client), *c.Snapshot)
					break
				}
			default:
				entry.Text, entry.Note = configfile.ConsoleTail(c.Snapshot.Path, c.Snapshot.Flags["log_dir"])
			}
			entry.Directory = c.Snapshot.Flags["log_dir"]
			out = append(out, entry)
		}
		done <- out
	}()
	select {
	case logs := <-done:
		return logs
	case <-ctx.Done():
		return []report.LogExcerpt{{Note: "日志采集超时，继续回收资源"}}
	}
}
