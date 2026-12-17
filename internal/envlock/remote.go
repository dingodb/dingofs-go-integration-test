package envlock

import (
	"context"
	"dingofs-test/internal/executor"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"time"
)

type Coordinator struct {
	Name     string
	Endpoint executor.RemoteEndpoint
	// A migrated site cannot start with an empty state directory.
	Migration string
}

func (s Spec) Location() string {
	if s.Remote != nil {
		return fmt.Sprintf("ssh://%s:%d", s.Remote.Endpoint.Host, s.Remote.Endpoint.Port)
	}
	return s.Directory
}

type session struct {
	cmd    *exec.Cmd
	in     io.WriteCloser
	enc    *json.Encoder
	frames chan message
	dead   chan struct{}
	done   chan struct{}
	mu     sync.Mutex
	once   sync.Once
}

func dial(ctx context.Context, s Spec) (*session, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}
	cmd, err := executor.RemoteCommand(ctx, s.Remote.Endpoint, CoordinatorFlag)
	if err != nil {
		return nil, fmt.Errorf("协调节点 %s 无法准备 Runner，请检查 SSH 认证和部署权限", s.Remote.Name)
	}
	return connect(cmd)
}

func connect(cmd *exec.Cmd) (*session, error) {
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		in.Close()
		return nil, err
	}
	if err = cmd.Start(); err != nil {
		in.Close()
		out.Close()
		return nil, err
	}
	r := &session{cmd: cmd, in: in, enc: json.NewEncoder(in), frames: make(chan message), dead: make(chan struct{}), done: make(chan struct{})}
	go func() {
		defer cmd.Wait()
		defer close(r.dead)
		dec := json.NewDecoder(out)
		for {
			var m message
			if dec.Decode(&m) != nil {
				return
			}
			select {
			case r.frames <- m:
			case <-r.done:
				return
			}
		}
	}()
	return r, nil
}

func (r *session) stop() {
	r.once.Do(func() { close(r.done); _ = r.cmd.Process.Kill(); r.in.Close() })
}

var errDisconnected = errors.New("协调连接中断，停止执行并核验环境状态")

// Bound both writes and replies. Kill the SSH transport on cancellation so
// an unacknowledged acquire can never proceed as a local task.
func (r *session) exchange(ctx context.Context, m message, notify func(State), verify Verify) (State, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	stop := context.AfterFunc(ctx, r.stop)
	defer stop()
	for {
		if err := r.enc.Encode(m); err != nil {
			r.stop()
			return State{}, errDisconnected
		}
		for {
			select {
			case <-ctx.Done():
				r.stop()
				return State{}, ctx.Err()
			case <-r.dead:
				return State{}, errDisconnected
			case frame := <-r.frames:
				switch frame.Op {
				case "waiting":
					if notify != nil {
						notify(frame.State)
					}
					continue
				case "verify":
					if verify == nil {
						r.stop()
						return State{}, errDisconnected
					}
					bounded, cancel := context.WithTimeout(ctx, 2*time.Minute)
					err := verify(bounded, frame.Owner, frame.Data)
					cancel()
					m = message{Op: "verified", Safe: err == nil}
				case "result":
					return frame.State, frame.result()
				default:
					r.stop()
					return State{}, errDisconnected
				}
			}
			break
		}
	}
}

func (r *session) rpc(m message) (State, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return r.exchange(ctx, m, nil, nil)
}

func (s Spec) request(ctx context.Context, m message) (State, error) {
	r, err := dial(ctx, s)
	if err != nil {
		return State{}, err
	}
	defer r.stop()
	m.ID = s.ID
	m.Expected = s.Remote.Migration
	bounded, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	return r.exchange(bounded, m, nil, nil)
}

func remoteAcquire(ctx context.Context, s Spec, owner Owner, notify func(State), verify Verify, shared bool) (*Lease, error) {
	r, err := dial(ctx, s)
	if err != nil {
		return nil, err
	}
	wait, _ := time.ParseDuration(s.WaitTimeout)
	budget := wait + 30*time.Second
	if verify != nil {
		budget += 2 * time.Minute
	}
	bounded, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	owner.Host, _ = os.Hostname()
	owner.PID = os.Getpid()
	state, err := r.exchange(bounded, message{Op: "acquire", ID: s.ID, Expected: s.Remote.Migration, Wait: s.WaitTimeout, Owner: owner, Shared: shared, Auto: verify != nil}, notify, verify)
	if err != nil || state.EnvironmentID != s.ID || state.Owner.RunID != owner.RunID || !state.Held || state.Status != "running" || shared != (state.Access == "shared") {
		r.stop()
		if err == nil {
			err = errDisconnected
		}
		return nil, err
	}
	go r.heartbeat()
	return &Lease{remote: r, spec: s, State: state}, nil
}

func (r *session) heartbeat() {
	t := time.NewTicker(10 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-r.done:
			return
		case <-r.dead:
			r.stop()
			return
		case <-t.C:
			if _, err := r.rpc(message{Op: "ping"}); err != nil {
				r.stop()
				return
			}
		}
	}
}

// Guard stops workload dispatch on loss of coordination. Parent cancellation
// alone does not release the lease: cleanup still needs exclusive ownership.
func (l *Lease) Guard(parent context.Context) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(parent)
	if r := l.remote; r != nil {
		go func() {
			select {
			case <-r.dead:
				cancel()
			case <-r.done:
				cancel()
			case <-ctx.Done():
			}
		}()
	}
	return ctx, cancel
}

func (l *Lease) remoteClose(safe bool, reason string) error {
	defer l.remote.stop()
	state, err := l.remote.rpc(message{Op: "close", Safe: safe, Reason: reason})
	if err != nil || state.Owner.RunID != l.State.Owner.RunID || state.EnvironmentID != l.spec.ID || state.Held || safe != (state.Status == "ready") {
		l.State.Status = "quarantined"
		l.State.Reason = "remote release unverified"
		if err == nil {
			err = errDisconnected
		}
		return err
	}
	l.State = state
	return nil
}
