package control

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
)

type Family string

const (
	FamilyQuota   Family = "quota"
	FamilyDirStat Family = "dirstats"
	FamilyWarmup  Family = "warmup"
	FamilyTrash   Family = "trash"
	maxOutput            = 64 << 10
)

type Config struct {
	DingoBinary, Filesystem, MDS, OutputDir, SessionID, Namespace string
	Timeout                                                       time.Duration
}
type Evidence struct {
	At       time.Time     `json:"at"`
	Family   Family        `json:"family"`
	Args     []string      `json:"args"`
	Stdout   []byte        `json:"stdout,omitempty"`
	Stderr   []byte        `json:"stderr,omitempty"`
	ExitCode int           `json:"exit_code"`
	Duration time.Duration `json:"duration"`
}
type Controller struct {
	mu      sync.Mutex
	config  Config
	journal []Evidence
}

func New(c Config) (*Controller, error) {
	info, err := os.Stat(c.DingoBinary)
	if err != nil || !filepath.IsAbs(c.DingoBinary) || !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 || c.Filesystem == "" || c.MDS == "" || !filepath.IsAbs(c.OutputDir) || c.SessionID == "" || c.Timeout <= 0 {
		return nil, fmt.Errorf("invalid control configuration: %v", err)
	}
	return &Controller{config: c}, nil
}

type limitedBuffer struct {
	buffer   bytes.Buffer
	overflow bool
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	n := len(p)
	room := maxOutput - b.buffer.Len()
	if room > 0 {
		_, _ = b.buffer.Write(p[:min(room, len(p))])
	}
	if n > room {
		b.overflow = true
	}
	return n, nil
}
func (b *limitedBuffer) Bytes() []byte { return b.buffer.Bytes() }

func validFamily(f Family) bool {
	return f == FamilyDirStat
}
func (c *Controller) execute(ctx context.Context, family Family, args ...string) (Evidence, error) {
	if !validFamily(family) {
		return Evidence{}, fmt.Errorf("unsupported control family")
	}
	for _, arg := range args {
		if arg == "" || bytes.IndexByte([]byte(arg), 0) >= 0 {
			return Evidence{}, fmt.Errorf("invalid control argument")
		}
	}
	bounded, cancel := context.WithTimeout(ctx, c.config.Timeout)
	defer cancel()
	argv := append([]string{"fs", string(family)}, args...)
	argv = append(argv, "--fsname", c.config.Filesystem, "--mdsaddr", c.config.MDS, "--format", "json")
	cmd := exec.CommandContext(bounded, c.config.DingoBinary, argv...)
	var stdout, stderr limitedBuffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	start := time.Now()
	runErr := cmd.Run()
	evidence := Evidence{At: start.UTC(), Family: family, Args: append([]string(nil), argv...), Stdout: stdout.Bytes(), Stderr: stderr.Bytes(), Duration: time.Since(start)}
	if cmd.ProcessState != nil {
		evidence.ExitCode = cmd.ProcessState.ExitCode()
	} else {
		evidence.ExitCode = -1
	}
	journalErr := c.appendEvidence(evidence)
	if stdout.overflow || stderr.overflow {
		return evidence, fmt.Errorf("control output exceeds %d bytes", maxOutput)
	}
	if bounded.Err() != nil {
		return evidence, bounded.Err()
	}
	if runErr != nil {
		return evidence, fmt.Errorf("control command failed: %w", runErr)
	}
	return evidence, journalErr
}
func (c *Controller) appendEvidence(e Evidence) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.journal = append(c.journal, e)
	data, err := json.MarshalIndent(c.journal, "", "  ")
	if err != nil {
		return err
	}
	path := filepath.Join(c.config.OutputDir, c.config.SessionID+"-control.json")
	tmp, err := os.CreateTemp(c.config.OutputDir, ".control-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if err = tmp.Chmod(0600); err == nil {
		_, err = tmp.Write(data)
	}
	if err == nil {
		err = tmp.Sync()
	}
	err2 := tmp.Close()
	if err == nil {
		err = err2
	}
	if err == nil {
		err = os.Rename(name, path)
	}
	return err
}
