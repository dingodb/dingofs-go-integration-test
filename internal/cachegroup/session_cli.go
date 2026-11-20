package cachegroup

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"syscall"
	"time"
)

func cacheCLI(ctx context.Context, binary string, args []string) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, args...)
	out := &boundedOutput{limit: 1 << 20}
	cmd.Stdout = out
	cmd.Stderr = out
	cmd.WaitDelay = time.Second
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	if e := cmd.Run(); e != nil {
		return fmt.Errorf("cache member command failed: %w", e)
	}
	if out.overflow {
		return fmt.Errorf("cache member response exceeds limit")
	}
	var r struct {
		Error *struct {
			Code *int `json:"code"`
		} `json:"error"`
	}
	if e := json.Unmarshal(out.b.Bytes(), &r); e != nil || r.Error == nil || r.Error.Code == nil || *r.Error.Code != 0 {
		return fmt.Errorf("cache member command did not report success")
	}
	return nil
}
