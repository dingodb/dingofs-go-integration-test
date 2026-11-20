package dingofs

import (
	"net"
	"os"
	"testing"
)

func TestClientOwnsListeningPort(t *testing.T) {
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	p := l.Addr().(*net.TCPAddr).Port
	ok, e := ownsListeningPort(os.Getpid(), p)
	if e != nil || !ok {
		t.Fatalf("own listener not recognized: %v %v", ok, e)
	}
	l.Close()
	ok, e = ownsListeningPort(os.Getpid(), p)
	if e != nil || ok {
		t.Fatalf("closed listener still recognized: %v %v", ok, e)
	}
}
