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
	budget := 2 * time.Second
	for _, client := range g.Clients {
		if client.Host != "" {
			// Automatic helper verification and tail retrieval each use SSH.
			// Share the budget across the group, including prior launches.
			budget = 4 * time.Second
			break
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), budget)
	defer cancel()
	return captureLogs(ctx, g, configs, executor.RemoteConsoleTail)
}

type remoteTail func(context.Context, executor.RemoteEndpoint, configfile.Snapshot) (string, string)

func captureLogs(ctx context.Context, g environment.GroupSpec, configs []report.ClientConfigEvidence, read remoteTail) []report.LogExcerpt {
	const limit = 8
	type result struct {
		index      int
		text, note string
	}
	// An unreachable client must not hide evidence from its peers. Give each
	// eligible launch a slot, even if its read outlives the shared deadline.
	done := make(chan result, limit)
	var logs []report.LogExcerpt
	for n := len(configs) - 1; n >= 0 && len(logs) < limit; n-- {
		c := configs[n]
		if c.Status != "generated" || c.Snapshot == nil || c.Snapshot.Kind != "generated_config" {
			continue
		}
		i := len(logs)
		logs = append(logs, report.LogExcerpt{
			Role: c.Role, Host: c.Host, ConfigSHA256: c.Snapshot.SHA256,
			Directory: c.Snapshot.Flags["log_dir"], Note: "日志采集超时，继续回收资源",
		})
		go func() {
			if ctx.Err() != nil {
				return
			}
			text, note := readConsole(ctx, g, c, read)
			if ctx.Err() == nil {
				done <- result{i, text, note}
			}
		}()
	}
	for range logs {
		var r result
		select {
		case r = <-done:
		case <-ctx.Done():
			// The deadline and an already completed read can be ready together.
			select {
			case r = <-done:
			default:
				return logs
			}
		}
		logs[r.index].Text, logs[r.index].Note = r.text, r.note
	}
	return logs
}

func readConsole(ctx context.Context, g environment.GroupSpec, c report.ClientConfigEvidence, read remoteTail) (string, string) {
	if c.Host == "" {
		return configfile.ConsoleTail(c.Snapshot.Path, c.Snapshot.Flags["log_dir"])
	}
	for _, client := range g.Clients {
		if client.Role == c.Role && client.Host == c.Host && c.GroupID == g.ID && c.SessionID == g.SessionID && c.SessionID != "" {
			return read(ctx, remoteEndpoint(g, client), *c.Snapshot)
		}
	}
	return "", "未确认远端客户端归属，仅记录日志目录"
}
