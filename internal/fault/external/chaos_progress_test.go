package external

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestChaosProgressIsolation(t *testing.T) {
	dir := t.TempDir()
	foreign := filepath.Join(dir, "other")
	t.Setenv("DINGOFS_CHAOS_PROGRESS_FILE", foreign)
	c := client{scenario: Case{Scene: "test_scene"}}
	c.initProgress(dir)
	stat, err := os.Stat(c.progressFile)
	if err != nil || stat.Mode().Perm() != 0600 {
		t.Fatal(err, stat)
	}
	var second client
	second.initProgress(dir)
	if second.progressFile != "" {
		t.Fatal("reused a different run's progress stream")
	}
	for _, tool := range []*client{&c, &second} {
		cmd := exec.Command("python3", "-B", "-c", "import os; print(os.environ['DINGOFS_CHAOS_PROGRESS_FILE'])")
		tool.progressEnv(cmd)
		if out, err := cmd.Output(); err != nil || strings.TrimSpace(string(out)) != tool.progressFile {
			t.Fatal(err, string(out))
		}
	}
}

// Exercise the real executor, child process, sidecar and Jenkins reader.
// The child replaces every remote operation with an in-memory alias fixture.
func TestChaosProgressToJenkins(t *testing.T) {
	root := os.Getenv("DINGOFS_CHAOS_TOOL_PATH")
	if root == "" {
		t.Skip("requires the pinned chaos tool")
	}
	dir := t.TempDir()
	for _, part := range []string{"chaos_clients", "chaos_scripts", "common"} {
		if err := os.CopyFS(filepath.Join(dir, part), os.DirFS(filepath.Join(root, part))); err != nil {
			t.Fatal(err)
		}
	}
	jenkins, err := filepath.Abs("../../../tools/jenkins")
	if err != nil {
		t.Fatal(err)
	}
	owner := filepath.Join(dir, "owner")
	if err = os.Mkdir(owner, 0700); err != nil {
		t.Fatal(err)
	}
	c := client{scenario: Case{Scene: "mds_alias_249_loss"}}
	c.initProgress(owner)
	f := flow{c: &c}
	f.remote = func(context.Context, string, string, attributes, attributes) (attributes, error) {
		return attributes{"errno": float64(5)}, errors.New("private remote failure")
	}
	if _, err := f.concurrentWorker(t.Context(), "fs2", "dfs_rename_atomicity", attributes{"barrier": "test"}, nil); err == nil {
		t.Fatal("lost worker failure")
	}
	cmd := exec.Command("python3", "-B", "-c", `
import json,sys
from pathlib import Path
from common.executor import _execute_task
sys.path.insert(0,sys.argv[1])
from fault_progress import FaultProgress
plan=dict(ID="case",ContractDigest="digest",Environment="demo",Steps=[])
Path("owner/fault.json").write_text(json.dumps(dict(OwnerRunID="owner",Plan=plan)))
log=FaultProgress("case",plan,Path("."))
child = """
from types import SimpleNamespace
from chaos_scripts import mds_alias_ip_fault as alias
state=iter([True,False,False,True])
alias._alias_present=lambda cfg:next(state)
alias._remote=lambda *args,**kw:SimpleNamespace(returncode=0)
alias._watchdog_start=lambda cfg:None
alias._state=lambda *args,**kw:{}
cfg=dict(interface='eth0',unit='private',cidr='private')
alias.inject(cfg)
alias.recover(cfg)
"""
rc,_,_=_execute_task("simulation","demo_target",[sys.executable,"-B","-c",child],10)
assert rc==0
log.poll(Path("."))
log.poll(Path("."))
lines=log.path.read_text()
assert 'private' not in lines and lines.count('[CHAOS]')==16, lines
assert lines.count('[BUSINESS]')==2 and '并发业务 失败 EIO' in lines, lines
labels=['simulation demo_target 执行任务 开始','启用定时恢复 开始','删除辅助 IP 完成',
        '确认辅助 IP 已删除 完成','恢复辅助 IP 开始','确认辅助 IP 已恢复 完成',
        '取消定时恢复 完成','simulation demo_target 执行任务 完成']
positions=[lines.index(s) for s in labels]
assert positions==sorted(positions),lines
`, jenkins)
	cmd.Dir = dir
	c.progressEnv(cmd)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
}
