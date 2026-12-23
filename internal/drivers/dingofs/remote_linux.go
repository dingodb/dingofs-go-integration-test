package dingofs

import (
	"context"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"time"
)

// Version 3 carries the ready source identity for deferred subdirectory clients.
const managedVersion = 3
const managedOverrideVersion = 4
const managedMaxFrame = 4 << 20

type managedRequest struct {
	DevProbe      *devProbe         `json:",omitempty"`
	Recovery      *ClientRecovery   `json:",omitempty"`
	OverrideFlags map[string]string `json:",omitempty"`
	Version       int
	Op            string
	Timeout       time.Duration
	Group         environment.GroupSpec
	Client        environment.ClientSpec
	Resource      environment.Resource
	Binary        string
}
type managedResponse struct {
	Stage    *StageFiles
	Version  int
	Resource environment.Resource
	Evidence Evidence
	Error    string
}

func writeManagedFrame(w io.Writer, v any) error {
	b, e := json.Marshal(v)
	if e != nil {
		return e
	}
	if len(b) > managedMaxFrame {
		return fmt.Errorf("managed frame too large")
	}
	if e = binary.Write(w, binary.BigEndian, uint32(len(b))); e != nil {
		return e
	}
	_, e = w.Write(b)
	return e
}
func readManagedFrame(r io.Reader, v any) error {
	var n uint32
	if e := binary.Read(r, binary.BigEndian, &n); e != nil {
		return e
	}
	if n == 0 || n > managedMaxFrame {
		return fmt.Errorf("invalid managed frame length")
	}
	b := make([]byte, n)
	if _, e := io.ReadFull(r, b); e != nil {
		return e
	}
	return json.Unmarshal(b, v)
}

type remoteManaged struct {
	healthTimeout time.Duration
	stopTimeout   time.Duration
	mu            sync.Mutex
	cmd           *exec.Cmd
	in            io.WriteCloser
	out           io.ReadCloser
	done          chan struct{}
	host          string
	failed        error
}

func openManaged(ctx context.Context, endpoint executor.RemoteEndpoint) (*remoteManaged, error) {
	cmd, e := executor.RemoteCommand(ctx, endpoint, "--internal-managed")
	if e != nil {
		return nil, e
	}
	in, e := cmd.StdinPipe()
	if e != nil {
		return nil, e
	}
	out, childOut, e := os.Pipe()
	if e != nil {
		in.Close()
		return nil, e
	}
	cmd.Stdout = childOut
	cmd.Stderr = io.Discard
	cmd.WaitDelay = time.Second
	if e = cmd.Start(); e != nil {
		childOut.Close()
		in.Close()
		out.Close()
		return nil, e
	}
	childOut.Close()
	s := &remoteManaged{cmd: cmd, in: in, out: out, host: endpoint.Host, done: make(chan struct{})}
	go func() { cmd.Wait(); close(s.done) }()
	return s, nil
}
func (s *remoteManaged) close() { s.in.Close(); s.out.Close(); s.cmd.Process.Kill() }
func managedRequestLimit(op string) time.Duration {
	if op == "ready" || op == "stop" {
		return 10 * time.Minute // Maximum configured lifecycle timeout.
	}
	return time.Minute
}

