package regression

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"dingofs-test/internal/envlock"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
)

const WorkerFlag = "--internal-regression"

// No host inventory, shell command or SSH credentials are sent to a worker.
type work struct {
	CTOMode                                                                   string
	Root, Directory, Config, Environment, Suite, Profile, ID, Cluster, Binary string
	AttemptKind                                                               string
	Batch, Batches                                                            int
	Fault, Control, DiskFixture, Strict                                       bool
	LockWait                                                                  string
	Tasks                                                                     []runner.TaskRef
	Files                                                                     map[string][]byte
}
type response struct {
	Report report.Report
	Error  string
}

// Nested manifests share the same configs tree as the top-level runs.
// Preserve the original boundary for standalone manifests.
func runRoot(source string) string {
	for dir := filepath.Dir(source); ; dir = filepath.Dir(dir) {
		parent := filepath.Dir(dir)
		if filepath.Base(dir) == "runs" && filepath.Base(parent) == "configs" {
			return dir
		}
		if parent == dir {
			return filepath.Dir(source)
		}
	}
}

func (s *State) payload(b Batch, o runner.Options, dir string) (work, error) {
	w := work{
		CTOMode: o.CTOMode, Root: b.target.Root, Directory: dir, Suite: b.Suite, Profile: b.Profile,
		ID: s.ID, Cluster: s.Plan.EnvironmentID, Binary: s.Binary,
		Batch: o.Batch, Batches: o.Batches, AttemptKind: o.AttemptKind,
		DiskFixture: o.AllowDiskFixture, Fault: o.AllowProcessFault, Control: o.AllowFilesystemControl, Strict: o.StrictCoverage,
		LockWait: s.Plan.lock.WaitTimeout, Tasks: o.ResumeTasks, Files: map[string][]byte{},
	}
	source := s.Plan.RunFile
	if s.Plan.Release != nil {
		source = s.Plan.Release.Source
	}
	base := filepath.Dir(runRoot(source))
	if b.target.snapshot != nil {
		w.Environment = "environments/worker.yaml"
		w.Files[w.Environment] = b.target.snapshot
	}
	for _, src := range b.sources {
		rel, err := filepath.Rel(base, src.Path)
		if err != nil || !filepath.IsLocal(rel) || filepath.Ext(rel) != ".yaml" || src.Path == s.Plan.Environment {
			return w, fmt.Errorf("unsupported worker input %q", src.Path)
		}
		raw, err := src.PortableYAML()
		if err != nil {
			return w, err
		}
		if _, exists := w.Files[rel]; exists && rel == w.Environment {
			return w, fmt.Errorf("conflicting worker input %q", rel)
		}
		w.Files[rel] = raw
		if src.Path == b.Config {
			w.Config = rel
		}
		if src.Path == b.target.Environment {
			w.Environment = rel
		}
	}
	if w.Environment == "" || w.Config == "" {
		return w, errors.New("worker inputs missing")
	}
	return w, nil
}

func (e *engine) remote(ctx context.Context, b Batch, a *Attempt, o runner.Options) error {
	s := e.state
	name := "regression-" + runner.ID()
	a.Remote = filepath.Join(b.target.Root, name)
	w, err := s.payload(b, o, name)
	if err != nil {
		return err
	}
	input, err := json.Marshal(w)
	if err != nil {
		return err
	}
	a.LockOwner = name
	a.Path = filepath.Join(e.db.dir, name+".json")
	if err = e.db.write(s); err != nil {
		return err
	}
	// Helper delivery cannot start a test and does not hold the environment.
	cmd, err := executor.RemoteCommand(ctx, b.target.endpoint, WorkerFlag)
	if err != nil {
		a.Path = ""
		a.Remote = ""
		a.finish(report.Blocked, "prepare remote helper: "+transportReason(err.Error()))
		for i := range a.Results {
			a.Results[i].Retry = startupFailure(report.CaseResult{Status: report.Blocked, Errors: []string{"group preparation failed: " + err.Error()}})
		}
		return nil
	}
	owner := envlock.Owner{RunID: name, Task: o.TaskID, Action: "regression-worker", Output: a.Remote}
	lease, err := envlock.Acquire(ctx, s.Plan.lock, owner, nil)
	if err != nil {
		a.Path = ""
		a.Remote = ""
		a.finish(report.Blocked, err.Error())
		return nil
	}
	ctx, stopGuard := lease.Guard(ctx)
	defer stopGuard()
	safe := false
	defer func() {
		if lease.State.Held {
			_ = lease.Close(false, "worker interrupted "+a.Remote)
		}
	}()
	// A broken stream after dispatch is ambiguous. Never replay it or release
	// the controller lock as ready without the worker's final lock evidence.
	wait, _ := time.ParseDuration(s.Plan.lock.WaitTimeout)
	workerCtx, cancel := context.WithTimeout(ctx, b.Timeout+wait+15*time.Minute)
	defer cancel()
	proc := exec.CommandContext(workerCtx, cmd.Path, cmd.Args[1:]...)
	proc.Env = cmd.Env
	proc.Stdin = bytes.NewReader(input)
	proc.WaitDelay = 5 * time.Second
	var output response
	raw, err := proc.Output()
	if err != nil || json.Unmarshal(raw, &output) != nil ||
		output.Report.ExecutionID != s.ID || output.Report.Batch != a.Batch ||
		!validID.MatchString(output.Report.RunID) || output.Report.RunnerSHA256 != s.Binary ||
		output.Report.FinishedAt.IsZero() {
		a.Cleanup = "unverified"
		a.RunID = name
		a.Path = ""
		reason := "worker final report unavailable; verify " + a.Remote
		if workerCtx.Err() != nil {
			reason += ": " + workerCtx.Err().Error()
		} else if err != nil {
			reason += ": " + err.Error()
			var failed *exec.ExitError
			if errors.As(err, &failed) {
				reason += " " + transportReason(string(failed.Stderr))
			}
		}
		a.finish(report.Error, reason)
	} else {
		r := output.Report
		safe = reusable(r, s.Plan.EnvironmentID)
		var runErr error
		if output.Error != "" {
			runErr = errors.New(output.Error)
		}
		// Persist the same controller-side release declaration that local
		// children receive. No context file needs to be sent to the worker.
		r.Context = s.Plan.annotations
		data, marshalErr := json.Marshal(r)
		if marshalErr != nil {
			return marshalErr
		}
		if err = report.AtomicWrite(e.db.dir, filepath.Base(a.Path), data); err != nil {
			return err
		}
		s.record(a, r, runErr)
		if !safe {
			a.Cleanup = "unverified"
		}
	}
	if err = lease.Close(safe, "worker release unverified, inspect "+a.Remote); err != nil {
		a.Cleanup = "unverified"
		a.Problem = "controller lock release failed: " + err.Error()
		return err
	}
	return nil
}

