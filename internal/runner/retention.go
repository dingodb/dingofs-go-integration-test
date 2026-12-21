package runner

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"time"

	"dingofs-test/internal/configfile"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

type artifactBatch map[executor.RemoteEndpoint]map[string][]executor.ClosedArtifact

func (b artifactBatch) add(ep executor.RemoteEndpoint, root, relative string, failed bool, hash string) {
	if b[ep] == nil {
		b[ep] = map[string][]executor.ClosedArtifact{}
	}
	b[ep][root] = append(b[ep][root], executor.ClosedArtifact{Relative: relative, Failed: failed, SHA256: hash})
}

// Derive every path from the assigned inventory and the generated identities.
// A report path alone never authorizes removing a directory.
func (b artifactBatch) collect(r report.Report, g environment.GroupSpec, started time.Time, failed bool) {
	if len(r.Groups) != 1 || r.Groups[0].State != "Closed" || len(r.CleanupErrors) > 0 {
		return
	}
	group := r.Groups[0]
	if g.Mode == "managed" {
		for _, e := range r.ClientConfigs {
			if e.GroupID != g.ID || e.SessionID != group.SessionID || e.Status != "generated" || e.StoppedAt.IsZero() || e.Snapshot == nil {
				continue
			}
			w := configfile.NewWorkspace(started, r.RunID, e.SessionID, g.ID)
			role, err := w.RoleDir(e.Role)
			if err != nil {
				continue
			}
			leaf, err := w.Instance(e.ResourceID, e.Role)
			if err != nil {
				continue
			}
			rel := filepath.Join(role, leaf)
			for _, c := range g.Clients {
				if c.Role != e.Role || c.Host != e.Host || len(c.PortRange) != 2 {
					continue
				}
				root := c.WorkRoot
				if root == "" {
					root = g.WorkRoot
				}
				if filepath.Join(root, rel, "client.conf") != e.Snapshot.Path || filepath.Join(c.Paths.Root(root, "mount"), rel, "mount") != e.Mount || filepath.Join(c.Paths.Root(root, "log"), rel, "log") != e.Snapshot.Flags["log_dir"] {
					continue
				}
				ep := remoteEndpoint(g, c)
				b.add(ep, root, filepath.Join(rel, "client.conf"), failed, e.Snapshot.SHA256)
				for _, kind := range []string{"mount", "log", "cache"} {
					if kind == "cache" && failed {
						continue
					}
					b.add(ep, c.Paths.Root(root, kind), filepath.Join(rel, kind), failed, "")
				}
			}
		}
	}
	seen := map[string]bool{}
	for _, c := range r.Cases {
		s := c.CacheSession
		if s == nil || s.Quarantined || s.CleanupError != "" || seen[s.SessionID] {
			continue
		}
		seen[s.SessionID] = true
		for _, n := range s.Resources {
			if n.Running || n.SessionID != s.SessionID {
				continue
			}
			for _, resource := range g.CacheResources {
				if resource.Request.Mode != "isolated" {
					continue
				}
				for _, node := range resource.Pool.Nodes {
					if node.ID != n.Node.ID || node.WorkRoot != n.Node.WorkRoot || node.Host != n.Node.Host {
						continue
					}
					ep := executor.RemoteEndpoint{Host: node.Host, Helper: node.RemoteHelper, Port: node.SSHPort, ConnectTimeout: node.SSHConnectTimeout, PasswordFile: node.SSHPasswordFile, Password: node.SSHPassword}
					rel := filepath.Join("artifacts", s.SessionID, n.Role)
					if n.ArtifactDir == filepath.Join(node.WorkRoot, rel) {
						b.add(ep, node.WorkRoot, filepath.Join(rel, "process.log"), failed, "")
						if node.Paths.LogRoot == "" {
							b.add(ep, node.WorkRoot, filepath.Join(rel, "log"), failed, "")
						}
					}
					if node.Paths.LogRoot != "" {
						b.add(ep, node.Paths.LogRoot, filepath.Join(s.SessionID, n.Role, "log"), failed, "")
					}
				}
			}
		}
	}
}

func retainRun(ctx context.Context, r *report.Report, outcomes []groupOutcome, policy configfile.Retention, notify func(string)) {
	failed := len(r.Errors) > 0 || r.Cancelled || ctx.Err() != nil
	for _, c := range r.Cases {
		if c.Status != report.Pass && c.Status != report.Observed && c.Status != report.Skip {
			failed = true
		}
	}
	batch := artifactBatch{}
	for _, o := range outcomes {
		if o.Started {
			batch.collect(o.Report, o.Candidate.Spec, r.StartedAt, failed)
		}
	}
	for ep, roots := range batch {
		bounded, cancel := context.WithTimeout(ctx, 45*time.Second)
		result, err := executor.Retain(bounded, ep, executor.RetentionRequest{Policy: policy, Apply: true, Roots: roots})
		cancel()
		if err != nil {
			result.Warnings = append(result.Warnings, err.Error())
		}
		host := ep.Host
		if host == "" {
			host = "local"
		}
		data, _ := json.Marshal(result)
		r.Environment["retention."+host] = string(data)
		if notify != nil && (len(result.Warnings) > 0 || result.Removed > 0) {
			notify(fmt.Sprintf("资源清理  %s  已清理 %d  保留 %d  提示 %v", host, result.Removed, result.Retained, result.Warnings))
		}
	}
}
