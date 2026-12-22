// Package preparation coordinates an explicitly inventoried existing environment.
// Adapters own deployment-specific ordering; the framework verifies their evidence.
package preparation

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

type Component struct {
	Host          string `yaml:"host,omitempty" json:"host,omitempty"`
	Binary        string `yaml:"binary,omitempty" json:"binary,omitempty"`
	Mount         string `yaml:"mount,omitempty" json:"mount,omitempty"`
	ID            string `yaml:"id" json:"id"`
	Kind          string `yaml:"kind" json:"kind"`
	TargetVersion string `yaml:"target_version" json:"target_version"`
	ClientState   string `yaml:"client_state,omitempty" json:"client_state,omitempty"`
}
type Spec struct {
	Server     *ServerBinding `yaml:"-" json:"server,omitempty"`
	ClusterID  string         `yaml:"cluster_id" json:"cluster_id"`
	Adapter    []string       `yaml:"adapter" json:"adapter"`
	Timeout    string         `yaml:"timeout,omitempty" json:"timeout,omitempty"`
	Components []Component    `yaml:"components" json:"components"`
}
type Request struct {
	Version    int         `json:"version"`
	Action     string      `json:"action"`
	ClusterID  string      `json:"cluster_id"`
	Components []Component `json:"components"`
}
type ComponentState struct {
	Host      string `json:"host,omitempty"`
	Binary    string `json:"binary,omitempty"`
	Mount     string `json:"mount,omitempty"`
	ID        string `json:"id"`
	Version   string `json:"version"`
	Healthy   bool   `json:"healthy"`
	State     string `json:"state,omitempty"`
	RuntimeID string `json:"runtime_id,omitempty"`
}
type Observation struct {
	Version    int              `json:"version"`
	ClusterID  string           `json:"cluster_id"`
	Components []ComponentState `json:"components"`
}
type Step struct {
	Action    string        `json:"action"`
	StartedAt time.Time     `json:"started_at"`
	Duration  time.Duration `json:"duration"`
	Error     string        `json:"error,omitempty"`
	Stderr    string        `json:"stderr,omitempty"`
}
type Evidence struct {
	Policy string       `json:"policy"`
	Status string       `json:"status"`
	Spec   Spec         `json:"spec"`
	Before *Observation `json:"before,omitempty"`
	After  *Observation `json:"after,omitempty"`
	Steps  []Step       `json:"steps"`
	Errors []string     `json:"errors,omitempty"`
}

func (s Spec) duration() time.Duration {
	if s.Timeout == "" {
		return 10 * time.Minute
	}
	d, _ := time.ParseDuration(s.Timeout)
	return d
}
func (s Spec) Validate() error {
	if strings.TrimSpace(s.ClusterID) == "" || len(s.Adapter) == 0 || !filepath.IsAbs(s.Adapter[0]) || len(s.Components) == 0 {
		return fmt.Errorf("preparation requires cluster_id, absolute adapter executable and explicit components")
	}
	if s.duration() <= 0 || s.duration() > time.Hour {
		return fmt.Errorf("preparation timeout must be positive and at most 1h")
	}
	seen := map[string]bool{}
	for _, c := range s.Components {
		if strings.TrimSpace(c.ID) == "" || seen[c.ID] || strings.TrimSpace(c.TargetVersion) == "" {
			return fmt.Errorf("component requires unique id and exact target_version: %q", c.ID)
		}
		seen[c.ID] = true
		if c.Kind != "server" && c.Kind != "cache" && c.Kind != "client" {
			return fmt.Errorf("invalid component kind %q", c.Kind)
		}
		if c.Kind == "client" {
			if c.ClientState == "prepared" && (!filepath.IsAbs(c.Binary) || filepath.Clean(c.Binary) != c.Binary) || c.ClientState == "running" && (!filepath.IsAbs(c.Mount) || filepath.Clean(c.Mount) != c.Mount) {
				return fmt.Errorf("client %s requires absolute binary (prepared) or mount (running)", c.ID)
			}
			if c.ClientState != "running" && c.ClientState != "prepared" {
				return fmt.Errorf("client %s requires running or prepared client_state", c.ID)
			}
		} else if c.ClientState != "" {
			return fmt.Errorf("client_state only applies to clients")
		}
	}
	return nil
}
func verify(s Spec, o *Observation, target bool) error {
	if o == nil || o.Version != 1 || o.ClusterID != s.ClusterID {
		return fmt.Errorf("adapter protocol or cluster identity mismatch")
	}
	states := map[string]ComponentState{}
	for _, c := range o.Components {
		if _, ok := states[c.ID]; ok {
			return fmt.Errorf("duplicate observed component %s", c.ID)
		}
		states[c.ID] = c
	}
	if len(states) != len(s.Components) {
		return fmt.Errorf("observed component inventory differs from requested inventory")
	}
	for _, c := range s.Components {
		actual, ok := states[c.ID]
		if !ok || !actual.Healthy || strings.TrimSpace(actual.Version) == "" {
			return fmt.Errorf("component %s missing, unhealthy or without version", c.ID)
		}
		if s.Server != nil && actual.Host != c.Host {
			return fmt.Errorf("server %s endpoint mismatch", c.ID)
		}
		if target && actual.Version != c.TargetVersion {
			return fmt.Errorf("component %s version %q, want %q", c.ID, actual.Version, c.TargetVersion)
		}
		if c.Kind == "client" && (actual.Host != c.Host || actual.Binary != c.Binary || actual.Mount != c.Mount) {
			return fmt.Errorf("component %s client location mismatch", c.ID)
		}
		if c.Kind == "client" && (actual.State != c.ClientState || c.ClientState == "running" && actual.RuntimeID == "") {
			return fmt.Errorf("component %s client runtime state not proven", c.ID)
		}
	}
	return nil
}