// Serve runs in a dedicated helper process on the host owning local processes
// or disk fixtures. Its working directory and lock are independent of SSH cwd.
func Serve(ctx context.Context, in io.Reader, out io.Writer) error {
	var w work
	if err := json.NewDecoder(io.LimitReader(in, 8<<20)).Decode(&w); err != nil {
		return err
	}
	if !rootPattern.MatchString(w.Root) || filepath.Clean(w.Root) != w.Root || !validID.MatchString(w.ID) || !strings.HasPrefix(w.Directory, "regression-") || !validID.MatchString(strings.TrimPrefix(w.Directory, "regression-")) || w.Files[w.Environment] == nil || w.Files[w.Config] == nil {
		return errors.New("invalid worker request")
	}
	helper, err := os.Executable()
	if err != nil {
		return err
	}
	if h, err := hashFile(helper); err != nil || h != w.Binary {
		return errors.New("worker binary mismatch")
	}
	dir := filepath.Join(w.Root, w.Directory)
	if err = os.Mkdir(dir, 0700); err != nil {
		return err
	}
	if err = os.Chdir(dir); err != nil {
		return err
	}
	for name, data := range w.Files {
		if !filepath.IsLocal(name) || filepath.Clean(name) != name || filepath.Ext(name) != ".yaml" {
			return errors.New("invalid worker file")
		}
		if err = os.MkdirAll(filepath.Dir(name), 0700); err != nil {
			return err
		}
		if err = os.WriteFile(name, data, 0600); err != nil {
			return err
		}
	}
	inv, err := readInventory(w.Environment)
	if err != nil || inv.ID != w.Cluster || len(inv.Hosts) > 0 || inv.Lock != nil {
		return errors.New("worker requires a node-local inventory")
	}

	wait, err := time.ParseDuration(w.LockWait)
	if err != nil {
		return err
	}
	o := runner.Options{WorkerGuardDir: filepath.Join(w.Root, "environment-locks"),
		CTOMode: w.CTOMode, ConfigPath: w.Config, EnvironmentPath: w.Environment, SuiteName: w.Suite, EnvironmentProfile: w.Profile,
		ExecutionID: w.ID, Batch: w.Batch, Batches: w.Batches, AttemptKind: w.AttemptKind,
		AllowDiskFixture: w.DiskFixture, AllowProcessFault: w.Fault, AllowFilesystemControl: w.Control, StrictCoverage: w.Strict,
		LockWaitSet: true, LockWait: wait, KeepReport: true, RequireSuite: true, HelperPath: helper, DryRun: true,
	}
	p, err := runner.Plan(ctx, o)
	if err != nil {
		return err
	}
	if p.UsesDiskFixture && !w.DiskFixture {
		return errors.New("disk fixture requires authorization")
	}
	o.ExpectedDigest = p.SelectionDigest
	o.ResumeTasks = w.Tasks
	o.DryRun = false
	r, err := runner.Run(ctx, o)
	result := response{Report: r}
	if err != nil {
		result.Error = err.Error()
	}
	return json.NewEncoder(out).Encode(result)
}

// Only retain fixed diagnoses from transport stderr. Raw SSH banners and
// remote stderr may contain credentials or other sensitive deployment data.
func transportReason(stderr string) string {
	stderr = strings.ToLower(stderr)
	for _, text := range []string{
		"context deadline exceeded", "temporary failure", "i/o timeout",
		"connection refused", "connection timed out", "connection reset", "no route to host",
		"permission denied", "host key verification failed", "broken pipe",
		"could not resolve hostname", "no space left on device",
	} {
		if strings.Contains(stderr, text) {
			return text
		}
	}
	return "remote command failed"
}
