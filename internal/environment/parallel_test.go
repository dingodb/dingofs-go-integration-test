package environment

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"
)

type concurrentRemoteDriver struct {
	entered chan string
	release chan struct{}
	fail    bool
	stopped []string
}

func (*concurrentRemoteDriver) ParallelRemoteStart() bool { return true }
func (d *concurrentRemoteDriver) Start(ctx context.Context, g GroupSpec, c ClientSpec) (Resource, error) {
	d.entered <- c.Role
	r := Resource{ID: c.Role, Role: c.Role, Owned: true}
	if d.fail && c.Role == "client1" {
		return r, errors.New("partial launch")
	}
	select {
	case <-d.release:
		return r, nil
	case <-ctx.Done():
		return r, ctx.Err()
	}
}
func (d *concurrentRemoteDriver) Ready(ctx context.Context, r Resource) (Resource, error) {
	return r, nil
}
func (d *concurrentRemoteDriver) Stop(ctx context.Context, r Resource) error {
	d.stopped = append(d.stopped, r.Role)
	return nil
}

func TestRemotePreparationDrainsAndKeepsRoleOrder(t *testing.T) {
	for _, fail := range []bool{false, true} {
		g := group(t)
		for i, h := range []string{"a@host1", "a@host2"} {
			g.Clients[i].Host = h
			g.Clients[i].PortRange = []int{12000, 12100}
			g.Clients[i].DummyServerPort = 12000
		}
		d := &concurrentRemoteDriver{entered: make(chan string, 2), release: make(chan struct{}), fail: fail}
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		done := make(chan struct{})
		go func() {
			defer close(done)
			for range 2 {
				select {
				case <-d.entered:
				case <-ctx.Done():
					return
				}
			}
			close(d.release)
		}()
		s, err := NewManager().Prepare(ctx, g, d)
		<-done
		if ctx.Err() != nil || (err != nil) != fail {
			cancel()
			t.Fatal(err)
		}
		cancel()
		if got := s.Resources(); len(got) != 2 || got[0].Role != "client1" || got[1].Role != "client2" {
			t.Fatal(got)
		}
		if fail && s.State() != "Closed" {
			t.Fatal(s.State())
		}
		if err := s.Close(context.Background()); err != nil || !slices.Equal(d.stopped, []string{"client2", "client1"}) {
			t.Fatal(err, d.stopped)
		}
		g.Clients[1].Host = "b@host1"
		if (&Session{driver: d, spec: g}).parallelClients() {
			t.Fatal("same host")
		}
	}
}
