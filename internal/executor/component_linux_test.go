package executor

import (
	"context"
	"dingofs-test/internal/configfile"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestDingoComponentIdentity(t *testing.T) {
	for _, modify := range []bool{false, true} {
		cli := filepath.Join(t.TempDir(), "dingo")
		script := "#!/bin/sh\nshift 2\n"
		if modify {
			script += "set -- 7\n"
		}
		if err := os.WriteFile(cli, []byte(script+"/bin/sleep \"$@\" &\nwait\n"), 0700); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(cli, "cache", "start", "8")
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
		pid, err := ComponentPID(ctx, cmd, "/bin/sleep", configfile.Startup{Launcher: "dingo", CLI: cli})
		cancel()
		syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		cmd.Wait()
		if (err != nil) != modify || !modify && (pid < 2 || pid == cmd.Process.Pid) {
			t.Fatalf("modify=%v pid=%d err=%v", modify, pid, err)
		}
	}
}
