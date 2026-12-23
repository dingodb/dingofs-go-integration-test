package external

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"time"

	"dingofs-test/internal/report"
)

type State struct {
	Environment                          string
	ExecutionState                       string
	SharedPending                        string `json:",omitempty"`
	Pending                              string
	PendingCase, OwnerRunID, ExecutionID string `json:",omitempty"`
	Records                              int
	Unresolved                           []Issue
}
type Issue struct {
	Directory string
	Execution execution
}

func (p Plan) client(run string) *client {
	return &client{root: p.root, env: p.env, scenario: p.Case, run: run}
}
func (c *client) sharedMarker() string { return filepath.Join(c.root, c.env.Chaos.Lock+".pending") }
func (c *client) marker() string {
	if c.env.Chaos.Runtime != "" {
		return filepath.Join(c.env.Chaos.Runtime, filepath.Base(c.sharedMarker()))
	}
	return c.sharedMarker()
}

func (c *client) list(ctx context.Context) ([]execution, error) {
	r, err := c.call(ctx, "list-executions")
	if err != nil {
		return nil, err
	}
	if r.Status != "ok" || r.Count == nil || *r.Count != len(r.Executions) || r.Executions == nil {
		return nil, fmt.Errorf("incomplete execution list for %s", c.env.executionState())
	}
	return r.Executions, nil
}

// Only consult persisted state. Unlike check-executions this never archives
// an expired execution, contacts its target, or changes its lease.
func Status(ctx context.Context, path, root string) (State, error) {
	e, err := load(path)
	if err != nil {
		return State{}, err
	}
	tool, err := verifiedTool(ctx, e, root)
	if err != nil {
		return State{}, err
	}
	return tool.status(ctx)
}
func (c *client) status(ctx context.Context) (State, error) {
	s := State{Environment: c.env.ID, ExecutionState: c.env.executionState()}
	if c.marker() != c.sharedMarker() {
		if _, err := os.Lstat(c.sharedMarker()); err == nil {
			s.SharedPending = c.sharedMarker()
		} else if !os.IsNotExist(err) {
			return s, err
		}
	}
	data, err := os.ReadFile(c.marker())
	if err == nil {
		s.Pending = strings.TrimSpace(string(data))
		if !filepath.IsAbs(s.Pending) {
			return s, fmt.Errorf("invalid pending marker")
		}
		s.OwnerRunID = filepath.Base(s.Pending)
		if raw, readErr := os.ReadFile(filepath.Join(s.Pending, "fault.json")); readErr == nil {
			var j journal
			if json.Unmarshal(raw, &j) == nil && j.OwnerRunID == s.OwnerRunID && j.Plan.Environment == c.env.ID {
				s.PendingCase = j.Plan.ID
				s.ExecutionID = j.ExecutionID
			}
		}
	} else if !os.IsNotExist(err) {
		return s, err
	}
	paths, err := c.statePaths()
	if err != nil {
		return s, err
	}
	for _, path := range paths {
		probe := *c
		probe.env.Chaos.Runtime = ""
		probe.env.Chaos.State = path
		entries, err := probe.list(ctx)
		if err != nil {
			return s, err
		}
		s.Records += len(entries)
		for _, item := range entries {
			if item.ID == "" || item.Status != "recovered" || item.Observed != "recovered" && item.Observed != "inactive" {
				s.Unresolved = append(s.Unresolved, Issue{path, item})
			}
		}
	}
	return s, nil
}

func (c *client) idle(ctx context.Context) error {
	s, err := c.status(ctx)
	if err != nil {
		return err
	}
	if s.SharedPending != "" {
		return fmt.Errorf("unverified earlier fault run, inspect %s", s.SharedPending)
	}
	if s.Pending != "" || len(s.Unresolved) > 0 {
		return fmt.Errorf("pending journal %q, %d unresolved executions, inspect fault status", s.Pending, len(s.Unresolved))
	}
	return nil
}

// Recover accepts only the journal named by this cluster's marker. The saved
// plan is evidence, never the source of the command or the target.
func (p Plan) Recover(ctx context.Context, run string, allow, high bool) error {
	if run == "" || p.root == "" || !allow || p.HighRisk && !high {
		return fmt.Errorf("missing run ID or fault recovery authorization")
	}
	c := p.client(run)
	lock, err := c.lock()
	if err != nil {
		return err
	}
	defer lock.Close()
	stop, err := openControl(ctx, []Plan{p}, true)
	if err != nil {
		return err
	}
	defer stop()
	return c.resume(ctx, p)
}

