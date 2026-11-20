package cachepath

import "testing"

func TestObjectCountersRequireBothUniqueMetricsAndVersion(t *testing.T) {
	valid := []byte("dingo_version : \"main-test\"\ndingofs_block_read_block_bps_total_count : 7\ndingofs_block_write_block_bps_total_count : 9\n")
	got, err := ParseObjectCounters(valid)
	if err != nil || got.Version != "main-test" || got.GetBytes != 7 || got.PutBytes != 9 {
		t.Fatalf("snapshot=%+v err=%v", got, err)
	}
	for _, raw := range [][]byte{
		[]byte("dingo_version : main\n"),
		append(append([]byte(nil), valid...), []byte("dingofs_block_read_block_bps_total_count : 8\n")...),
		[]byte("dingo_version : main\ndingofs_block_read_block_bps_total_count : x\ndingofs_block_write_block_bps_total_count : 9\n"),
	} {
		if _, err := ParseObjectCounters(raw); err == nil {
			t.Fatalf("invalid metric accepted: %q", raw)
		}
	}
}

func TestEvaluateObjectTransferRejectsMissingAndReset(t *testing.T) {
	before := ObjectSnapshot{Version: "main", GetBytes: 100, PutBytes: 200}
	if got := EvaluateObjectTransfer(before, ObjectSnapshot{Version: "main", GetBytes: 100, PutBytes: 65736}, false, true); got.Status != Pass || got.PutBytes != 65536 {
		t.Fatalf("put not credited: %+v", got)
	}
	if got := EvaluateObjectTransfer(before, ObjectSnapshot{Version: "main", GetBytes: 65636, PutBytes: 200}, true, false); got.Status != Pass || got.GetBytes != 65536 {
		t.Fatalf("get not credited: %+v", got)
	}
	if got := EvaluateObjectTransfer(before, before, true, false); got.Status != Fail {
		t.Fatalf("missing get accepted: %+v", got)
	}
	if got := EvaluateObjectTransfer(before, ObjectSnapshot{Version: "other", GetBytes: 65636, PutBytes: 200}, true, false); got.Status != Inconclusive {
		t.Fatalf("version change accepted: %+v", got)
	}
	if got := EvaluateObjectTransfer(before, ObjectSnapshot{Version: "main", GetBytes: 99, PutBytes: 200}, true, false); got.Status != Inconclusive {
		t.Fatalf("counter reset accepted: %+v", got)
	}
}

func TestEvaluateObjectBypassRequiresNoClientObjectTraffic(t *testing.T) {
	before := ObjectSnapshot{Version: "main", GetBytes: 100, PutBytes: 200}
	if got := EvaluateObjectBypass(before, before); got.Status != Pass {
		t.Fatalf("quiet bypass rejected: %+v", got)
	}
	if got := EvaluateObjectBypass(before, ObjectSnapshot{Version: "main", GetBytes: 101, PutBytes: 200}); got.Status != Fail {
		t.Fatalf("client object GET accepted: %+v", got)
	}
	if got := EvaluateObjectBypass(before, ObjectSnapshot{Version: "main", GetBytes: 100, PutBytes: 201}); got.Status != Fail {
		t.Fatalf("client object PUT accepted: %+v", got)
	}
	if got := EvaluateObjectBypass(before, ObjectSnapshot{Version: "other", GetBytes: 100, PutBytes: 200}); got.Status != Inconclusive {
		t.Fatalf("identity change accepted: %+v", got)
	}
}
