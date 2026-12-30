package executor

import (
	"bufio"
	"context"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/sshcredentials"
	"dingofs-test/internal/steptrace"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"
)

type Supervisor struct {
	helperPID              int
	startToken             string
	mu                     sync.Mutex
	cmd                    *exec.Cmd
	in                     io.WriteCloser
	responses              chan received
	done                   chan struct{}
	waitErr                error
	spec                   StartSpec
	seq                    uint64
	identity               Identity
	processIdentity        ProcessIdentity
	events                 []Event
	broken, closed, retain bool
	closeErr               error
	stderr                 *boundedLog
	remoteHost             string
}
type received struct {
	f   frame
	err error
}
type boundedLog struct {
	mu sync.Mutex
	b  []byte
}

func (w *boundedLog) Write(b []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	n := len(b)
	if room := 65536 - len(w.b); room > 0 {
		w.b = append(w.b, b[:min(room, len(b))]...)
	}
	return n, nil
}
func (w *boundedLog) String() string { w.mu.Lock(); defer w.mu.Unlock(); return string(w.b) }
func Start(ctx context.Context, executable string, spec StartSpec) (*Supervisor, error) {
	return start(ctx, executable, spec, (*Supervisor).terminate)
}

var sshTargetPattern = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.:@-]*$`)
var sshBinaryPattern = regexp.MustCompile(`^/[A-Za-z0-9_./-]+$`)

// StartOn runs a helper locally for an empty host and over SSH otherwise.
func StartOn(ctx context.Context, localHelper, remoteHelper, host string, spec StartSpec) (*Supervisor, error) {
	return StartOnEndpoint(ctx, localHelper, RemoteEndpoint{Host: host, Helper: remoteHelper}, spec)
}

type RemoteEndpoint struct {
	IdentityFile, KnownHostsFile string `json:"-" yaml:"-"`
	Host, Helper, PasswordFile   string
	Password                     string `json:"-"`
	Port                         int
	ConnectTimeout               time.Duration
}

func StartOnEndpoint(ctx context.Context, localHelper string, endpoint RemoteEndpoint, spec StartSpec) (*Supervisor, error) {
	if endpoint.Host == "" {
		return Start(ctx, localHelper, spec)
	}
	cmd, err := RemoteCommand(ctx, endpoint, "--internal-helper")
	if err != nil {
		return nil, err
	}
	s, err := startCommand(ctx, cmd, spec, endpoint.Host, (*Supervisor).terminate)
	if err != nil && endpoint.PasswordFile == "" && endpoint.Password == "" && strings.Contains(err.Error(), "Permission denied") {
		return nil, fmt.Errorf("SSH authentication failed for %s; configure passwordless SSH, ssh_password, or ssh_password_file: %w", endpoint.Host, err)
	}
	return s, err
}

// SSHCommand constructs a validated, noninteractive remote internal command.
func SSHCommand(endpoint RemoteEndpoint, entrypoint string) (*exec.Cmd, error) {
	return sshCommand(endpoint, entrypoint, true)
}

// ValidateSSHCommand checks declared transport fields without loading the
// controller's private SSH catalog when expanding offline inventories.
func ValidateSSHCommand(endpoint RemoteEndpoint, entrypoint string) error {
	_, err := sshCommand(endpoint, entrypoint, false)
	return err
}

func sshCommand(endpoint RemoteEndpoint, entrypoint string, resolve bool) (*exec.Cmd, error) {
	if endpoint.Helper == "" {
		endpoint.Helper = "/automatic-helper"
	}
	if entrypoint != RetentionFlag && entrypoint != "--internal-helper" && entrypoint != "--internal-managed" && entrypoint != "--internal-config-file" && entrypoint != "--internal-cache-node" && entrypoint != "--internal-port-lease" && entrypoint != "--internal-environment" && entrypoint != "--internal-regression" {
		return nil, fmt.Errorf("invalid internal entrypoint")
	}
	if !sshTargetPattern.MatchString(endpoint.Host) || !filepath.IsAbs(endpoint.Helper) || filepath.Clean(endpoint.Helper) != endpoint.Helper || !sshBinaryPattern.MatchString(endpoint.Helper) {
		return nil, fmt.Errorf("invalid SSH host or remote helper path")
	}
	port := endpoint.Port
	if port == 0 {
		port = 22
	}
	connectTimeout := endpoint.ConnectTimeout
	if connectTimeout == 0 {
		connectTimeout = 8 * time.Second
	}
	if port < 1 || port > 65535 || connectTimeout < time.Second || connectTimeout > 60*time.Second || connectTimeout%time.Second != 0 {
		return nil, fmt.Errorf("invalid SSH port or connection timeout")
	}
	// Resolve on a local copy. No secrets or key paths enter the endpoint
	// stored in plans, worker snapshots, recovery data or execution reports.
	if resolve && endpoint.Password == "" && endpoint.PasswordFile == "" && endpoint.IdentityFile == "" {
		var err error
		endpoint.Password, endpoint.IdentityFile, err = sshcredentials.Lookup(endpoint.Host, port)
		if err != nil {
			return nil, err
		}
	}
	if endpoint.Password != "" && endpoint.PasswordFile != "" {
		return nil, fmt.Errorf("configure only one of ssh_password and ssh_password_file")
	}
	args := []string{"-T", "-o", "BatchMode=yes", "-o", fmt.Sprintf("ConnectTimeout=%d", int(connectTimeout/time.Second))}
	if endpoint.IdentityFile != "" {
		if !filepath.IsAbs(endpoint.IdentityFile) {
			return nil, fmt.Errorf("SSH identity requires an absolute path")
		}
		args = append(args, "-i", endpoint.IdentityFile, "-o", "IdentitiesOnly=yes")
	}
	if endpoint.KnownHostsFile != "" {
		if !filepath.IsAbs(endpoint.KnownHostsFile) || !sshBinaryPattern.MatchString(endpoint.KnownHostsFile) {
			return nil, fmt.Errorf("invalid SSH known hosts path")
		}
		args = append(args, "-o", "UserKnownHostsFile="+endpoint.KnownHostsFile, "-o", "StrictHostKeyChecking=yes")
	}
	if endpoint.PasswordFile != "" || endpoint.Password != "" {
		if endpoint.PasswordFile != "" {
			if err := validateSSHPasswordFile(endpoint.PasswordFile); err != nil {
				return nil, err
			}
		}
		if _, err := exec.LookPath("sshpass"); err != nil {
			return nil, fmt.Errorf("password SSH requires sshpass: %w", err)
		}
		args[2] = "BatchMode=no"
		args = append(args, "-o", "PreferredAuthentications=password,keyboard-interactive", "-o", "PubkeyAuthentication=no", "-o", "NumberOfPasswordPrompts=1", "-o", "StrictHostKeyChecking=yes")
	}
	if entrypoint == "--internal-environment" {
		args = append(args, "-o", "ServerAliveInterval=5", "-o", "ServerAliveCountMax=3", "-o", "StrictHostKeyChecking=yes")
	}
	if entrypoint == "--internal-regression" {
		args = append(args, "-o", "ServerAliveInterval=30", "-o", "ServerAliveCountMax=3", "-o", "StrictHostKeyChecking=yes")
	}
	if port != 22 {
		args = append(args, "-p", fmt.Sprint(port))
	}
	args = append(args, endpoint.Host, endpoint.Helper, entrypoint)
	cmd := exec.Command("ssh", args...)
	if endpoint.PasswordFile != "" {
		cmd = exec.Command("sshpass", append([]string{"-f", endpoint.PasswordFile, "ssh"}, args...)...)
	} else if endpoint.Password != "" {
		cmd = exec.Command("sshpass", append([]string{"-e", "ssh"}, args...)...)
		cmd.Env = append(os.Environ(), "SSHPASS="+endpoint.Password)
	}
	return cmd, nil
}

func validateSSHPasswordFile(path string) error {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return fmt.Errorf("ssh_password_file must be a clean absolute path")
	}
	info, err := os.Lstat(path)
	if err != nil {
		// PathError includes the private credential location. Preserve the
		// underlying cause for diagnostics without exposing that path.
		if pe, ok := err.(*os.PathError); ok {
			err = pe.Err
		}
		return fmt.Errorf("ssh_password_file: %w", err)
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
		return fmt.Errorf("ssh_password_file must be a regular file readable only by its owner")
	}
	if stat, ok := info.Sys().(*syscall.Stat_t); !ok || stat.Uid != uint32(os.Geteuid()) {
		return fmt.Errorf("ssh_password_file must be owned by the runner user")
	}
	return nil
}

func start(ctx context.Context, executable string, spec StartSpec, settle func(*Supervisor) error) (*Supervisor, error) {
	return startCommand(ctx, exec.Command(executable, "--internal-helper"), spec, "", settle)
}
func startCommand(ctx context.Context, cmd *exec.Cmd, spec StartSpec, remoteHost string, settle func(*Supervisor) error) (*Supervisor, error) {
	if spec.RequestTimeout <= 0 {
		return nil, fmt.Errorf("positive request timeout required")
	}
	if spec.AllowSharedMutation && (!spec.JoinExisting || !spec.CrossHost || spec.ProbeOnly || spec.Reclaim || spec.OperationViewRoot) {
		return nil, fmt.Errorf("shared mutation requires cross-host join")
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.WaitDelay = 2 * time.Second
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, outWriter, err := os.Pipe()
	if err != nil {
		in.Close()
		return nil, err
	}
	cmd.Stdout = outWriter
	s := &Supervisor{cmd: cmd, in: in, spec: spec, responses: make(chan received, 1), done: make(chan struct{}), stderr: &boundedLog{}, remoteHost: remoteHost}
	cmd.Stderr = s.stderr
	if err = cmd.Start(); err != nil {
		in.Close()
		out.Close()
		outWriter.Close()
		return nil, err
	}
	outWriter.Close()
	if b, e := os.ReadFile(fmt.Sprintf("/proc/%d/stat", cmd.Process.Pid)); e == nil {
		if end := strings.LastIndex(string(b), ")"); end >= 0 {
			fields := strings.Fields(string(b[end+1:]))
			if len(fields) > 19 {
				boot, _ := os.ReadFile("/proc/sys/kernel/random/boot_id")
				s.startToken = strings.TrimSpace(string(boot)) + ":" + fields[19]
			}
		}
	}
	go func() { s.waitErr = cmd.Wait(); close(s.done) }()
	go func() {
		defer out.Close()
		scan := bufio.NewScanner(out)
		scan.Buffer(make([]byte, 4096), maxFrame+1)
		for scan.Scan() {
			f, e := decode(scan.Bytes())
			s.responses <- received{f, e}
			if e != nil {
				return
			}
		}
		err := scan.Err()
		if err == nil {
			err = io.EOF
		}
		select {
		case s.responses <- received{err: err}:
		case <-s.done:
		}
	}()
	r, err := s.exchange(ctx, frame{header: header{Op: "hello"}, Spec: &spec})
	if r.Result.Errno != 0 {
		err = errors.Join(err, syscall.Errno(r.Result.Errno))
	}
	if err != nil {
		cleanupErr := settle(s)
		if remoteHost != "" && strings.Contains(s.stderr.String(), "No such file or directory") && strings.Contains(s.stderr.String(), cmd.Args[len(cmd.Args)-2]) {
			return nil, fmt.Errorf("remote helper missing or not executable on %s: %s: %w", remoteHost, cmd.Args[len(cmd.Args)-2], errors.Join(err, cleanupErr))
		}
		return nil, fmt.Errorf("helper handshake: %w; stderr: %s", errors.Join(err, cleanupErr), s.stderr.String())
	}
	s.identity = r.Identity
	s.helperPID = r.HelperPID
	if !validProcessIdentity(r.ProcessIdentity) {
		cleanupErr := settle(s)
		return nil, fmt.Errorf("helper handshake: invalid process identity; stderr: %s: %w", s.stderr.String(), cleanupErr)
	}
	s.processIdentity = r.ProcessIdentity
	return s, nil
}

func validProcessIdentity(identity ProcessIdentity) bool {
	if identity.User == "" || identity.UID < 0 || identity.GID < 0 || len(identity.Groups) > 1024 {
		return false
	}
	for i, group := range identity.Groups {
		if group < 0 || i > 0 && identity.Groups[i-1] >= group {
			return false
		}
	}
	return true
}
func (s *Supervisor) exchange(ctx context.Context, f frame) (frame, error) {
	if err := ctx.Err(); err != nil {
		return frame{}, err
	}
	if s.broken || s.closed {
		return frame{}, fmt.Errorf("helper unavailable")
	}
	requestStarted := time.Now()
	ctx, cancel := context.WithTimeout(ctx, s.spec.RequestTimeout)
	defer cancel()
	s.seq++
	f.header = header{Version: Protocol, Build: Build, RunID: s.spec.RunID, SessionID: s.spec.SessionID, InstanceID: s.spec.InstanceID, ActorID: s.spec.ActorID, Seq: s.seq, Op: f.Op}
	type writeResult struct {
		bytes int64
		err   error
	}
	written := make(chan writeResult, 1)
	go func() {
		n, err := writeFrame(s.in, f)
		written <- writeResult{n, err}
	}()
	var r frame
	var err error
	// A write still in flight at cancellation can reach the helper later.
	mayHaveDispatched := true
	select {
	case result := <-written:
		mayHaveDispatched = result.bytes > 0
		err = result.err
	case <-ctx.Done():
		err = ctx.Err()
	}
	if err == nil {
		select {
		case got := <-s.responses:
			r, err = got.f, got.err
		case <-ctx.Done():
			err = ctx.Err()
		}
	}
	if err == nil && (r.Version != f.Version || r.Build != f.Build) {
		err = fmt.Errorf("helper protocol mismatch: expected version %d build %s, received version %d build %s", f.Version, f.Build, r.Version, r.Build)
	} else if err == nil && r.header != f.header {
		err = fmt.Errorf("response identity/sequence mismatch")
	}
	knownResponse := err == nil
	if !knownResponse {
		// Failed decoding or identity checks leave all response fields untrusted.
		r = frame{}
	} else if r.Error != "" {
		err = errors.New(r.Error)
	}
	requestCompleted := time.Now()
	event := Event{StepID: steptrace.StepID(ctx), Seq: f.Seq, Op: f.Op, Path: f.Path, NewPath: f.NewPath, Result: r.Result,
		Timing: &OperationTiming{StartedUnixNano: requestStarted.UnixNano(), CompletedUnixNano: requestCompleted.UnixNano(), Duration: requestCompleted.Sub(requestStarted)}}
	if f.Op == "write" || f.Op == "write_sync" || f.Op == "write_datasync" || f.Op == "append" {
		final := f.Final
		event.Final = &final
	}
	if f.Mutation != nil {
		event.Publication = &PublicationEvidence{Kind: f.Mutation.Kind, Offset: f.Mutation.Offset, Size: f.Mutation.Size, DataLength: len(f.Mutation.Data), Sync: f.Mutation.Sync}
	}
	attachOperationTrace(&event, ctx, requestStarted, requestCompleted)
	if knownResponse {
		event.Timing.Helper = r.HelperTiming
		if r.Error == "" && r.Result.Errno == 0 {
			switch f.Op {
			case "stat":
				metadata := r.Metadata
				event.Metadata = &metadata
			case "exists":
				exists := r.Exists
				event.Exists = &exists
			case "readdir", "readdir_at":
				event.Names = slices.Clone(r.Names)
			case "readdir_pages_at":
				for _, page := range r.Pages {
					event.Names = append(event.Names, page...)
				}
			}
		}
	}

	if err != nil {
		s.broken = true
		event.Error = err.Error()
		if !knownResponse {
			switch f.Op {
			case "hello", "close", "rewrite_shared_sync", "history_commit", "client_io", "probe_basic_io", "write_sync", "write_seeded_sync_open", "release_file":
				event.Unknown = mayHaveDispatched
				if event.Unknown {
					err = fmt.Errorf("%w: %w", ErrMutationUnknown, err)
				}
			case "integrity_mutation", "tree_write", "manifest_write", "pagination_write", "unlink_symlink", "publish_mutation", "write", "write_datasync", "append", "remove", "rename", "rename_replace", "truncate", "pwrite_sync", "pwrite_block_once", "pwrite_shared_sync", "truncate_sync", "mkdir", "rmdir", "probe_exclusive", "race_child", "link_exists", "link_missing", "deny_chmod", "race_rename", "race_unlink", "deny_write", "deny_rename", "deny_unlink", "masked_entries", "rename_nonempty", "rename_conflict":
				event.Unknown = true
			case "rsync_incremental":
				event.Unknown = f.Pattern == "write"
			}
		}
	}
	detail := steptrace.HelperEvent{Calls: r.Calls, Started: requestStarted.UTC(), Duration: requestCompleted.Sub(requestStarted), Offset: f.Offset, Size: f.Size, InputBytes: len(f.Data), OutputBytes: len(r.Data), Permissions: f.Permissions, XattrFlags: f.XattrFlags, ResponseKnown: knownResponse, Actor: s.spec.ActorID, Seq: event.Seq, Op: event.Op, Path: event.Path, NewPath: event.NewPath, Bytes: event.Result.Bytes, Errno: event.Result.Errno, Error: event.Error, Unknown: event.Unknown}
	switch f.Op {
	case "read", "read_direct", "read_first", "read_held", "write", "write_sync", "write_datasync":
		detail.Offset = r.Offset
	}
	if f.Mutation != nil {
		detail.Offset = f.Mutation.Offset
		detail.Size = f.Mutation.Size
		detail.InputBytes = len(f.Mutation.Data)
	}
	if f.Op == "read_direct" || f.Op == "digest_first_open" {
		id := s.identity
		detail.ReadEpoch = fmt.Sprintf("%s/%d/%s/%s", id.HostID, id.MountID, id.Source, id.Root)
		detail.ReadFinal = r.Final
	}
	steptrace.AttachEvent(ctx, detail)
	s.events = append(s.events, event)
	return r, err
}
func (s *Supervisor) Identity() Identity { return s.identity }
func (s *Supervisor) ProcessIdentity() ProcessIdentity {
	s.mu.Lock()
	defer s.mu.Unlock()
	identity := s.processIdentity
	identity.Groups = slices.Clone(identity.Groups)
	return identity
}
func (s *Supervisor) Events() []Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	events := slices.Clone(s.events)
	for i := range events {
		events[i] = cloneEvent(events[i])
	}
	return events
}
func (s *Supervisor) Retain() { s.mu.Lock(); defer s.mu.Unlock(); s.retain = true }
func (s *Supervisor) WriteFile(ctx context.Context, p string, b []byte) (OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var total OpResult
	for {
		n := min(len(b), chunkSize)
		r, err := s.exchange(ctx, frame{header: header{Op: "write"}, Path: p, Data: b[:n], Final: n == len(b)})
		total.Bytes += r.Result.Bytes
		total.Errno = r.Result.Errno
		if err != nil || total.Errno != 0 {
			return total, err
		}
		if r.Result.Bytes != int64(n) {
			s.broken = true
			return total, fmt.Errorf("unaccounted short write")
		}
		b = b[n:]
		if len(b) == 0 {
			return total, nil
		}
	}
}

// WriteFileSyncOpen writes all bytes and fsyncs the file without closing its descriptor.
// ReleaseFile must be called after the other client has observed the file.
func (s *Supervisor) WriteFileSyncOpen(ctx context.Context, p string, b []byte) (OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(b) == 0 {
		return OpResult{}, fmt.Errorf("empty sync write")
	}
	var total OpResult
	for len(b) > 0 {
		n := min(len(b), chunkSize)
		r, err := s.exchange(ctx, frame{header: header{Op: "write_sync"}, Path: p, Data: b[:n], Final: n == len(b)})
		total.Bytes += r.Result.Bytes
		total.Errno = r.Result.Errno
		if err != nil || total.Errno != 0 {
			return total, err
		}
		if r.Result.Bytes != int64(n) {
			s.broken = true
			return total, fmt.Errorf("unaccounted short sync write")
		}
		b = b[n:]
	}
	return total, nil
}

// WriteSeededSyncOpen generates a generation-1 payload on the helper, fsyncs
// it and holds the descriptor until ReleaseFile.
func (s *Supervisor) WriteSeededSyncOpen(ctx context.Context, path string, seed uint64, size int) (OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !posix.SafeRelativePath(path) || !s.spec.validSeededSize(path, int64(size)) {
		return OpResult{}, fmt.Errorf("invalid seeded write path or size")
	}
	r, err := s.exchange(ctx, frame{header: header{Op: "write_seeded_sync_open"}, Path: path, Seed: seed, Size: int64(size)})
	return r.Result, err
}

// WriteFileDataSyncOpen writes all bytes and fdatasyncs the file while
// retaining its descriptor for an explicit crash boundary.
func (s *Supervisor) WriteFileDataSyncOpen(ctx context.Context, p string, b []byte) (OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(b) == 0 {
		return OpResult{}, fmt.Errorf("empty datasync write")
	}
	var total OpResult
	for len(b) > 0 {
		n := min(len(b), chunkSize)
		r, err := s.exchange(ctx, frame{header: header{Op: "write_datasync"}, Path: p, Data: b[:n], Final: n == len(b)})
		total.Bytes += r.Result.Bytes
		total.Errno = r.Result.Errno
		if err != nil || total.Errno != 0 {
			return total, err
		}
		if r.Result.Bytes != int64(n) {
			s.broken = true
			return total, fmt.Errorf("unaccounted short datasync write")
		}
		b = b[n:]
	}
	return total, nil
}

// WriteFileOpen acknowledges every ordinary write without fsync or closing the
// descriptor. Every frame, including the last one, has Final=false. The caller
// must use AbortRetained after a confirmed client crash, never graceful Close.
func (s *Supervisor) WriteFileOpen(ctx context.Context, p string, b []byte) (OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(b) == 0 {
		return OpResult{}, fmt.Errorf("empty held write")
	}
	var total OpResult
	for len(b) > 0 {
		n := min(len(b), chunkSize)
		r, err := s.exchange(ctx, frame{header: header{Op: "write"}, Path: p, Data: b[:n], Final: false})
		total.Bytes += r.Result.Bytes
		total.Errno = r.Result.Errno
		if err != nil || total.Errno != 0 {
			return total, err
		}
		if r.Result.Bytes != int64(n) {
			s.broken = true
			return total, fmt.Errorf("unaccounted short held write")
		}
		b = b[n:]
	}
	return total, nil
}

func (s *Supervisor) ReleaseFile(ctx context.Context) (OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "release_file"}})
	return r.Result, err
}
func (s *Supervisor) PwriteBlockOnce(ctx context.Context, p string, offset int64, data []byte) (OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "pwrite_block_once"}, Path: p, Offset: offset, Data: data})
	return r.Result, err
}

func (s *Supervisor) WriteAtSync(ctx context.Context, p string, offset int64, data []byte) (OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "pwrite_sync"}, Path: p, Offset: offset, Data: data})
	return r.Result, err
}
func (s *Supervisor) WriteSharedAtSync(ctx context.Context, p string, offset int64, data []byte) (OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "pwrite_shared_sync"}, Path: p, Offset: offset, Data: data})
	return r.Result, err
}
func (s *Supervisor) TruncateSync(ctx context.Context, p string, size int64) (OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "truncate_sync"}, Path: p, Size: size})
	return r.Result, err
}
func (s *Supervisor) DigestFile(ctx context.Context, p string) (string, int64, OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "digest_file"}, Path: p})
	if err == nil && r.Result.Errno == 0 && (len(r.Digest) != 64 || r.Result.Bytes < 0 || r.Result.Bytes > 65<<20+64<<10) {
		s.broken = true
		return "", 0, r.Result, fmt.Errorf("invalid digest response")
	}
	return r.Digest, r.Result.Bytes, r.Result, err
}
func (s *Supervisor) PrepareWriterHandoff(ctx context.Context, token, digest string, size int64) error {
	return s.writerHandoff(ctx, "prepare_writer_handoff", token, digest, size)
}
func (s *Supervisor) ActivateWriterHandoff(ctx context.Context, token, digest string, size int64) error {
	return s.writerHandoff(ctx, "activate_writer_handoff", token, digest, size)
}
func (s *Supervisor) writerHandoff(ctx context.Context, op, token, digest string, size int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: op}, Target: token, Digest: digest, Size: size})
	if r.Result.Errno != 0 {
		return errors.Join(err, syscall.Errno(r.Result.Errno))
	}
	return err
}

func (s *Supervisor) DigestFirstOpen(ctx context.Context, p string) (string, int64, OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "digest_first_open"}, Path: p})
	if err == nil && r.Result.Errno == 0 && (len(r.Digest) != 64 || r.Result.Bytes < 0 || r.Result.Bytes > 65<<20+64<<10) {
		s.broken = true
		return "", 0, r.Result, fmt.Errorf("invalid digest response")
	}
	return r.Digest, r.Result.Bytes, r.Result, err
}
func (s *Supervisor) ReadAt(ctx context.Context, p string, offset int64, size int) ([]byte, OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "read_at"}, Path: p, Offset: offset, Size: int64(size)})
	if err == nil && r.Result.Errno == 0 && (len(r.Data) > size || len(r.Data) > 4096 || int64(len(r.Data)) != r.Result.Bytes) {
		s.broken = true
		return nil, r.Result, fmt.Errorf("invalid positioned read response")
	}
	return r.Data, r.Result, err
}
func (s *Supervisor) WriteIOPattern(ctx context.Context, p string, size int64, seed uint64, pattern string) (string, int64, OpResult, error) {
	if !posix.SafeRelativePath(p) || size <= 0 || size > 64<<20 {
		return "", 0, OpResult{}, fmt.Errorf("invalid io pattern request")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "io_pattern_write"}, Path: p, Size: size, Seed: seed, Pattern: pattern})
	if err == nil && r.Result.Errno == 0 && (len(r.Digest) != 64 || r.Result.Bytes != size) {
		s.broken = true
		return "", r.Result.Bytes, r.Result, fmt.Errorf("invalid io pattern response")
	}
	return r.Digest, r.Result.Bytes, r.Result, err
}
func (s *Supervisor) AppendFile(ctx context.Context, p string, b []byte) (OpResult, error) {
	if len(b) == 0 {
		return OpResult{}, fmt.Errorf("empty append")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var total OpResult
	for len(b) > 0 {
		n := min(len(b), chunkSize)
		r, err := s.exchange(ctx, frame{header: header{Op: "append"}, Path: p, Data: b[:n], Final: n == len(b)})
		total.Bytes += r.Result.Bytes
		total.Errno = r.Result.Errno
		if err != nil || total.Errno != 0 {
			return total, err
		}
		if r.Result.Bytes != int64(n) {
			s.broken = true
			return total, fmt.Errorf("unaccounted short append")
		}
		b = b[n:]
	}
	return total, nil
}
func (s *Supervisor) ReadFile(ctx context.Context, p string) ([]byte, OpResult, error) {
	return s.readFile(ctx, p, "read")
}
func (s *Supervisor) OpenReadHeld(ctx context.Context, path string) (OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "open_read_held"}, Path: path})
	return r.Result, err
}
func (s *Supervisor) ReadHeld(ctx context.Context) ([]byte, OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var data []byte
	var total OpResult
	for {
		r, err := s.exchange(ctx, frame{header: header{Op: "read_held"}})
		total.Bytes += r.Result.Bytes
		total.Errno = r.Result.Errno
		if err != nil || total.Errno != 0 {
			return data, total, err
		}
		if len(r.Data) > chunkSize || int64(len(r.Data)) != r.Result.Bytes {
			s.broken = true
			return data, total, fmt.Errorf("invalid held read response")
		}
		if len(data)+len(r.Data) > 16<<20 {
			s.broken = true
			return data, total, fmt.Errorf("held read exceeds 16 MiB limit")
		}
		data = append(data, r.Data...)
		if r.Final {
			return data, total, nil
		}
		if len(r.Data) == 0 {
			s.broken = true
			return data, total, fmt.Errorf("held read made no progress")
		}
	}
}
func (s *Supervisor) CloseReadHeld(ctx context.Context) (OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "close_read_held"}})
	return r.Result, err
}

func (s *Supervisor) OpenHeld(ctx context.Context, path string, writable bool) (OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "open_held"}, Path: path, Keep: writable})
	return r.Result, err
}

func (s *Supervisor) ReadHeldAt(ctx context.Context, offset int64, size int) ([]byte, OpResult, error) {
	if offset < 0 || size < 0 || size > chunkSize {
		return nil, OpResult{}, fmt.Errorf("invalid held read bounds")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "read_held_at"}, Offset: offset, Size: int64(size)})
	if err == nil && (len(r.Data) > size || int64(len(r.Data)) != r.Result.Bytes) {
		s.broken = true
		return nil, r.Result, fmt.Errorf("invalid held read response")
	}
	return r.Data, r.Result, err
}

func (s *Supervisor) WriteHeldAt(ctx context.Context, offset int64, data []byte) (OpResult, error) {
	if offset < 0 || len(data) == 0 || len(data) > chunkSize {
		return OpResult{}, fmt.Errorf("invalid held write bounds")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "write_held_at"}, Offset: offset, Data: data})
	if err == nil && r.Result.Errno == 0 && r.Result.Bytes != int64(len(data)) {
		s.broken = true
		return r.Result, fmt.Errorf("unaccounted short held write")
	}
	return r.Result, err
}

func (s *Supervisor) StatHeld(ctx context.Context) (FileMetadata, OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "stat_held"}})
	return r.Metadata, r.Result, err
}

func (s *Supervisor) CloseHeld(ctx context.Context) (OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "close_held"}})
	return r.Result, err
}

func (s *Supervisor) Chmod(ctx context.Context, path string, mode os.FileMode) (OpResult, error) {
	if mode&^os.FileMode(0777) != 0 {
		return OpResult{}, fmt.Errorf("invalid chmod mode")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "chmod"}, Path: path, Permissions: uint32(mode.Perm())})
	return r.Result, err
}
func (s *Supervisor) ReadFileDirect(ctx context.Context, p string) ([]byte, OpResult, error) {
	return s.readFile(ctx, p, "read_direct")
}
func (s *Supervisor) readFile(ctx context.Context, p, op string) ([]byte, OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var data []byte
	var total OpResult
	for {
		r, err := s.exchange(ctx, frame{header: header{Op: op}, Path: p})
		total.Bytes += r.Result.Bytes
		total.Errno = r.Result.Errno
		if err != nil || total.Errno != 0 {
			return data, total, err
		}
		if len(r.Data) > chunkSize || int64(len(r.Data)) != r.Result.Bytes {
			s.broken = true
			return data, total, fmt.Errorf("invalid read response")
		}
		if len(data)+len(r.Data) > 16<<20 {
			s.broken = true
			return data, total, fmt.Errorf("read exceeds 16 MiB limit")
		}
		data = append(data, r.Data...)
		if r.Final {
			return data, total, nil
		}
		if len(r.Data) == 0 {
			s.broken = true
			return data, total, io.ErrNoProgress
		}
	}
}
func (s *Supervisor) CacheStats(ctx context.Context) ([]byte, OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "cache_stats"}})
	if len(r.Data) > chunkSize || int64(len(r.Data)) != r.Result.Bytes {
		s.broken = true
		return nil, r.Result, fmt.Errorf("invalid cache stats response")
	}
	return r.Data, r.Result, err
}
func (s *Supervisor) ClearLocalCache(ctx context.Context) (cachepath.CacheClearEvidence, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "clear_local_cache"}})
	return r.CacheClear, err
}
func (s *Supervisor) Remove(ctx context.Context, p string) (OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "remove"}, Path: p})
	return r.Result, err
}
func (s *Supervisor) Exists(ctx context.Context, p string) (bool, OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "exists"}, Path: p})
	return r.Exists, r.Result, err
}
func (s *Supervisor) Stat(ctx context.Context, p string) (FileMetadata, OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "stat"}, Path: p})
	return r.Metadata, r.Result, err
}
func (s *Supervisor) Lstat(ctx context.Context, p string) (FileMetadata, OpResult, error) {
	if !posix.SafeRelativePath(p) {
		return FileMetadata{}, OpResult{}, fmt.Errorf("unsafe lstat path")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "lstat"}, Path: p})
	return r.Metadata, r.Result, err
}
func (s *Supervisor) StatFollow(ctx context.Context, p string) (FileMetadata, OpResult, error) {
	if !posix.SafeRelativePath(p) {
		return FileMetadata{}, OpResult{}, fmt.Errorf("unsafe stat-follow path")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "stat_follow"}, Path: p})
	return r.Metadata, r.Result, err
}
func (s *Supervisor) Link(ctx context.Context, oldName, newName string) (OpResult, error) {
	if !posix.SafeRelativePath(oldName) || !posix.SafeRelativePath(newName) || oldName == newName {
		return OpResult{}, fmt.Errorf("unsafe hardlink paths")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "link"}, Path: oldName, NewPath: newName})
	return r.Result, err
}
func (s *Supervisor) Symlink(ctx context.Context, target, name string) (OpResult, error) {
	if !posix.SafeRelativePath(target) || !posix.SafeRelativePath(name) {
		return OpResult{}, fmt.Errorf("unsafe symlink")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "symlink"}, Path: name, Target: target})
	return r.Result, err
}
func (s *Supervisor) Readlink(ctx context.Context, name string) (string, OpResult, error) {
	if !posix.SafeRelativePath(name) {
		return "", OpResult{}, fmt.Errorf("unsafe readlink path")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "readlink"}, Path: name})
	if err == nil && r.Result.Errno == 0 && (r.Target == "" || len(r.Target) > 4096 || !posix.SafeRelativePath(r.Target)) {
		s.broken = true
		return "", r.Result, fmt.Errorf("invalid readlink response")
	}
	return r.Target, r.Result, err
}

func validProtocolXattr(key string) bool {
	return strings.HasPrefix(key, "user.") && len(key) > len("user.") && len(key) <= 255 && !strings.ContainsRune(key, 0)
}

func (s *Supervisor) SetXattr(ctx context.Context, path, key string, value []byte, flags int) (OpResult, error) {
	if !posix.SafeRelativePath(path) || !validProtocolXattr(key) || len(value) > 64<<10 || flags < 0 || flags > 3 {
		return OpResult{}, fmt.Errorf("invalid xattr mutation")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "setxattr"}, Path: path, XattrKey: key, XattrFlags: flags, Data: value})
	return r.Result, err
}
func (s *Supervisor) GetXattr(ctx context.Context, path, key string) ([]byte, OpResult, error) {
	if !posix.SafeRelativePath(path) || !validProtocolXattr(key) {
		return nil, OpResult{}, fmt.Errorf("invalid xattr query")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "getxattr"}, Path: path, XattrKey: key})
	if err == nil && r.Result.Errno == 0 && (len(r.Data) > 64<<10 || int64(len(r.Data)) != r.Result.Bytes) {
		s.broken = true
		return nil, r.Result, fmt.Errorf("invalid xattr response")
	}
	return r.Data, r.Result, err
}
func (s *Supervisor) ListXattr(ctx context.Context, path string) ([]string, OpResult, error) {
	if !posix.SafeRelativePath(path) {
		return nil, OpResult{}, fmt.Errorf("invalid xattr path")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "listxattr"}, Path: path})
	if err == nil && r.Result.Errno == 0 {
		if len(r.Names) > 1024 || !slices.IsSorted(r.Names) {
			s.broken = true
			return nil, r.Result, fmt.Errorf("invalid xattr list response")
		}
		for _, name := range r.Names {
			if !validProtocolXattr(name) {
				s.broken = true
				return nil, r.Result, fmt.Errorf("invalid xattr name response")
			}
		}
	}
	return r.Names, r.Result, err
}
func (s *Supervisor) RemoveXattr(ctx context.Context, path, key string) (OpResult, error) {
	if !posix.SafeRelativePath(path) || !validProtocolXattr(key) {
		return OpResult{}, fmt.Errorf("invalid xattr removal")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "removexattr"}, Path: path, XattrKey: key})
	return r.Result, err
}
func (s *Supervisor) ReadDir(ctx context.Context) ([]string, OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "readdir"}})
	return r.Names, r.Result, err
}
func (s *Supervisor) BuildManifest(ctx context.Context, path string) (ManifestSummary, OpResult, error) {
	return s.buildManifest(ctx, path, "build_manifest")
}

func (s *Supervisor) BuildStableManifest(ctx context.Context, path string) (ManifestSummary, OpResult, error) {
	return s.buildManifest(ctx, path, "stable_manifest")
}

func (s *Supervisor) buildManifest(ctx context.Context, path, op string) (ManifestSummary, OpResult, error) {
	if !posix.SafeRelativePath(path) {
		return ManifestSummary{}, OpResult{}, fmt.Errorf("unsafe manifest path")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: op}, Path: path})
	if err != nil || r.Result.Errno != 0 {
		return ManifestSummary{}, r.Result, err
	}
	if r.Manifest == nil || r.Manifest.Entries < 0 || r.Manifest.Entries > 20000 || r.Manifest.Files < 0 || r.Manifest.Directories < 0 || r.Manifest.Files+r.Manifest.Directories > r.Manifest.Entries || len(r.Manifest.SHA256) != 64 || len(r.Manifest.Samples) > 32 || r.Result.Bytes != r.Manifest.Entries {
		s.broken = true
		return ManifestSummary{}, r.Result, fmt.Errorf("invalid manifest response")
	}
	seen := map[string]bool{}
	for _, sample := range r.Manifest.Samples {
		if !posix.SafeRelativePath(sample.Path) || seen[sample.Path] || sample.Inode == 0 || sample.Nlink == 0 {
			s.broken = true
			return ManifestSummary{}, r.Result, fmt.Errorf("invalid manifest sample")
		}
		seen[sample.Path] = true
	}
	return *r.Manifest, r.Result, nil
}
func (s *Supervisor) Rename(ctx context.Context, oldName, newName string) (OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "rename"}, Path: oldName, NewPath: newName})
	return r.Result, err
}
func (s *Supervisor) RenameReplace(ctx context.Context, oldName, newName string) (OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "rename_replace"}, Path: oldName, NewPath: newName})
	return r.Result, err
}
func (s *Supervisor) ProbeExclusive(ctx context.Context, path string) (OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "probe_exclusive"}, Path: path})
	return r.Result, err
}

func (s *Supervisor) Mkdir(ctx context.Context, path string) (OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "mkdir"}, Path: path})
	return r.Result, err
}
func (s *Supervisor) Rmdir(ctx context.Context, path string) (OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "rmdir"}, Path: path})
	return r.Result, err
}
func (s *Supervisor) ReadDirAt(ctx context.Context, path string) ([]string, OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "readdir_at"}, Path: path})
	return r.Names, r.Result, err
}
func (s *Supervisor) ReadDirPagesAt(ctx context.Context, path string, pageSize int) ([][]string, OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "readdir_pages_at"}, Path: path, Size: int64(pageSize)})
	return r.Pages, r.Result, err
}
func (s *Supervisor) Truncate(ctx context.Context, name string, size int64) (OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "truncate"}, Path: name, Size: size})
	return r.Result, err
}

// AbortRetained terminates this local child through its owned process handle.
// It sends no protocol request and performs no I/O on a possibly dead FUSE
// mount. SIGKILL also bypasses the helper's filesystem-touching defer cleanup.
func (s *Supervisor) AbortRetained(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return s.closeErr
	}
	namespace := filepath.Join(s.spec.Mount, s.spec.TestSubdir, ".dingofs-test", s.spec.RunID, s.spec.InstanceID)
	residual := &ResidualError{PID: s.cmd.Process.Pid, StartToken: s.startToken, Namespace: namespace, Host: s.remoteHost}
	if s.remoteHost != "" {
		return fmt.Errorf("filesystem-independent abort requires a local owned helper: %w", residual)
	}
	s.retain, s.broken, s.closed = true, true, true
	select {
	case <-s.done:
		s.closeErr = s.waitErr
		return s.closeErr
	default:
	}
	err := s.cmd.Process.Kill()
	if err != nil && !errors.Is(err, os.ErrProcessDone) {
		s.closeErr = errors.Join(err, residual)
		return s.closeErr
	}
	bounded, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	select {
	case <-s.done:
		_ = s.in.Close()
		if s.cmd.ProcessState != nil && s.cmd.ProcessState.Sys().(syscall.WaitStatus).Signal() == syscall.SIGKILL {
			return nil
		}
		s.closeErr = s.waitErr
		return s.closeErr
	case <-bounded.Done():
		s.closeErr = errors.Join(bounded.Err(), residual)
		return s.closeErr
	}
}

func (s *Supervisor) Close(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return s.closeErr
	}
	var err error
	if !s.broken {
		r, e := s.exchange(ctx, frame{header: header{Op: "close"}, Keep: s.retain})
		err = e
		if r.Result.Errno != 0 {
			err = errors.Join(err, syscall.Errno(r.Result.Errno))
		}
	} else {
		detail := ""
		if len(s.events) > 0 && s.events[len(s.events)-1].Error != "" {
			detail = ": " + s.events[len(s.events)-1].Op + ": " + s.events[len(s.events)-1].Error
		}
		err = fmt.Errorf("helper failed%s; target namespace retained", detail)
	}
	s.closed = true
	s.closeErr = errors.Join(err, s.terminate())
	return s.closeErr
}
func (s *Supervisor) terminate() error {
	namespaceRoot := ".dingofs-test"
	if s.spec.CrossHost {
		namespaceRoot = posix.CrossHostNamespaceName(s.spec.CrossHostDirectoryMode, s.spec.CrossHostFileMode)
	}
	namespace := filepath.Join(s.spec.Mount, s.spec.TestSubdir, namespaceRoot, s.spec.RunID, s.spec.InstanceID)
	_ = s.in.Close()
	select {
	case <-s.done:
		var exit *exec.ExitError
		if s.remoteHost != "" && errors.As(s.waitErr, &exit) && exit.ExitCode() == 255 {
			return errors.Join(s.waitErr, &ResidualError{PID: s.cmd.Process.Pid, StartToken: s.startToken, Namespace: namespace, Host: s.remoteHost})
		}
		return s.waitErr
	case <-time.After(2 * time.Second):
	}
	_ = s.cmd.Process.Kill()
	select {
	case <-s.done:
		if s.remoteHost != "" {
			return &ResidualError{PID: s.cmd.Process.Pid, StartToken: s.startToken, Namespace: namespace, Host: s.remoteHost}
		}
		return s.waitErr
	case <-time.After(2 * time.Second):
		return &ResidualError{PID: s.cmd.Process.Pid, StartToken: s.startToken, Namespace: namespace, Host: s.remoteHost}
	}
}

type ResidualError struct {
	PID                         int
	StartToken, Namespace, Host string
}

func (e *ResidualError) Error() string {
	return fmt.Sprintf("residual helper transport pid=%d host=%s start=%s namespace=%s; exit unconfirmed", e.PID, e.Host, e.StartToken, e.Namespace)
}

// PublishMutation returns only after the mutation, optional fsync and close.
// A lost response is an unknown mutation and must never be retried here.
func (s *Supervisor) PublishMutation(ctx context.Context, path string, mutation FileMutation) (OpResult, error) {
	if err := posix.ValidateFileMutation(mutation); err != nil {
		return OpResult{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "publish_mutation"}, Path: path, Mutation: &mutation})
	return r.Result, err
}

func (s *Supervisor) RsyncIncremental(ctx context.Context, action, phase string) (string, OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "rsync_incremental"}, Pattern: action, Target: phase})
	return string(r.Data), r.Result, err
}

func (s *Supervisor) MetadataProbe(ctx context.Context, op, path, target string, inode uint64) (OpResult, error) {
	switch op {
	case "mc_prepare", "mc_restore", "mc_unlink", "mc_rmdir", "mc_rename", "mc_alternate", "mc_create", "mc_recreate", "mc_link", "mc_revoke", "mc_set_a", "mc_set_b", "md_times", "md_move_link", "md_stat_child", "md_unlink_missing", "md_unlink_repeat", "md_truncate_negative", "md_truncate_dir", "pin_child", "race_child", "link_exists", "link_missing", "deny_chmod", "race_rename", "race_unlink", "deny_write", "deny_rename", "deny_unlink", "permission_open", "rename_nonempty", "rename_conflict":
	default:
		return OpResult{}, fmt.Errorf("unknown metadata probe %q", op)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: op}, Path: path, NewPath: target, Metadata: FileMetadata{Inode: inode}})
	return r.Result, err
}

func (s *Supervisor) NameLimit(ctx context.Context) (int64, OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "name_limit"}})
	return r.Size, r.Result, err
}

func (s *Supervisor) UnlinkSymlink(ctx context.Context, name string) (OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "unlink_symlink"}, Path: name})
	return r.Result, err
}

func (s *Supervisor) SyncInstanceDir(ctx context.Context) (OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, e := s.exchange(ctx, frame{header: header{Op: "sync_instance_dir"}})
	return r.Result, e
}

func (s *Supervisor) SyncHeld(ctx context.Context) (OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, e := s.exchange(ctx, frame{header: header{Op: "sync_held"}})
	return r.Result, e
}
func (s *Supervisor) CreateMaskedEntries(ctx context.Context) (OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "masked_entries"}, Path: "mask"})
	return r.Result, err
}

func (s *Supervisor) RunClientIO(ctx context.Context, id string, q posix.ClientIORequest, origin time.Time) (posix.ClientIOEvidence, *OperationTiming, OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	name, err := posix.ClientIOName(id, s.spec.ActorID, q)
	if err != nil {
		return posix.ClientIOEvidence{}, nil, OpResult{}, err
	}
	ctx = WithOperationTrace(ctx, id+"/"+q.Stage, q.Round+1, origin)
	before := len(s.events)
	r, err := s.exchange(ctx, frame{header: header{Op: "client_io"}, Path: name, Pattern: id, ClientIO: &q})
	if r.ClientIOResult == nil || len(s.events) != before+1 {
		return posix.ClientIOEvidence{}, nil, r.Result, errors.Join(err, errors.New("missing client I/O evidence"))
	}
	return *r.ClientIOResult, cloneEvent(s.events[before]).Timing, r.Result, err
}

func (s *Supervisor) ProbeBasicIO(ctx context.Context, id string, seed uint64) (posix.BasicIOEvidence, OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "probe_basic_io"}, Path: posix.BasicIOFile, Pattern: id, Seed: seed})
	if r.BasicIO == nil {
		return posix.BasicIOEvidence{}, r.Result, errors.Join(err, errors.New("missing basic I/O evidence"))
	}
	return *r.BasicIO, r.Result, err
}

func (s *Supervisor) ProbeOffsets(ctx context.Context) (posix.OffsetProbe, OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, e := s.exchange(ctx, frame{header: header{Op: "probe_offsets"}, Path: "offsets"})
	if r.OffsetProbe == nil {
		return posix.OffsetProbe{}, r.Result, errors.Join(e, errors.New("missing offset evidence"))
	}
	return *r.OffsetProbe, r.Result, e
}
func (s *Supervisor) ChangePublication(ctx context.Context, change posix.PublicationChange, data []byte) (uint64, OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, e := s.exchange(ctx, frame{header: header{Op: "change_publication"}, PublicationChange: &change, Data: data})
	return r.Metadata.Inode, r.Result, e
}
func (s *Supervisor) AcceptPublication(ctx context.Context, change posix.PublicationChange) (OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, e := s.exchange(ctx, frame{header: header{Op: "accept_publication"}, PublicationChange: &change})
	return r.Result, e
}

// IntegrityMutation coordinates two peers in the dedicated fault namespace.
func (s *Supervisor) IntegrityMutation(ctx context.Context, action string, x, y, t uint64) (OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "integrity_mutation"}, Path: action, IntegrityInodes: &[3]uint64{x, y, t}})
	return r.Result, err
}

func (s *Supervisor) RewriteSharedSync(ctx context.Context, inode uint64, data []byte) (OpResult, error) {
	if inode == 0 || len(data) != 2048 {
		return OpResult{}, fmt.Errorf("invalid shared rewrite")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "rewrite_shared_sync"}, Path: "payload", Metadata: FileMetadata{Inode: inode}, Data: data})
	return r.Result, err
}