func (c *client) resume(ctx context.Context, p Plan) error {
	raw, err := os.ReadFile(c.marker())
	if err != nil {
		return err
	}
	dir := strings.TrimSuffix(string(raw), "\n")
	if !filepath.IsAbs(dir) || filepath.Clean(dir) != dir || filepath.Base(dir) != c.run {
		return fmt.Errorf("pending directory does not match run ID")
	}
	raw, err = os.ReadFile(filepath.Join(dir, "fault.json"))
	if err != nil {
		return err
	}
	var j journal
	if err = json.Unmarshal(raw, &j); err != nil {
		return err
	}
	saved := j.Plan
	if !reflect.DeepEqual(saved.Workflow, p.Workflow) {
		return fmt.Errorf("workflow engine or bindings changed")
	}
	if j.OwnerRunID != c.run || saved.ID != p.ID || saved.Filesystem != p.Filesystem || saved.S3Endpoint != p.S3Endpoint || saved.S3Bucket != p.S3Bucket || saved.Environment != p.Environment || saved.State != p.State || saved.Scene != p.Scene || saved.Plan != p.Plan || saved.Revision != p.Revision || saved.ContractDigest != p.ContractDigest || saved.PlanSHA256 != p.PlanSHA256 {
		return fmt.Errorf("pending journal does not match selected fault plan")
	}
	if p.Reference == nil && p.rolling() {
		// One-shot rolling commands have no lifecycle execution to replay.
		if !j.rollingReleased() {
			return fmt.Errorf("MDS rolling recovery or client cleanup unverified, retaining pending marker for %s", dir)
		}
		status, err := c.status(ctx)
		if err != nil {
			return err
		}
		if len(status.Unresolved) != 0 || status.OwnerRunID != c.run || status.SharedPending != "" {
			return fmt.Errorf("rolling recovery unverified")
		}
		if err = c.env.checkMetadataRoles(ctx); err != nil {
			return err
		}
		return os.Remove(c.marker())
	}
	items, err := c.list(ctx)
	if err != nil {
		return err
	}
	if p.Workflow != nil {
		j.dir = dir
		return c.resumeWorkflow(ctx, p, &j, items)
	}
	if p.Reference != nil {
		if err = c.recoverReference(ctx, p, items); err != nil {
			return err
		}
		if !j.ReferenceReleased {
			return fmt.Errorf("reference client cleanup unverified, retaining pending marker for %s", dir)
		}
		status, err := c.status(ctx)
		if err != nil {
			return err
		}
		if len(status.Unresolved) > 0 || status.OwnerRunID != c.run {
			return fmt.Errorf("reference recovery unverified")
		}
		return os.Remove(c.marker())
	}
	var matches []execution
	for _, item := range items {
		if c.owns(item) {
			matches = append(matches, item)
		}
	}
	if len(matches) != 1 || j.ExecutionID != "" && matches[0].ID != j.ExecutionID {
		return fmt.Errorf("cannot establish unique execution ownership for %s", c.run)
	}
	c.id = matches[0].ID
	if err = c.recover(ctx); err != nil {
		return err
	}
	j.Plan = p
	if err = j.waitCache(ctx, false); err != nil {
		return err
	}
	released := false
	for _, ev := range j.Events {
		if ev.Phase == "cleanup" && ev.Action == "result" {
			released = ev.Error == ""
		}
	}
	evidence := struct {
		At                      time.Time
		OwnerRunID, ExecutionID string
		ClientsReleased         bool
	}{time.Now().UTC(), c.run, c.id, released}
	raw, err = json.MarshalIndent(evidence, "", "  ")
	if err != nil {
		return err
	}
	if err = report.AtomicWrite(dir, "recovery.json", raw); err != nil {
		return err
	}
	if !released {
		return fmt.Errorf("fault recovered, client cleanup unverified, retaining pending marker for %s", dir)
	}
	return os.Remove(c.marker())
}

// A subsequent intent invalidates any earlier completion for that phase.
func (j *journal) rollingReleased() bool {
	recovered, released := false, false
	for _, e := range j.Events {
		switch e.Phase {
		case "inject":
			recovered, released = false, false
		case "recover":
			recovered, released = e.Action == "result" && e.Error == "", false
		case "cleanup":
			released = recovered && e.Action == "result" && e.Error == ""
		}
	}
	return recovered && released
}
