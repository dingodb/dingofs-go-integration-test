package executor

import (
	"context"
	"dingofs-test/internal/portlease"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"time"
)

// PortLease supervises reservations on the actual client host. Its helper
// retains records after handoff on lost transport, preventing unsafe reuse.
type PortLease struct {
	mu        sync.Mutex
	cmd       *exec.Cmd
	in        io.WriteCloser
	out       io.ReadCloser
	enc       *json.Encoder
	dec       *json.Decoder
	failed    error
	done      chan struct{}
	Proofs    map[string]portlease.Proof
	Ports     map[string]int
	Directory string
	Host      string
}

func AcquirePorts(ctx context.Context, helper string, endpoint RemoteEndpoint, owner string, requests []portlease.Request) (*PortLease, error) {
	var cmd *exec.Cmd
	var err error
	if endpoint.Host == "" {
		cmd = exec.Command(helper, "--internal-port-lease")
	} else {
		cmd, err = RemoteCommand(ctx, endpoint, "--internal-port-lease")
	}
	if err != nil {
		return nil, err
	}
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, child, err := os.Pipe()
	if err != nil {
		in.Close()
		return nil, err
	}
	cmd.Stdout = child
	cmd.Stderr = io.Discard
	cmd.WaitDelay = time.Second
	if err = cmd.Start(); err != nil {
		in.Close()
		out.Close()
		child.Close()
		return nil, err
	}
	child.Close()
	l := &PortLease{cmd: cmd, in: in, out: out, enc: json.NewEncoder(in), dec: json.NewDecoder(io.LimitReader(out, 1<<20)), done: make(chan struct{}), Host: endpoint.Host}
	go func() { _ = cmd.Wait(); close(l.done) }()
	r, err := l.call(ctx, portlease.Command{Op: "acquire", Owner: owner, Requests: requests})
	if err != nil {
		l.Close()
		return nil, err
	}
	if len(r.Ports) != len(requests) || r.Directory == "" {
		l.Close()
		return nil, fmt.Errorf("port lease omitted allocation evidence")
	}
	seen := map[int]bool{}
	for _, req := range requests {
		p := r.Ports[req.Name]
		if p < 1024 || p > 65535 || seen[p] || req.Fixed != 0 && p != req.Fixed || req.Fixed == 0 && (p < req.Min || p > req.Max) {
			l.Close()
			return nil, fmt.Errorf("invalid port lease response")
		}
		if req.Fixed == 0 {
			for _, ex := range req.Exclude {
				if p == ex {
					l.Close()
					return nil, fmt.Errorf("port lease returned excluded port")
				}
			}
		}
		seen[p] = true
	}
	l.Ports, l.Directory, l.Proofs = r.Ports, r.Directory, r.Proofs
	return l, nil
}
func (l *PortLease) call(ctx context.Context, c portlease.Command) (portlease.Reply, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	var r portlease.Reply
	if l.failed != nil {
		return r, l.failed
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	c.Version = portlease.Version
	done := make(chan error, 1)
	go func() {
		e := l.enc.Encode(c)
		if e == nil {
			e = l.dec.Decode(&r)
		}
		done <- e
	}()
	select {
	case err := <-done:
		if err != nil {
			l.failed = fmt.Errorf("port lease transport host=%s: %w", l.Host, err)
			l.Close()
			return portlease.Reply{}, l.failed
		}
	case <-ctx.Done():
		l.failed = fmt.Errorf("port lease transport host=%s: %w", l.Host, ctx.Err())
		l.Close()
		return portlease.Reply{}, l.failed
	}
	if r.Version != portlease.Version {
		l.failed = fmt.Errorf("port lease protocol mismatch")
		l.Close()
		return portlease.Reply{}, l.failed
	}
	if r.Error != "" {
		return r, fmt.Errorf("port lease host=%s: %s", l.Host, r.Error)
	}
	return r, nil
}
func (l *PortLease) Handoff(ctx context.Context) error {
	_, err := l.call(ctx, portlease.Command{Op: "handoff"})
	return err
}
func (l *PortLease) Release(ctx context.Context) error {
	_, err := l.call(ctx, portlease.Command{Op: "release"})
	l.Close()
	return err
}
func (l *PortLease) Close() { l.in.Close(); l.out.Close(); _ = l.cmd.Process.Kill() }
