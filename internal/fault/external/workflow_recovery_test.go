package external

import (
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestWorkflowRecoveryGuards(t *testing.T) {
	cmd := exec.Command("python3", "-B", "-")
	cmd.Stdin = strings.NewReader(string(hostDriver) + "\n" + string(ioDriver) + "\n" + `
from tempfile import TemporaryDirectory

def rejects(fn, *args):
    try:
        fn(*args)
    except RuntimeError:
        return
    raise AssertionError("missing guard " + fn.__name__)

before = {"cache3": 900, "cache1": 300, "cache2": 700}
after = dict(cache1=300, cache2=710, cache3=910)
assert usage_growth(before, after) == dict(cache1=0, cache2=10, cache3=10)
rejects(usage_growth, before, dict(after, cache1=299))
rejects(usage_growth, before, {"cache1": 300})
def test_weight_samples():
    global req, root, nodes, sizes, members, wait
    req = {"cache_group":"test"}
    nodes = [dict(Member=str(i), Host=str(i), CachePort=123) for i in range(3)]
    members = lambda _: [dict(member_id=str(i), ip=str(i), port=123, state=1, weight=w)
                         for i,w in enumerate([600,300,300])]
    wait = lambda check, _: require(check(), "failed ratio")
    with TemporaryDirectory() as temp:
        root = Path(temp)
        sizes = lambda: {k: before[k]+n*size("512M") for k,n in zip(sorted(before), [2,1,1])}
        params = dict(before=before,tolerance=0.15)
        assert cache_step("verify_cache_weight_ratio", params, {})["growth"]["cache1"]==size("1G")
        sizes = lambda: {k: before[k]+n*size("512M") for k,n in zip(sorted(before), [1,2,1])}
        rejects(cache_step, "verify_cache_weight_ratio", params, {})
original_wait = wait
test_weight_samples()
wait = original_wait

endpoint = "192.0.2.1:6900"
log = "check mds addr fail, addr(" + endpoint + ").\\nRPC init fail, no alive mds addr"
verify_mds_failure(0, log, endpoint)
verify_mds_failure(1, "RPC connection refused", endpoint)
rejects(verify_mds_failure, 0, log, "192.0.2.2:6900")
rejects(verify_mds_failure, 0, "RPC init fail, no alive mds addr", endpoint)
rejects(verify_mds_failure, -6, log, endpoint)
rejects(verify_mds_failure, 1, "permission denied", endpoint)

group, member = "test", str(uuid.uuid4())
node = dict(Host="192.0.2.1")
item = dict(member_id=member, ip=node["Host"], port=23456, state=3)
saved = dict(port=item["port"], attrs=dict(memberid=member, group_name=group))
running = lambda _: False
assert isolated_offline([item], saved)
assert not isolated_offline([], saved)
assert not isolated_offline([dict(item, state=2)], saved)
rejects(isolated_offline, [dict(item, ip="192.0.2.2")], saved)
rejects(isolated_offline, [dict(item, group_name="other")], saved)
rejects(isolated_offline, [item, item], saved)
running = lambda _: True
assert not isolated_offline([item], saved)

with TemporaryDirectory() as temp:
    root = Path(temp)
    current = root / "cache-data"
    saved["attrs"]["cache_dir"] = str(current)
    save("cache", saved)
    execution = str(uuid.uuid4())
    tag = hashlib.sha256(execution.encode()).hexdigest()[:12]
    backup = root / ("cache-data.dingofs-chaos-" + tag)
    backup.mkdir()
    current.symlink_to(backup)
    rejects(prepare_cache_restore, execution)
    current.unlink()
    current.mkdir()
    (current / "foreign").mkdir()
    rejects(prepare_cache_restore, execution)
    (current / "foreign").rename(current / member)
    rejects(prepare_cache_restore, str(uuid.uuid4()))
    assert prepare_cache_restore(execution)["inode"] == str(backup.stat().st_ino)
    assert not current.exists() and (root / ("cache-regenerated-" + tag) / member).exists()
    assert backup.is_dir()
    role, req = "fs1", {"run":"offline"}
    args = dict(cohort=[role], token="storm", rounds=2, file_count=8)
    multi("dfs_small_file_storm", args, root, current)
    assert not list(root.glob("small-*"))
    from unittest.mock import patch
    with patch.object(Path, "replace", side_effect=AssertionError("unexpected rename")):
        multi("dfs_small_file_storm", dict(args, archive_storm=True), root, current)
    assert not any((root / name).exists() for name in ("source", "restored", "files.zip"))
    with patch("zipfile.ZipFile.read", return_value=b"x" * 4096):
        rejects(multi, "dfs_small_file_storm", dict(args, archive_storm=True), root, current)
    assert (root/"restored"/"small-0").read_bytes() == b"x" * 4096
    args.update(iterations=17)
    multi("fault_mds_restart_during_create_rename_response_idempotency", args, root, current)
    assert len(list(root.glob("create/object.dat.*"))) == 17
    assert len(list(root.glob("rename/target.dat.*"))) == 17
    assert not list(root.glob("rename/source.dat.*"))
`)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
}

func TestWorkflowFractionalDelay(t *testing.T) {
	if injectionDelay(attributes{"restart_delay_s": 0.5}) != 500*time.Millisecond ||
		injectionDelay(attributes{"chaos_delay_s": 2.0}) != 2*time.Second {
		t.Fatal("unexpected delay at workload boundary")
	}
}

func TestPartitionWindowIndependentOfCreate(t *testing.T) {
	start := time.Now()
	if partitionDeadline("host1_to_host2_one_way_partition", start).Sub(start) != 60*time.Second {
		t.Fatal("partition shortened to create deadline")
	}
	if !partitionDeadline("metadata_cluster_all_hosts_all_roles_sigkill", start).IsZero() {
		t.Fatal("extended unrelated outage")
	}
}

func TestStagePathLossBoundaries(t *testing.T) {
	for _, phase := range []string{"before_fsync", "after_fsync", "during_write"} {
		if stagePathLoss(attributes{"target_kind": "local", "phase": phase}) != (phase != "during_write") {
			t.Fatal("wrong recovery boundary", phase)
		}
		if stagePathLoss(attributes{"target_kind": "remote", "phase": phase}) {
			t.Fatal("remote uses a different disk")
		}
	}
}
