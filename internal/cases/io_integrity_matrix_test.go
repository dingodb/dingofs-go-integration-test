package cases

import (
	"context"
	"crypto/sha256"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"encoding/hex"
	"fmt"
	"testing"
)

type ioPatternFixture struct {
	localClient
	digests map[string]string
	sizes   map[string]int64
}

func (f *ioPatternFixture) WriteIOPattern(_ context.Context, p string, size int64, seed uint64, pattern string) (string, int64, executor.OpResult, error) {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%d:%d:%s", size, seed, pattern)))
	d := hex.EncodeToString(sum[:])
	f.digests[p] = d
	f.sizes[p] = size
	return d, size, executor.OpResult{Bytes: size}, nil
}
func (f *ioPatternFixture) DigestFile(_ context.Context, p string) (string, int64, executor.OpResult, error) {
	return f.digests[p], f.sizes[p], executor.OpResult{Bytes: f.sizes[p]}, nil
}
func (f *ioPatternFixture) WriteAtSync(context.Context, string, int64, []byte) (executor.OpResult, error) {
	return executor.OpResult{}, nil
}
func (f *ioPatternFixture) TruncateSync(context.Context, string, int64) (executor.OpResult, error) {
	return executor.OpResult{}, nil
}
func (f *ioPatternFixture) ReadAt(context.Context, string, int64, int) ([]byte, executor.OpResult, error) {
	return nil, executor.OpResult{}, nil
}

func TestIOIntegrityMatrixHandlersExist(t *testing.T) {
	for _, tc := range []struct {
		id     string
		run    Handler
		checks []string
	}{{"io.block_size_integrity_matrix", BlockSizeIntegrityMatrix, []string{"all-block-sizes", "repeatable"}}, {"io.random_sequential_pattern_matrix", RandomSequentialPatternMatrix, []string{"all-patterns", "repeatable"}}} {
		t.Run(tc.id, func(t *testing.T) {
			ledger, _ := check.New(check.Spec{Required: tc.checks})
			f := &ioPatternFixture{localClient: localClient{t.TempDir()}, digests: map[string]string{}, sizes: map[string]int64{}}
			ctx := &CaseContext{Client: f, Reader: f, WriterBoundary: f, ReaderBoundary: f, Checks: ledger, Seed: 7}
			if err := tc.run(context.Background(), ctx); err != nil || ledger.Finish().Status != report.Pass {
				t.Fatalf("result=%+v err=%v", ledger.Finish(), err)
			}
		})
	}
}
