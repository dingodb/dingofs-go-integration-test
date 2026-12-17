package cachegroup

import (
	"context"
	"dingofs-test/internal/configfile"
	"dingofs-test/internal/executor"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"sort"
	"sync"
	"syscall"
	"time"
)

func writeNodeFrame(w io.Writer, v any) error {
	b, e := json.Marshal(v)
	if e != nil {
		return e
	}
	if len(b) > cacheNodeFrameLimit {
		return fmt.Errorf("cache node frame too large")
	}
	if e = binary.Write(w, binary.BigEndian, uint32(len(b))); e != nil {
		return e
	}
	_, e = w.Write(b)
	return e
}
func decodeNodeFrame(r io.Reader, v any) error {
	var n uint32
	if e := binary.Read(r, binary.BigEndian, &n); e != nil {
		return e
	}
	if n == 0 || n > cacheNodeFrameLimit {
		return fmt.Errorf("invalid cache node frame length")
	}
	b := make([]byte, n)
	if _, e := io.ReadFull(r, b); e != nil {
		return e
	}
	return json.Unmarshal(b, v)
}

// ServeCacheNode owns a single slot until the controller explicitly releases it.
// EOF or cancellation stops the child but retains durable ownership for recovery.
func ServeCacheNode(ctx context.Context, in io.Reader, out io.Writer) error {
	worker := &localNode{}
	defer worker.close()
	for {
		var q nodeRequest
		if e := decodeNodeFrame(in, &q); e != nil {
			if e == io.EOF {
				return nil
			}
			return e
		}
		timeout := q.Timeout
		if timeout <= 0 || timeout > 10*time.Minute {
			return fmt.Errorf("invalid cache node operation timeout")
		}
		opctx, cancel := context.WithTimeout(ctx, timeout)
		q.Resource.OverrideFlags = q.OverrideFlags
		r, e := worker.call(opctx, q)
		cancel()
		resp := nodeResponse{Version: q.Version, Resource: r}
		if e != nil {
			resp.Error = e.Error()
		}
		if e = writeNodeFrame(out, resp); e != nil {
			return e
		}
	}
}

type remoteNode struct {
	mu     sync.Mutex
	cmd    *exec.Cmd
	in     io.WriteCloser
	out    io.ReadCloser
	failed error
	done   chan struct{}
}

func openNode(ctx context.Context, n Node) (nodeConnection, error) {
	if n.Host == "" {
		return &localNode{}, nil
	}
	cmd, e := executor.RemoteCommand(ctx, executor.RemoteEndpoint{Host: n.Host, Helper: n.RemoteHelper, Port: n.SSHPort, ConnectTimeout: n.SSHConnectTimeout, PasswordFile: n.SSHPasswordFile, Password: n.SSHPassword}, "--internal-cache-node")
	if e != nil {
		return nil, e
	}
	in, e := cmd.StdinPipe()
	if e != nil {
		return nil, e
	}
	out, e := cmd.StdoutPipe()
	if e != nil {
		in.Close()
		return nil, e
	}
	cmd.Stderr = io.Discard
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.WaitDelay = time.Second
	if e = cmd.Start(); e != nil {
		in.Close()
		out.Close()
		return nil, e
	}
	r := &remoteNode{cmd: cmd, in: in, out: out, done: make(chan struct{})}
	go func() { cmd.Wait(); close(r.done) }()
	return r, nil
}
func (r *remoteNode) call(ctx context.Context, q nodeRequest) (NodeResource, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.failed != nil {
		return NodeResource{}, r.failed
	}
	if q.Timeout <= 0 {
		q.Timeout = 30 * time.Second
	}
	q.OverrideFlags = q.Resource.OverrideFlags
	q.Version = cacheNodeVersion
	if len(q.OverrideFlags) > 0 {
		q.Version = cacheOverrideVersion
	}
	opctx, cancel := context.WithTimeout(ctx, q.Timeout+time.Second)
	defer cancel()
	var resp nodeResponse
	done := make(chan error, 1)
	go func() {
		if e := writeNodeFrame(r.in, q); e != nil {
			done <- e
			return
		}
		done <- decodeNodeFrame(r.out, &resp)
	}()
	var e error
	select {
	case e = <-done:
	case <-opctx.Done():
		e = opctx.Err()
	}
	if e != nil {
		r.failed = fmt.Errorf("cache node operation outcome uncertain: %w", e)
		r.abort()
		return NodeResource{}, r.failed
	}
	if resp.Version != q.Version {
		r.failed = fmt.Errorf("cache node protocol mismatch")
		r.abort()
		return NodeResource{}, r.failed
	}
	resp.Resource.OverrideFlags = q.OverrideFlags
	expectedNode := q.Resource.Node
	// Neither the controller inventory alias nor its secret crosses the wire.
	// Validate every transmitted field and the actual HostID independently.
	expectedNode.HostName = ""
	expectedNode.SSHPassword = ""
	if resp.Resource.SessionID != q.Resource.SessionID || resp.Resource.Role != q.Resource.Role || resp.Resource.MemberID != q.Resource.MemberID || resp.Resource.HostID == "" || resp.Resource.Node != expectedNode || resp.Resource.Directory != q.Resource.Directory || resp.Resource.ConfigPath != q.Resource.ConfigPath || resp.Resource.Endpoint != q.Resource.Endpoint || resp.Resource.GroupName != q.Resource.GroupName || (q.Resource.HostID != "" && resp.Resource.HostID != q.Resource.HostID) {
		r.failed = fmt.Errorf("cache node response identity mismatch")
		r.abort()
		return NodeResource{}, r.failed
	}
	resp.Resource.Node.HostName = q.Resource.Node.HostName
	for _, snapshot := range []*configfile.Snapshot{resp.Resource.BaseConfig, resp.Resource.ConfigFile} {
		if snapshot != nil {
			snapshot.Flags = configfile.Redact(snapshot.Flags)
			snapshot.RedactedKeys = nil
			for k, v := range snapshot.Flags {
				if v == "[REDACTED]" {
					snapshot.RedactedKeys = append(snapshot.RedactedKeys, k)
				}
			}
			sort.Strings(snapshot.RedactedKeys)
		}
	}
	if resp.Error != "" {
		return resp.Resource, fmt.Errorf("cache node: %s", resp.Error)
	}
	return resp.Resource, nil
}
func (r *remoteNode) abort() {
	r.in.Close()
	r.out.Close()
	_ = syscall.Kill(-r.cmd.Process.Pid, syscall.SIGKILL)
}
func (r *remoteNode) close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.in.Close()
	select {
	case <-r.done:
	case <-time.After(4 * time.Second):
		r.abort()
		<-r.done
	}
	r.out.Close()
	return nil
}