func (s *remoteManaged) call(ctx context.Context, r managedRequest) (managedResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var result managedResponse
	if s.failed != nil {
		return result, s.failed
	}
	budget := time.Minute
	var replyGrace time.Duration
	// FUSE shutdown can wait for inflight block transfers. Respect an
	// explicitly extended stop budget without extending the caller deadline.
	if r.Op == "stop" && s.stopTimeout > budget {
		budget = min(s.stopTimeout, managedRequestLimit(r.Op))
		replyGrace = 5 * time.Second
	}
	if r.Op == "ready" {
		if s.healthTimeout > 0 {
			budget = min(s.healthTimeout, managedRequestLimit(r.Op))
		}
		// Keep the supervisor reachable for Stop when the health check expires.
		// A cancelled parent or a lost SSH stream still fails closed.
		replyGrace = 5 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, budget+replyGrace)
	defer cancel()
	deadline, _ := ctx.Deadline()
	r.Timeout = min(budget, time.Until(deadline))
	r.Version = managedVersion
	if len(r.OverrideFlags) > 0 {
		r.Version = managedOverrideVersion
	}
	done := make(chan error, 1)
	go func() {
		if e := writeManagedFrame(s.in, r); e != nil {
			done <- e
			return
		}
		done <- readManagedFrame(s.out, &result)
	}()
	select {
	case e := <-done:
		if e != nil {
			s.failed = s.uncertain(r, e)
			s.close()
			return managedResponse{}, s.failed
		}
	case <-ctx.Done():
		s.failed = s.uncertain(r, ctx.Err())
		s.close()
		return managedResponse{}, s.failed
	}
	if result.Version != r.Version {
		s.failed = s.uncertain(r, fmt.Errorf("remote managed protocol mismatch"))
		s.close()
		return managedResponse{}, s.failed
	}
	if result.Error != "" {
		return result, fmt.Errorf("remote managed %s host=%s: %s", r.Op, s.host, result.Error)
	}
	if (r.Op == "start" || r.Op == "ready") && (result.Resource.ID == "" || !result.Resource.Owned || result.Resource.PID <= 0 || result.Resource.StartToken == "" || result.Resource.Executable == "") {
		s.failed = s.uncertain(r, fmt.Errorf("remote managed response omitted owned identity"))
		s.close()
		return managedResponse{}, s.failed
	}
	return result, nil
}
func endpointFor(g environment.GroupSpec, c environment.ClientSpec) executor.RemoteEndpoint {
	helper := c.RemoteHelper
	if helper == "" {
		helper = g.RemoteHelper
	}
	return executor.RemoteEndpoint{IdentityFile: c.SSHIdentityFile, KnownHostsFile: c.SSHKnownHostsFile, Host: c.Host, Helper: helper, Port: c.SSHPort, ConnectTimeout: c.SSHConnectTimeout, PasswordFile: c.SSHPasswordFile, Password: c.SSHPassword}
}
func ProbeBinaryOnEndpoint(ctx context.Context, localHelper string, endpoint executor.RemoteEndpoint, binary string) (Evidence, error) {
	if endpoint.Host == "" {
		return ProbeBinary(ctx, binary)
	}
	s, e := openManaged(ctx, endpoint)
	if e != nil {
		return Evidence{}, e
	}
	defer s.close()
	r, e := s.call(ctx, managedRequest{Op: "probe", Binary: binary})
	return r.Evidence, e
}
func (d *Driver) startRemote(ctx context.Context, g environment.GroupSpec, c environment.ClientSpec) (environment.Resource, error) {
	s, e := openManaged(ctx, endpointFor(g, c))
	if e != nil {
		return environment.Resource{}, e
	}
	s.healthTimeout = g.Lifecycle.WithDefaults().HealthTimeout
	s.stopTimeout = g.Lifecycle.WithDefaults().StopTimeout
	r, e := s.call(ctx, managedRequest{OverrideFlags: c.OverrideFlags, Op: "start", Group: g, Client: c})
	r.Resource.Host = c.Host
	if r.Resource.ID != "" {
		d.mu.Lock()
		if d.remotes == nil {
			d.remotes = map[string]*remoteManaged{}
		}
		d.remotes[r.Resource.ID] = s
		d.mu.Unlock()
	} else {
		s.close()
	}
	return r.Resource, e
}
func (d *Driver) remote(r environment.Resource) (*remoteManaged, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	s := d.remotes[r.ID]
	if s == nil || s.host != r.Host {
		return nil, fmt.Errorf("untracked remote managed resource")
	}
	return s, nil
}
func (d *Driver) readyRemote(ctx context.Context, r environment.Resource) (environment.Resource, error) {
	s, e := d.remote(r)
	if e != nil {
		return r, e
	}
	res, e := s.call(ctx, managedRequest{Op: "ready", Resource: r})
	if res.Resource.ID != "" {
		r = res.Resource
		r.Host = s.host
	}
	return r, e
}
func (d *Driver) stopRemote(ctx context.Context, r environment.Resource) error {
	s, e := d.remote(r)
	if e != nil {
		return e
	}
	result, e := s.call(ctx, managedRequest{Op: "stop", Resource: r})
	if p := result.Resource.Launch; r.Launch != nil && p != nil && p.Token == r.StartToken && p.PID == r.PID {
		r.Launch.Commands = p.Commands
		r.Launch.Exit = p.Exit
		r.Launch.Signal = p.Signal
	}
	if e == nil {
		s.close()
	}
	return e
}

