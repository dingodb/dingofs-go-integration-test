package external

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestSwitchTemplate(t *testing.T) {
	for _, s := range []Selection{
		{MDSSwitch: true, IDs: []string{switchCaseID}},
		{MDSSwitch: true, WorkflowGo: true, IDs: []string{directoryRestartID}},
		{MDSSwitch: true, WorkflowGo: true, Suite: suiteDir + "all.yaml"},
		{MDSSwitch: true, WorkflowGo: true, RemountControl: true, IDs: []string{switchCaseID}},
	} {
		if _, _, err := s.Select(); err == nil {
			t.Error("invalid selection accepted")
		}
	}
	s := Selection{MDSSwitch: true, WorkflowGo: true, IDs: []string{switchCaseID}}
	_, items, err := s.Select()
	if err != nil || len(items) != 1 {
		t.Fatal(err)
	}
	var flows map[string]workflow
	if err = json.Unmarshal(workflowJSON, &flows); err != nil {
		t.Fatal(err)
	}
	w := flows[switchCaseID]
	p := Plan{Case: items[0]}
	if err = addSwitchProbes(&p, &w); err != nil {
		t.Fatal(err)
	}
	if w.Steps[8].Parameter.number("timeout", 0) != 60 || w.Steps[9].Parameter.number("timeout", 0) != 180 {
		t.Fatal("unexpected switch phase budget")
	}
	params := w.Steps[1].Parameter.obj("per_client_override_args")
	if len(params) != 1 || params.obj("fs3").str("--vfs_meta_rpc_timeout_ms") != "500" || params.obj("fs3").str("--vfs_meta_rpc_retry_times") != "1" {
		t.Fatal("unexpected switch client profile", params)
	}
	if len(w.Steps) != 19 || len(p.Steps) != 19 || len(items[0].Steps) != 15 || len(workflowBindings(&w)) != 1 {
		t.Fatal("unexpected step count or binding")
	}
	for i, step := range p.Steps {
		if step.Operation != w.Steps[i].Operation || i > 0 && step.After != p.Steps[i-1].ID {
			t.Fatal(step)
		}
	}
	for i, want := range map[int]string{4: "mds_switch_prepare", 5: "chaos_inject", 6: "chaos_status", 8: "mds_switch_route", 9: "mds_switch_active", 10: "chaos_status", 11: "chaos_recover", 13: "mds_switch_verify"} {
		if p.Steps[i].Operation != want {
			t.Fatal(i, want)
		}
	}
	e := testEnvironment(t)
	root := t.TempDir()
	e.Chaos.Environment = "wrong.yaml"
	if err = os.WriteFile(filepath.Join(root, e.Chaos.Environment), []byte("targets: {}"), 0600); err != nil {
		t.Fatal(err)
	}
	if e.checkSwitchTargets(root) == nil {
		t.Fatal("wrong inventory accepted")
	}
}

