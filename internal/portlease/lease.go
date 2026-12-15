// Package portlease reserves managed-client TCP ports on the execution host.
package portlease

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
)

const Version = 1

type Request struct {
	Name            string
	Min, Max, Fixed int
	Exclude         []int
}
type Command struct {
	Version   int
	Op, Owner string
	Requests  []Request
}
type Reply struct {
	Version          int
	Proofs           map[string]Proof `json:",omitempty"`
	Ports            map[string]int
	Directory, Error string
}
type heldPort struct {
	name    string
	port    int
	info    os.FileInfo
	sockets []net.Listener
}
type lease struct {
	root   *os.Root
	held   []heldPort
	handed bool
	ports  map[string]int
}

func itoa(n int) string { return strconv.Itoa(n) }

func DefaultDirectory() string {
	return filepath.Join("/tmp", "dingofs-test-client-ports-"+itoa(os.Getuid()))
}
func acquire(dir, owner string, requests []Request) (*lease, error) {
	if owner == "" || len(owner) > 256 || len(requests) == 0 || len(requests) > 64 {
		return nil, fmt.Errorf("invalid port lease request")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() || info.Mode().Perm() != 0700 {
		return nil, fmt.Errorf("port lease directory must be a private directory")
	}
	if stat, ok := info.Sys().(*syscall.Stat_t); !ok || int(stat.Uid) != os.Getuid() {
		return nil, fmt.Errorf("port lease directory owner mismatch")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	l := &lease{root: root, ports: map[string]int{}}
	fail := func(e error) (*lease, error) { return nil, errors.Join(e, l.release()) }
	for _, r := range requests {
		if r.Name == "" || l.ports[r.Name] != 0 {
			return fail(fmt.Errorf("invalid or duplicate role"))
		}
		min, max := r.Min, r.Max
		if r.Fixed != 0 {
			min, max = r.Fixed, r.Fixed
		}
		if min < 1024 || max > 65535 || min > max {
			return fail(fmt.Errorf("invalid port range"))
		}
		excluded := map[int]bool{}
		for _, p := range r.Exclude {
			excluded[p] = true
		}
		for p := min; p <= max; p++ {
			if r.Fixed == 0 && excluded[p] {
				continue
			}
			name := itoa(p) + ".json"
			f, e := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
			if os.IsExist(e) {
				continue
			}
			if e != nil {
				return fail(e)
			}
			entry := heldPort{name: name, port: p}
			entry.info, e = f.Stat()
			if e == nil {
				e = json.NewEncoder(f).Encode(map[string]any{"owner": owner, "role": r.Name, "port": p, "supervisor_pid": os.Getpid()})
			}
			if e == nil {
				e = f.Sync()
			}
			e = errors.Join(e, f.Close())
			l.held = append(l.held, entry)
			if e != nil {
				return fail(e)
			}
			v4, e := net.Listen("tcp4", ":"+itoa(p))
			if e != nil {
				if !errors.Is(e, syscall.EADDRINUSE) {
					return fail(e)
				}
				if e = l.dropLast(); e != nil {
					return fail(e)
				}
				continue
			}
			l.held[len(l.held)-1].sockets = append(l.held[len(l.held)-1].sockets, v4)
			v6, e := net.Listen("tcp6", "[::]:"+itoa(p))
			if e != nil && !errors.Is(e, syscall.EAFNOSUPPORT) && !errors.Is(e, syscall.EPROTONOSUPPORT) && !errors.Is(e, syscall.EADDRNOTAVAIL) {
				if !errors.Is(e, syscall.EADDRINUSE) {
					return fail(e)
				}
				if e = l.dropLast(); e != nil {
					return fail(e)
				}
				continue
			}
			if e == nil {
				l.held[len(l.held)-1].sockets = append(l.held[len(l.held)-1].sockets, v6)
			}
			l.ports[r.Name] = p
			break
		}
		if l.ports[r.Name] == 0 {
			return fail(fmt.Errorf("no available managed client port for %s in [%d,%d]", r.Name, min, max))
		}
	}
	// Persist directory entries before any caller may hand ports to clients.
	directory, e := root.Open(".")
	if e != nil {
		return fail(e)
	}
	e = directory.Sync()
	e = errors.Join(e, directory.Close())
	if e != nil {
		return fail(e)
	}
	return l, nil
}
func (l *lease) dropLast() error {
	i := len(l.held) - 1
	h := l.held[i]
	for _, s := range h.sockets {
		_ = s.Close()
	}
	actual, e := l.root.Lstat(h.name)
	if e != nil {
		return e
	}
	if h.info == nil || !os.SameFile(actual, h.info) {
		return fmt.Errorf("port lease identity changed; retained %s", h.name)
	}
	if e = l.root.Remove(h.name); e != nil {
		return e
	}
	l.held = l.held[:i]
	return nil
}
func (l *lease) handoff() error {
	if l.handed {
		return fmt.Errorf("ports already handed off")
	}
	l.handed = true
	var errs []error
	for i := range l.held {
		for _, s := range l.held[i].sockets {
			errs = append(errs, s.Close())
		}
		l.held[i].sockets = nil
	}
	return errors.Join(errs...)
}
func (l *lease) release() error {
	// Even a changed record must not leave pre-handoff sockets open.
	for i := range l.held {
		for _, s := range l.held[i].sockets {
			_ = s.Close()
		}
		l.held[i].sockets = nil
	}
	var err error
	for len(l.held) > 0 {
		if err = l.dropLast(); err != nil {
			break
		}
	}
	directory, e := l.root.Open(".")
	if e == nil {
		e = errors.Join(directory.Sync(), directory.Close())
	}
	return errors.Join(err, e, l.root.Close())
}
func (l *lease) abandon() {
	if !l.handed {
		_ = l.release()
		return
	}
	for _, h := range l.held {
		for _, s := range h.sockets {
			_ = s.Close()
		}
	}
	_ = l.root.Close() // Persistent records intentionally remain after unconfirmed cleanup.
}

// Serve retains port records after handoff unless explicitly released. EOF or
// controller loss cannot prove that the managed clients have exited.
func Serve(in io.Reader, out io.Writer) error { return serve(DefaultDirectory(), in, out) }
func serve(dir string, in io.Reader, out io.Writer) error {
	d := json.NewDecoder(io.LimitReader(in, 1<<20))
	d.DisallowUnknownFields()
	enc := json.NewEncoder(out)
	var l *lease
	defer func() {
		if l != nil {
			l.abandon()
		}
	}()
	for {
		var c Command
		if e := d.Decode(&c); e != nil {
			if e == io.EOF {
				return nil
			}
			return e
		}
		r := Reply{Version: Version, Directory: dir}
		var err error
		if c.Version != Version {
			err = fmt.Errorf("port lease protocol mismatch")
		} else {
			switch c.Op {
			case "acquire":
				if l != nil {
					err = fmt.Errorf("lease already acquired")
				} else {
					l, err = acquire(dir, c.Owner, c.Requests)
					if l != nil {
						r.Ports = l.ports
						r.Proofs = l.proofs()
					}
				}
			case "handoff":
				if l == nil {
					err = fmt.Errorf("no lease")
				} else {
					err = l.handoff()
				}
			case "release":
				if l == nil {
					err = fmt.Errorf("no lease")
				} else {
					err = l.release()
					l = nil
				}
			default:
				err = fmt.Errorf("unknown port lease operation")
			}
		}
		if err != nil {
			r.Error = err.Error()
		}
		if e := enc.Encode(r); e != nil {
			return e
		}
		if err != nil || c.Op == "release" {
			return nil
		}
	}
}
