package portlease

import (
	"bytes"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"testing"
)

func availablePort(t *testing.T) int {
	t.Helper()
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	p := l.Addr().(*net.TCPAddr).Port
	l.Close()
	return p
}
func TestLeaseBatchRollbackAndHandoff(t *testing.T) {
	root := t.TempDir()
	if e := os.Chmod(root, 0700); e != nil {
		t.Fatal(e)
	}
	p := availablePort(t)
	a, e := acquire(root, "first", []Request{{Name: "client1", Min: p, Max: p}})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = acquire(root, "second", []Request{{Name: "client2", Min: p, Max: p}}); e == nil {
		t.Fatal("duplicate allocation")
	}
	if e = a.handoff(); e != nil {
		t.Fatal(e)
	}
	l, e := net.Listen("tcp4", net.JoinHostPort("", itoa(p)))
	if e != nil {
		t.Fatal(e)
	}
	l.Close()
	if _, e = acquire(root, "second", []Request{{Name: "client2", Min: p, Max: p}}); e == nil {
		t.Fatal("handoff released lease")
	}
	if e = a.release(); e != nil {
		t.Fatal(e)
	}
	if _, e = acquire(root, "batch", []Request{{Name: "a", Min: p, Max: p}, {Name: "b", Min: p, Max: p}}); e == nil {
		t.Fatal("batch should exhaust")
	}
	b, e := acquire(root, "after-rollback", []Request{{Name: "a", Min: p, Max: p}})
	if e != nil {
		t.Fatal(e)
	}
	b.release()
}
func TestLeaseOccupiedExcludedAndInvalid(t *testing.T) {
	root := t.TempDir()
	if e := os.Chmod(root, 0700); e != nil {
		t.Fatal(e)
	}
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	p := l.Addr().(*net.TCPAddr).Port
	if _, e = acquire(root, "occupied", []Request{{Name: "a", Min: p, Max: p}}); e == nil {
		t.Fatal("occupied port accepted")
	}
	p = availablePort(t)
	if _, e = acquire(root, "excluded", []Request{{Name: "a", Min: p, Max: p, Exclude: []int{p}}}); e == nil {
		t.Fatal("excluded port accepted")
	}
	for _, r := range []Request{{Name: "a", Min: 0, Max: 0}, {Name: "a", Min: 2000, Max: 1999}, {Name: "a", Fixed: 80}} {
		if _, e = acquire(root, "invalid", []Request{r}); e == nil {
			t.Fatal("invalid range accepted")
		}
	}
}

func TestProtocolRetainsAfterHandoffAndReleasesBeforeHandoff(t *testing.T) {
	for _, handoff := range []bool{false, true} {
		root := t.TempDir()
		os.Chmod(root, 0700)
		p := availablePort(t)
		var input, output bytes.Buffer
		enc := json.NewEncoder(&input)
		enc.Encode(Command{Version: Version, Op: "acquire", Owner: "protocol-test", Requests: []Request{{Name: "client", Min: p, Max: p}}})
		if handoff {
			enc.Encode(Command{Version: Version, Op: "handoff"})
		}
		if e := serve(root, &input, &output); e != nil {
			t.Fatal(e)
		}
		var reply Reply
		if e := json.NewDecoder(&output).Decode(&reply); e != nil || reply.Error != "" {
			t.Fatalf("reply=%+v error=%v", reply, e)
		}
		_, e := os.Stat(filepath.Join(root, itoa(p)+".json"))
		if handoff && e != nil {
			t.Fatal("lost handoff reservation", e)
		}
		if !handoff && !os.IsNotExist(e) {
			t.Fatal("unstarted reservation leaked", e)
		}
	}
}