// Execute never upgrades unless upgrade is explicitly true. A failed upgrade
// still gets a bounded observation attempt; cancellation never starts more work.
func Execute(ctx context.Context, s Spec, upgrade bool) (Evidence, error) {
	return execute(ctx, s, upgrade, false)
}

// Preview never mutates. A proposed upgrade may start from an older version.
func Preview(ctx context.Context, s Spec, upgrade bool) (Evidence, error) {
	return execute(ctx, s, false, upgrade)
}

func execute(ctx context.Context, s Spec, upgrade, previewUpgrade bool) (e Evidence, err error) {
	e = Evidence{Policy: "keep", Status: "ERROR", Spec: s}
	if upgrade {
		e.Policy = "upgrade"
	} else if s.Server != nil {
		e.Policy = "verify-exact"
		if previewUpgrade {
			e.Policy = "preview-upgrade"
		}
	}
	defer func() {
		if err != nil {
			e.Errors = append(e.Errors, err.Error())
		} else {
			e.Status = "READY"
		}
	}()
	if err = s.Validate(); err != nil {
		return
	}
	var step Step
	e.Before, step, err = invoke(ctx, s, "inspect")
	e.Steps = append(e.Steps, step)
	if err != nil {
		return
	}
	if err = verify(s, e.Before, s.Server != nil && !upgrade && !previewUpgrade); err != nil {
		return
	}
	if !upgrade {
		return
	}
	if s.Server != nil && verify(s, e.Before, true) == nil {
		e.Policy = "already-current"
		return
	}
	_, step, err = invoke(ctx, s, "upgrade")
	e.Steps = append(e.Steps, step)
	upgradeErr := err
	if ctx.Err() != nil {
		err = errors.Join(upgradeErr, ctx.Err())
		return
	}
	e.After, step, err = invoke(ctx, s, "inspect")
	e.Steps = append(e.Steps, step)
	err = errors.Join(upgradeErr, err)
	if err != nil {
		return
	}
	if err = verify(s, e.After, true); err != nil {
		return
	}
	before := map[string]ComponentState{}
	for _, c := range e.Before.Components {
		before[c.ID] = c
	}
	for _, c := range e.After.Components {
		old := before[c.ID]
		if c.State == "running" && old.Version != c.Version && old.RuntimeID == c.RuntimeID {
			err = fmt.Errorf("client %s version changed without a new runtime identity", c.ID)
			return
		}
	}
	return
}

type boundedBuffer struct {
	bytes.Buffer
	overflow bool
}

func (b *boundedBuffer) Write(p []byte) (int, error) {
	n := len(p)
	remaining := (1 << 20) - b.Len()
	if len(p) > remaining {
		b.overflow = true
		p = p[:remaining]
	}
	b.Buffer.Write(p)
	return n, nil
}
func invoke(ctx context.Context, s Spec, action string) (*Observation, Step, error) {
	step := Step{Action: action, StartedAt: time.Now()}
	finish := func(o *Observation, err error) (*Observation, Step, error) {
		step.Duration = time.Since(step.StartedAt)
		if err != nil {
			step.Error = err.Error()
		}
		return o, step, err
	}
	payload, err := json.Marshal(Request{Version: 1, Action: action, ClusterID: s.ClusterID, Components: s.Components})
	if err != nil {
		return finish(nil, err)
	}
	if len(payload) > 1<<20 {
		return finish(nil, fmt.Errorf("adapter request exceeds 1 MiB"))
	}
	ctx, cancel := context.WithTimeout(ctx, s.duration())
	defer cancel()
	cmd := exec.CommandContext(ctx, s.Adapter[0], s.Adapter[1:]...)
	cmd.Stdin = bytes.NewReader(payload)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM) }
	// Allow a cooperative adapter to reap its separately grouped commands.
	cmd.WaitDelay = 2 * time.Second
	var stdout, stderr boundedBuffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err = cmd.Run()
	// WaitDelay only closes inherited pipes when the leader exits first. Always
	// terminate remaining members of our process group before observing state.
	if cmd.Process != nil {
		if cleanupErr := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL); cleanupErr != nil && cleanupErr != syscall.ESRCH {
			err = errors.Join(err, fmt.Errorf("adapter process group cleanup: %w", cleanupErr))
		}
	}
	step.Stderr = stderr.String()
	if err != nil {
		return finish(nil, fmt.Errorf("adapter %s: %w", action, errors.Join(err, ctx.Err())))
	}
	if stdout.overflow || stderr.overflow {
		return finish(nil, fmt.Errorf("adapter output exceeds 1 MiB"))
	}
	var o Observation
	decoder := json.NewDecoder(&stdout)
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&o); err != nil {
		return finish(nil, fmt.Errorf("adapter %s JSON: %w", action, err))
	}
	var extra any
	if err = decoder.Decode(&extra); err != io.EOF {
		return finish(nil, fmt.Errorf("adapter must return exactly one JSON document"))
	}
	return finish(&o, nil)
}
