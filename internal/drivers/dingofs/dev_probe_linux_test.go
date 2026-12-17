package dingofs

import (
	"net"
	"strings"
	"testing"
)

func TestDevWorkerChecksStorageAndWorkRoot(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	addr := l.Addr().String()
	p, err := newDevProbe(t.TempDir(), addr, "http://"+addr+"/?sensitive")
	if err != nil || p.Storage != addr {
		t.Fatalf("address: %+v %v", p, err)
	}
	if err = p.check(t.Context()); err != nil {
		t.Fatal(err)
	}
	p.Storage = "missing-port"
	if err = p.check(t.Context()); err == nil || !strings.Contains(err.Error(), "object storage") {
		t.Fatalf("storage check: %v", err)
	}
	p.Root += "/missing"
	if err = p.check(t.Context()); err == nil || !strings.Contains(err.Error(), "work root") {
		t.Fatalf("work root check: %v", err)
	}
}

func TestDevWorkerRejectsEmbeddedCredentials(t *testing.T) {
	for _, v := range []string{"http://secret@example.invalid", "file:///secret", "http://%secret", ""} {
		if _, err := newDevProbe("", "", v); err == nil || strings.Contains(err.Error(), "secret") {
			t.Fatal("expected safe error")
		}
	}
	for u, addr := range map[string]string{"http://localhost": "localhost:80", "https://[::1]": "[::1]:443"} {
		p, err := newDevProbe("", "", u)
		if err != nil || p.Storage != addr {
			t.Fatalf("wrong address for %s", u)
		}
	}
}