// ServeManaged keeps the local Driver and its owned process handles alive for
// the lifetime of the SSH stream. A lost stream never acknowledges cleanup.
func ServeManaged(ctx context.Context, in io.Reader, out io.Writer) error {
	helper, e := os.Executable()
	if e != nil {
		return e
	}
	d := &Driver{Helper: helper}
	var owned environment.Resource
	defer func() {
		if owned.ID != "" {
			clean, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			_ = d.Stop(clean, owned)
		}
	}()
	for {
		var req managedRequest
		readDone := make(chan error, 1)
		go func() { readDone <- readManagedFrame(in, &req) }()
		select {
		case e = <-readDone:
		case <-ctx.Done():
			return ctx.Err()
		}
		if e != nil {
			if e == io.EOF {
				return nil
			}
			return e
		}
		if (req.Version != managedVersion && req.Version != managedOverrideVersion) || req.Timeout <= 0 || req.Timeout > managedRequestLimit(req.Op) {
			return fmt.Errorf("invalid managed request")
		}
		bounded, cancel := context.WithTimeout(ctx, req.Timeout)
		res := managedResponse{Version: req.Version}
		var callErr error
		switch req.Op {
		case "recover-client":
			if owned.ID != "" || req.Recovery == nil {
				callErr = fmt.Errorf("invalid recovery session")
				break
			}
			callErr = reconcileLocal(bounded, *req.Recovery)
		case "inspect-writer-stage":
			res.Stage, callErr = inspectWriterStage(bounded, req.Resource)
		case "dev-probe":
			callErr = req.DevProbe.check(bounded)
		case "probe":
			res.Evidence, callErr = ProbeBinary(bounded, req.Binary)
		case "start":
			if owned.ID != "" {
				callErr = fmt.Errorf("managed supervisor already owns a client")
				break
			}
			req.Client.OverrideFlags = req.OverrideFlags
			req.Client.Host = ""
			var dir string
			dir, callErr = os.MkdirTemp("", "dingofs-managed-evidence-")
			if callErr == nil {
				req.Group.OutputDir = dir
				res.Resource, callErr = d.Start(bounded, req.Group, req.Client)
				owned = res.Resource
			}
		case "ready":
			req.Resource.Host = ""
			if !managedOwned(owned, req.Resource) {
				callErr = fmt.Errorf("remote resource ownership mismatch")
				break
			}
			res.Resource, callErr = d.Ready(bounded, req.Resource)
			if res.Resource.ID != "" {
				owned = res.Resource
			}
		case "stop":
			req.Resource.Host = ""
			if !managedOwned(owned, req.Resource) {
				callErr = fmt.Errorf("remote resource ownership mismatch")
				break
			}
			callErr = d.Stop(bounded, req.Resource)
			res.Resource.Launch = req.Resource.Launch
			if callErr == nil {
				owned = environment.Resource{}
			}
		default:
			callErr = fmt.Errorf("unknown managed operation")
		}
		cancel()
		if callErr != nil {
			res.Error = callErr.Error()
		}
		if e = writeManagedFrame(out, res); e != nil {
			return e
		}
		if req.Op == "stop" && callErr == nil {
			return nil
		}
	}
}

func managedOwned(a, b environment.Resource) bool {
	return a.ID != "" && a.ID == b.ID && a.Role == b.Role && a.Path == b.Path && a.CacheDir == b.CacheDir && sameProcess(a, b)
}

func (s *remoteManaged) uncertain(r managedRequest, cause error) error {
	namespace := r.Resource.ID
	if namespace == "" {
		namespace = r.Group.SessionID + "-" + r.Client.Role
	}
	return errors.Join(fmt.Errorf("remote managed ownership/stop unconfirmed host=%s: %w", s.host, cause), &executor.ResidualError{PID: s.cmd.Process.Pid, Host: s.host, Namespace: "managed:" + namespace})
}

// Each remote role owns its SSH channel. The controller map is mutex protected.
func (*Driver) ParallelRemoteStart() bool { return true }
