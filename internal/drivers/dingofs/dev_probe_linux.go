package dingofs

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"syscall"
	"time"

	"dingofs-test/internal/executor"
)

// Only send addresses to the worker. The S3 configuration stays on the controller.
type devProbe struct {
	Root, MDS, Storage string
}

func newDevProbe(root, mds, endpoint string) (*devProbe, error) {
	u, err := url.Parse(endpoint)
	if err != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, fmt.Errorf("expected an HTTP(S) storage endpoint without credentials")
	}
	port := u.Port()
	if port == "" {
		port = map[string]string{"http": "80", "https": "443"}[u.Scheme]
	}
	return &devProbe{Root: root, MDS: mds, Storage: net.JoinHostPort(u.Hostname(), port)}, nil
}

func ProbeDevWorker(ctx context.Context, ep executor.RemoteEndpoint, root, mds, endpoint string) error {
	probe, err := newDevProbe(root, mds, endpoint)
	if err != nil {
		return err
	}
	s, err := openManaged(ctx, ep)
	if err != nil {
		return err
	}
	defer s.close()
	_, err = s.call(ctx, managedRequest{Op: "dev-probe", DevProbe: probe})
	return err
}

func (p *devProbe) check(ctx context.Context) error {
	if p == nil {
		return fmt.Errorf("missing devtest worker probe")
	}
	var fs syscall.Statfs_t
	if err := syscall.Statfs(p.Root, &fs); err != nil {
		return fmt.Errorf("work root: %w", err)
	}
	if fs.Bavail == 0 || (fs.Files != 0 && fs.Ffree == 0) {
		return fmt.Errorf("no free blocks or inodes at devtest work root")
	}
	dialer := net.Dialer{Timeout: 4 * time.Second}
	for _, check := range []struct{ service, addr string }{{"MDS", p.MDS}, {"object storage", p.Storage}} {
		conn, err := dialer.DialContext(ctx, "tcp", check.addr)
		if err != nil {
			return fmt.Errorf("%s unreachable from worker: %w", check.service, err)
		}
		conn.Close()
	}
	return nil
}
