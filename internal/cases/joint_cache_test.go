package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"testing"
)

type corruptOutageRead struct {
	Client
	cache *cacheNodeFixture
}

func (c corruptOutageRead) ReadFile(ctx context.Context, p string) ([]byte, executor.OpResult, error) {
	b, r, e := c.Client.ReadFile(ctx, p)
	if c.cache.members["member1"].State == 3 && len(b) > 0 {
		b[0] ^= 1
	}
	return b, r, e
}
func TestJointCacheOutageHandler(t *testing.T) {
	c, ok := Lookup("cache.member_outage_read")
	if !ok {
		t.Fatal("joint outage case missing")
	}
	for _, corrupt := range []bool{false, true} {
		f := newCacheNodeFixture()
		_ = f.Start(context.Background(), "member1")
		ledger, _ := check.New(c.Spec)
		var client Client = localClient{t.TempDir()}
		if corrupt {
			client = corruptOutageRead{Client: client, cache: f}
		}
		err := c.Run(context.Background(), &CaseContext{Client: client, CacheControl: f, Checks: ledger, Seed: 7})
		result := ledger.Finish()
		if !corrupt && (err != nil || result.Status != report.Pass) {
			t.Fatalf("valid case: %v %+v", err, result)
		}
		if corrupt && (err == nil || result.Status == report.Pass) {
			t.Fatal("corrupted outage read passed")
		}
	}
}
