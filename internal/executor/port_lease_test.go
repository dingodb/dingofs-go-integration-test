package executor

import (
	"context"
	"dingofs-test/internal/portlease"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPortLeaseSSHHostAliases(t *testing.T) {
	dir := t.TempDir()
	bin, _ := os.Executable()
	script := "#!/bin/sh\nexec '" + strings.ReplaceAll(bin, "'", "'\\''") + "' --internal-port-lease\n"
	if e := os.WriteFile(filepath.Join(dir, "ssh"), []byte(script), 0700); e != nil {
		t.Fatal(e)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	listener, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	p := listener.Addr().(*net.TCPAddr).Port
	listener.Close()
	if p > 65520 {
		p = 65000
	}
	req := []portlease.Request{{Name: "client", Min: p, Max: p + 10}}
	a, e := AcquirePorts(context.Background(), bin, RemoteEndpoint{Host: "alias-a", Helper: "/helper"}, "alias-test-a", req)
	if e != nil {
		t.Fatal(e)
	}
	defer a.Release(context.Background())
	b, e := AcquirePorts(context.Background(), bin, RemoteEndpoint{Host: "alias-b", Helper: "/helper"}, "alias-test-b", req)
	if e != nil {
		t.Fatal(e)
	}
	defer b.Release(context.Background())
	if a.Ports["client"] == b.Ports["client"] {
		t.Fatal("same-host aliases reused a port")
	}
	if e = a.Handoff(context.Background()); e != nil {
		t.Fatal(e)
	}
	if _, e = AcquirePorts(context.Background(), bin, RemoteEndpoint{}, "fixed-conflict", []portlease.Request{{Name: "client", Fixed: a.Ports["client"]}}); e == nil {
		t.Fatal("fixed allocation ignored existing reservation")
	}
}