func TestSwitchLocalRPCAndNamespace(t *testing.T) {
	cmd := exec.Command("python3", "-B", "-")
	cmd.Stdin = strings.NewReader(string(hostDriver) + "\n" + string(ioDriver) + "\n" + string(switchDriver) + "\n" + `
from tempfile import TemporaryDirectory
from unittest.mock import patch
from unittest import TestCase
case=TestCase()
req={"run":"switch-local"}
endpoints=["10.0.0.1:6900","10.0.0.2:6900","10.0.0.3:6900"]
nodes=[{"MDS":e} for e in endpoints]
role="fs3"
check_mount=lambda: None
with TemporaryDirectory() as tmp:
    root=Path(tmp)
    base=root/"mount"
    (root/"logs").mkdir()
    log=root/"logs/dingo-client.info.log.1"
    def emit(idx, api, rid, fields, result="success"):
        prefix="fail, 456 retry(0) timeout" if result=="transport" else result+", retry(0)"
        with log.open("a") as f:
            print(f'[meta.rpc.test][{endpoints[idx]}][{api}][51us] {prefix} request(info {{ request_id: "{rid}" }} {fields}) response(ok) doing(1).',file=f)
    fields='parent: 123 name: "abc"'
    emit(0,"MkDir",9,fields,"fail")
    emit(1,"MkDir",9,fields)
    emit(0,"MkDir",9,fields,"transport")
    emit(1,"MkDir",10,fields)
    emit(1,"MkDir",9,'parent: 1234 name: "abc"')
    emit(0,"MkDir",9,fields)
    def retry():
        return switch_rpc(list(switch_records(root)),["MkDir"],{"parent":123,"name":'"abc"'},endpoints[1:],endpoints[0])
    assert not retry()
    emit(1,"MkDir",9,fields)
    assert retry()["request_id"]=="9"
    folder=base/"external_chaos/mds_failover/switch"
    def simulate(probe,reason):
        parent=folder/"p0"
        prefix=next(p.name[:-6] for p in parent.iterdir() if p.name.endswith("before"))
        ino=parent.stat().st_ino
        def named(key):
            return f'parent: {ino} name: "{prefix}{key}"'
        if "baseline" in reason:
            emit(0,"MkDir",11,named("before"))
        elif "paired" in reason:
            emit(0,"MkDir",12,named("dir"),"transport")
            emit(2,"MkDir",12,named("dir"))
        else:
            emit(1,"BatchCreate",13,named("created"))
            emit(1,"UnLink",14,named("victim"))
            emit(1,"RmDir",15,named("empty"))
            for rid,old,new in [(16,"source","moved"),(17,"replace","target")]:
                old_ino=(parent/(prefix+"other")).stat().st_ino if old=="replace" else ino
                emit(2,"Rename",rid,f'old_parent: {old_ino} new_parent: {ino} old_name: "{prefix}{old}" new_name: "{prefix}{new}"')
            assert not probe(list(switch_records(root)))
            short=(parent/(prefix+"short")).stat().st_ino
            emit(1,"SetAttr",18,f'ino: {short} length: 5')
        result=probe(list(switch_records(root)))
        assert result,reason
        return result
    with patch.dict(globals(),switch_wait=simulate):
        before=workload("mds_switch_prepare",{},None)["switch_evidence"]
        before=workload("mds_switch_route",{"evidence":before},None)["switch_evidence"]
        assert before["lookup_ms"] >= 0 and before["mkdir_ms"] >= 0 and len(before["active"])==1
        result=workload("mds_switch_active",{"evidence":before},None)["switch_evidence"]
        assert result["fs3_verified"] and len(result["active"])==7
        role="fs1"
        def verify():
            return workload("mds_switch_verify",{"evidence":result},None)["switch_evidence"]
        assert verify()["fs1_verified"]
        parent=folder/result["parent"]
        def item(name):
            return parent/(result["prefix"]+name)
        assert result["zero_tail"] and item("short").read_bytes()==payload("short",64)[:5]+bytes(59)
        os.truncate(item("short"),5)
        alias=item("other")/(result["prefix"]+"previous")
        os.link(alias,root/"extra-link")
        with case.assertRaisesRegex(RuntimeError,"previous mismatch nlink: .*nlink=2"): verify()
        (root/"extra-link").unlink()
        alias.rename(root/"saved")
        with case.assertRaisesRegex(RuntimeError,"source parent"): verify()
        alias.write_bytes((root/"saved").read_bytes())
        with case.assertRaisesRegex(RuntimeError,"previous mismatch inode:"): verify()
        alias.unlink()
        alias.symlink_to(root/"saved")
        with case.assertRaisesRegex(RuntimeError,"previous mismatch regular,inode:"): verify()
        alias.unlink()
        (root/"saved").rename(alias)
        item("victim").touch()
        with case.assertRaises(RuntimeError): verify()
        item("victim").unlink()
        item("short").write_bytes(b"wrong")
        with case.assertRaises(RuntimeError): verify()
        item("short").write_bytes(payload("short",64)[:5])
        item("target").rename(root/"old")
        item("target").write_bytes((root/"old").read_bytes())
        with case.assertRaisesRegex(RuntimeError,"inode"): verify()
`)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}

func TestSwitchCounterAndReceipts(t *testing.T) {
	e := testEnvironment(t)
	endpoint := e.Nodes[0].MDS
	baseline := map[string]any{"original": map[string]any{"endpoint": endpoint, "api": "MkDir", "request_id": "100"}, "parent_inode": "234"}
	if validateSwitchEvidence("mds_switch_prepare", nil, e.Nodes) == nil {
		t.Fatal("empty baseline accepted")
	}
	if err := validateSwitchEvidence("mds_switch_prepare", baseline, e.Nodes); err != nil {
		t.Fatal(err)
	}
	active := map[string]any{}
	for _, name := range []string{"mkdir", "create", "unlink", "rmdir", "rename", "overwrite", "truncate"} {
		active[name] = map[string]any{"request_id": "12", "endpoint": e.Nodes[1].MDS}
	}
	baseline["active"] = active
	baseline["fs3_verified"] = true
	if validateSwitchEvidence("mds_switch_active", baseline, e.Nodes) == nil {
		t.Fatal("accepted unpaired mkdir")
	}
	active["mkdir"].(map[string]any)["api"] = "MkDir"
	active["mkdir"].(map[string]any)["failed_endpoint"] = endpoint
	if validateSwitchEvidence("mds_switch_verify", baseline, e.Nodes) == nil {
		t.Fatal("accepted missing independent check")
	}
	for _, n := range []int{0, 3, 4} {
		c := &client{env: e, id: "id1", run: "run1", scenario: Case{Scene: switchAlias}}
		c.invoke = func(context.Context, ...string) ([]byte, error) {
			return []byte(fmt.Sprintf("CHAOS_RESULT="+`{"status":"active","observed_status":"active","execution_id":"id1","owner":"go-auto-fault","owner_run_id":"run1","scene":"client3_to_mds1_drop","tasks":[{"state":{"hit_count":%d}}]}`, n)), nil
		}
		f := flow{c: c, opened: map[string]bool{}, switchEvidence: baseline, j: &journal{Actions: []faultAction{{Hits: 3}}}, active: map[string]*activeAction{switchAlias: {tool: c}}}
		f.remote = func(context.Context, string, string, attributes, attributes) (attributes, error) {
			return attributes{"switch_evidence": baseline}, nil
		}
		err := f.switchProbe(t.Context(), "fs3", "mds_switch_route", attributes{})
		if (err == nil) != (n > 3) {
			t.Fatal(n, err)
		}
	}
}
