package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"os"
	"path/filepath"
	"testing"
)

type localClient struct{ dir string }

func (c localClient) WriteFile(ctx context.Context, p string, b []byte) (executor.OpResult, error) {
	err := os.WriteFile(filepath.Join(c.dir, p), b, 0600)
	return executor.OpResult{Bytes: int64(len(b)), Errno: posix.Errno(err)}, err
}
func (c localClient) ReadFile(ctx context.Context, p string) ([]byte, executor.OpResult, error) {
	b, err := os.ReadFile(filepath.Join(c.dir, p))
	return b, executor.OpResult{Bytes: int64(len(b)), Errno: posix.Errno(err)}, err
}
func (c localClient) Remove(ctx context.Context, p string) (executor.OpResult, error) {
	err := os.Remove(filepath.Join(c.dir, p))
	return executor.OpResult{Errno: posix.Errno(err)}, err
}
func (c localClient) Exists(ctx context.Context, p string) (bool, executor.OpResult, error) {
	_, err := os.Stat(filepath.Join(c.dir, p))
	return err == nil, executor.OpResult{}, nil
}

type corruptingClient struct{ Client }

func (c corruptingClient) ReadFile(ctx context.Context, p string) ([]byte, executor.OpResult, error) {
	b, r, e := c.Client.ReadFile(ctx, p)
	if e == nil && len(b) > 0 {
		b[0] ^= 1
	}
	return b, r, e
}
func TestSmoke(t *testing.T) {
	testCase, ok := Lookup("fs.smoke")
	if !ok {
		t.Fatal("smoke case missing")
	}
	for _, corrupt := range []bool{false, true} {
		c := Client(localClient{t.TempDir()})
		if corrupt {
			c = corruptingClient{c}
		}
		l, _ := check.New(testCase.Spec)
		_ = Smoke(context.Background(), &CaseContext{Client: c, Checks: l, Seed: 1})
		want := report.Pass
		if corrupt {
			want = report.Fail
		}
		if got := l.Finish(); got.Status != want {
			t.Fatalf("corrupt=%t got=%+v", corrupt, got)
		}
	}
}
