package external

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"dingofs-test/internal/configfile"
	"dingofs-test/internal/drivers/dingofs"
	env "dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

//go:embed log_probe.py
var logProbe []byte

type logLocation struct {
	Run, Role, Host, Directory, Kind string
	Port                             int
}

func (j *journal) diagnosticsEnabled() bool {
	return j != nil && j.dir != "" && j.OwnerRunID != "" && os.Getenv("DINGOFS_FAULT_DIAGNOSTICS") == "1"
}

// Keep observations out of the recovery journal and its release decision.
func (j *journal) observeLog(loc logLocation) {
	if b, err := json.Marshal(loc); err == nil {
		_ = report.AtomicWrite(j.dir, "location-"+loc.Role+"-"+loc.Kind+".json", b)
	}
}

func (f *flow) observeStart(role, op string, result attributes) {
	if !f.j.diagnosticsEnabled() {
		return
	}
	n := f.c.env.Nodes[role[2]-'1']
	root := "/tmp/dingofs-" + f.c.run
	kind, port := "client", n.ClientPort
	switch op {
	case "mount_client_expect_fail":
		kind = "negative"
	case "mount_client", "mount_clients", "restart":
		if result.str("path_root") != root {
			return
		}
	case "start_isolated_cache", "restart_cache":
		if result.str("path_root") != root {
			return
		}
		kind, port = "cache", int(result.obj("target").number("listen_port", 0))
	default:
		return
	}
	f.j.observeLog(logLocation{f.c.run, role, n.Host, root + "/logs", kind, port})
}

// Bound collection separately from recovery. A failed probe must not affect cleanup.
func (j *journal) sample(ctx context.Context, loc logLocation, owner string) {
	if deadline, ok := ctx.Deadline(); ok && time.Until(deadline) < 10*time.Second {
		return
	}
	request := attributes{"directory": loc.Directory, "owner": owner}
	if j.Plan.ID == "TC-FAULT-INTEGRITY-013" && loc.Kind == "managed" &&
		loc.Role == "client1" && loc.Host == j.Plan.Writer && loc.Run == j.OwnerRunID {
		request["writeslice_run"] = loc.Run
	}
	req, err := json.Marshal([]attributes{request})
	if err != nil {
		return
	}
	ep := j.Plan.env.endpoint(loc.Host)
	ep.Helper = j.Plan.env.Dingo
	ssh, err := executor.SSHCommand(ep, "--internal-helper")
	if err != nil || len(ssh.Args) < 4 {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	args := ssh.Args[1 : len(ssh.Args)-2]
	cmd := exec.CommandContext(ctx, ssh.Path, append(args, "/usr/bin/python3", "-")...)
	cmd.Env = ssh.Env
	cmd.WaitDelay = 250 * time.Millisecond
	cmd.Stdin = bytes.NewReader(bytes.Join([][]byte{logProbe, []byte("main(json.loads(" + strconv.Quote(string(req)) + "))")}, []byte("\n")))
	raw, err := cmd.Output()
	var data []json.RawMessage
	if err != nil || len(raw) > 65536 || json.Unmarshal(raw, &data) != nil || len(data) != 1 {
		return
	}
	_ = report.AtomicWrite(j.dir, "sample-"+loc.Role+".json", data[0])
}

// Workflow logs disappear at drain/cleanup. Probe in parallel only after fault
// recovery was attempted, including when a later health check may still fail.
func (f *flow) sampleLogs(ctx context.Context) {
	if !f.j.diagnosticsEnabled() {
		return
	}
	var wg sync.WaitGroup
	for i, role := range []string{"fs1", "fs2", "fs3"} {
		if !f.opened[role] || i >= len(f.c.env.Nodes) {
			continue
		}
		n := f.c.env.Nodes[i]
		loc := logLocation{f.c.run, role, n.Host, "/tmp/dingofs-" + f.c.run + "/logs", "client", n.ClientPort}
		wg.Add(1)
		go func() { defer wg.Done(); f.j.sample(ctx, loc, f.c.run) }()
	}
	wg.Wait()
}

// Wrapping the managed driver also covers rollback inside Manager.Prepare.
type diagnosticDriver struct {
	*dingofs.Driver
	j *journal
}

func (d *diagnosticDriver) location(r env.Resource) (logLocation, bool) {
	if !r.Owned || r.ConfigFile == nil || (r.Role != "client1" && r.Role != "client2") {
		return logLocation{}, false
	}
	path := r.ConfigFile.Flags["log_dir"]
	port, err := strconv.Atoi(r.ConfigFile.Flags["vfs_dummy_server_port"])
	e := d.j.Plan.env
	host := strings.TrimPrefix(r.Host, e.SSHUser+"@")
	if err != nil || !configfile.ValidLogPath(r.ConfigFile.Path, path) || filepath.Dir(filepath.Dir(path)) != e.WorkRoot ||
		!strings.HasPrefix(filepath.Base(filepath.Dir(path)), d.j.OwnerRunID+"-") {
		return logLocation{}, false
	}
	for _, n := range e.Nodes {
		if n.Host == host && n.ClientPort == port {
			return logLocation{d.j.OwnerRunID, r.Role, host, path, "managed", port}, true
		}
	}
	return logLocation{}, false
}

func (d *diagnosticDriver) Start(ctx context.Context, g env.GroupSpec, c env.ClientSpec) (env.Resource, error) {
	r, err := d.Driver.Start(ctx, g, c)
	if loc, ok := d.location(r); ok {
		d.j.observeLog(loc)
	}
	return r, err
}

func (d *diagnosticDriver) Stop(ctx context.Context, r env.Resource) error {
	if loc, ok := d.location(r); ok {
		d.j.observeLog(loc)
		d.j.sample(ctx, loc, "")
	}
	return d.Driver.Stop(ctx, r)
}
