package external

import (
	"context"
	"os/exec"
	"strings"
	"testing"
)

func TestContinuousReaderSamples(t *testing.T) {
	cmd := exec.Command("python3", "-B", "-")
	cmd.Stdin = strings.NewReader(string(hostDriver) + "\n" + string(ioDriver) + "\n" + `
from concurrent.futures import ThreadPoolExecutor
from tempfile import TemporaryDirectory
from unittest.mock import patch

def reject(fn,*args):
    try: fn(*args)
    except RuntimeError: return
    raise AssertionError("unexpected success")

with TemporaryDirectory() as tmp:
    root=Path(tmp)
    req={"run":"reader-test"}
    node={"Host":"test","ClientPort":1234}
    check_mount=lambda:None
    metrics=lambda *a:"dingofs_remote_cache_hit_count : 7\n"
    assert remote_hits()==7
    metrics=lambda *a:"dingofs_disk_cache_0_cache_hits : 7\n"
    reject(remote_hits)
    one,two=payload(1,1024),payload(2,1024)
    hashes={hashlib.sha256(one).hexdigest():1,hashlib.sha256(two).hexdigest():2}
    assert verify_sample(two,hashes,False,"mark_shrunk")[0]==2
    reject(verify_sample,one,hashes,True,"mark_shrunk")
    reject(verify_sample,one,hashes,False,"mark_recovered")
    reject(verify_sample,one[:512]+two[512:],hashes,False,"start")
    reject(verify_sample,one[:-1],hashes,False,"start")
    path=root/"file"
    publish(path,one)
    args=dict(min_reads=10,size="1K",timeout=5)
    hits=iter([100,120])
    remote_hits=lambda:next(hits)
    sleep=time.sleep
    with patch("time.sleep",lambda _:sleep(.002)),ThreadPoolExecutor(1) as pool:
        future=pool.submit(continuous_reads,path,args)
        try:
            for phase in READER_PHASES:
                if phase=="publish_v2":
                    dispatch("rebalance_gate",dict(phase="publishing"),{})
                    publish(path,two)
                state=dispatch("rebalance_gate",dict(args,phase=phase),{})
                assert state["phase"]==phase and state["count"]>=10
            dispatch("rebalance_gate",dict(args,phase="verify_stop"),{})
        finally:
            if not future.done(): save("reader-command","verify_stop")
        result=future.result(timeout=5)
        assert result["complete"] and result["hits"]==20
        assert len(result["samples"])>=40 and result["seen_v2"]
        assert all(c>=10 for c in result["counts"].values())
        assert all(s["size"]==1024 and s["sha256"] in hashes for s in result["samples"])
        publish(path,one)
        remote_hits=lambda:7
        reject(continuous_reads,path,args)
        assert "no remote cache hit" in load("reader-state")["error"]
        save("reader-state",dict(pid=99999999,start_ticks=1,phase="start"))
        reject(reader_gate,dict(args,phase="mark_shrunk"))
`)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
}

func TestOneReaderAcrossRebalance(t *testing.T) {
	ctx, cancel := context.WithCancelCause(context.Background())
	defer cancel(nil)
	f := flow{j: &journal{}, opened: map[string]bool{}, cancel: cancel}
	started, stop := make(chan struct{}), make(chan struct{})
	var calls []string
	f.remote = func(ctx context.Context, role, op string, a, v attributes) (attributes, error) {
		if op == "rebalance_reader" {
			if role != "fs2" {
				t.Error(role)
			}
			close(started)
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-stop:
				return attributes{"complete": true, "hits": float64(3)}, nil
			}
		}
		if op == "rebalance_publish" {
			if role != "fs1" {
				t.Fatal(role)
			}
			calls = append(calls, a.str("phase"))
			return nil, nil
		}
		<-started
		if a.str("phase") == "verify_stop" {
			close(stop)
		}
		return attributes{"pid": float64(123), "start_ticks": float64(17), "phase": a.str("phase"), "count": float64(10), "hits": float64(3)}, nil
	}
	for _, p := range []string{"start", "mark_shrunk", "publish_v2", "mark_recovered", "verify_stop"} {
		if err := f.rebalance(ctx, attributes{"writer_client": "fs1", "reader_client": "fs2", "min_reads": float64(10), "phase": p}); err != nil {
			t.Fatal(err)
		}
	}
	if f.reader != nil || strings.Join(calls, ",") != "start,publish_v2" {
		t.Fatal(calls)
	}
}
