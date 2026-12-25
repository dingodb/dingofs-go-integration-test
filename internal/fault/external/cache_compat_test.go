package external

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Exercise the actual pinned script with a simulated process table. No SSH
// executable is available to the child and no cluster state is used.
func TestFaultCacheRecoveryCommand(t *testing.T) {
	root := os.Getenv("DINGOFS_CHAOS_TOOL_PATH")
	if root == "" {
		t.Skip("set DINGOFS_CHAOS_TOOL_PATH to the absolute path of the pinned tool")
	}
	// Go runs tests from the package directory. Accept the relative
	// path used by the runner examples from the module root too.
	if !filepath.IsAbs(root) {
		root = filepath.Join("../../..", root)
	}
	e, err := load(inventoryPath)
	if err != nil {
		t.Fatal(err)
	}
	c, err := verifiedTool(t.Context(), e, root)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err = c.cacheCatalog(dir); err != nil {
		t.Fatal(err)
	}
	const simulate = `
import importlib.util, os, shlex, sys, yaml
from types import SimpleNamespace
directory = sys.argv[1]
sys.path.insert(0, directory)
with open(os.path.join(directory, "dingofs.yaml")) as stream:
    catalog = yaml.safe_load(stream)
entry, = [entries["dingofs_shrink_expansion_remote_cache"]["entry"]
          for entries in catalog.values() if "dingofs_shrink_expansion_remote_cache" in entries]
assert os.path.dirname(entry) == directory
spec = importlib.util.spec_from_file_location("cache", entry)
cache = importlib.util.module_from_spec(spec)
spec.loader.exec_module(cache)
with open(sys.argv[2]) as stream:
    inventory = yaml.safe_load(stream)
params = dict(inventory["global"], **inventory["targets"]["remote_cache_1"])
params["chaos_type_name"] = "shrink"
params["_lifecycle"] = {"state": {"member_id": params["memberid"]}}
starts = []
def observe(cmd, **kwargs):
    command = cmd[-1]
    if command.startswith("ps -ef"):
        output = "dingo-cache" if starts else ""
    elif command.startswith("nohup "):
        args = shlex.split(command)
        assert args[:4] == ["nohup", params["dingo_bin"], "cache", "start"]
        assert args.count("--daemonize=true") == 1 and "--daemonize" not in args
        for key, value in params["cache_start_params"].items():
            assert args.count(f"{key}={value}") == 1
        starts.append(args)
        output = ""
    elif "cache group list" in command:
        output = params["cache_group_name"]
    elif "cache member list" in command:
        output = params["memberid"]
    else:
        raise AssertionError("unexpected command")
    return SimpleNamespace(returncode=0,stdout=output,stderr="")
for _ in range(2):
    result = cache.recover_remote_cache_fault(params,run_command=observe,recover_sleep_seconds=0)
    assert result["status"] == "recovered" and result["state"]["process_count"] == 1
assert len(starts) == 1
`
	cmd := exec.CommandContext(t.Context(), "python3", "-I", "-B", "-c", simulate, dir, filepath.Join(c.root, e.Chaos.Environment))
	cmd.Env = []string{"PATH=" + dir}
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("cache recovery fixture: %v %s", err, b)
	}
}

func TestFaultCacheCompatibilityRejectsModifiedSource(t *testing.T) {
	c := testClient(t)
	dir := filepath.Join(c.root, "chaos_scripts")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, cacheScript), []byte(`command_parts.extend(["--daemonize", "true"])`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := c.cacheCatalog(t.TempDir()); err == nil {
		t.Fatal("unverified source accepted")
	}
}

func TestPinnedWeightLifecycle(t *testing.T) {
	root := os.Getenv("DINGOFS_CHAOS_TOOL_PATH")
	if root == "" {
		t.Skip("requires pinned chaos tool")
	}
	root, err := filepath.Abs(root)
	if err != nil {
		t.Fatal(err)
	}
	c := testClient(t)
	c.root = root
	c.env.Chaos.Catalog = "config/catalog"
	dir := t.TempDir()
	if err = c.weightCatalog(dir); err != nil {
		t.Fatal(err)
	}
	const test = `
import sys, yaml
sys.path.insert(0,sys.argv[1])
import fixed_cache_weight as w
with open(sys.argv[1]+"/dingofs.yaml") as stream:
    assert any(g.get("dingofs_fixed_cache_weight",{}).get("entry")==w.__file__ for g in yaml.safe_load(stream).values())
for target in [0,300,600]:
    member=dict(ip="host",member_id="id",group_name="group",port=1,weight=100,state=1,locked=True)
    lc=dict(action="precheck")
    p=dict(_lifecycle=lc,memberid="id",host="host",port=1,cache_group_name="group",mdsaddr="test",weight=target)
    def cli(_,args):
        if args==["list"]:return dict(members=[dict(member_id="other"),member])
        assert args[0]=="set"
        if args[-1]:member["weight"]=args[-1]
        else:member.pop("weight",None)
    w.cli=cli
    lc.update(state=w.execute(p)["state"],action="inject")
    assert w.execute(p)["status"]=="active"
    lc["action"]="status"
    assert w.execute(p)["state"]["observed_weight"]==target
    lc["action"]="recover"
    for k,bad in [("locked",False),("weight",99),("member_id","other"),("state",3)]:
        saved=member.copy()
        member[k]=bad
        try:w.execute(p)
        except RuntimeError:pass
        else:raise AssertionError(k)
        assert member[k]==bad
        member.clear()
        member.update(saved)
    assert w.execute(p)["status"]=="recovered" and member["weight"]==100 and member["locked"]
`
	cmd := exec.CommandContext(t.Context(), "python3", "-I", "-B", "-c", test, dir)
	cmd.Env = []string{"PATH=" + dir}
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, b)
	}
}
