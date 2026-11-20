package cases

import (
	"context"
	"dingofs-test/internal/executor"
	"fmt"
)

// virtualBoundaryClient supplies the expensive file observations for the
// generic YAML/handler contract test; actual I/O is covered by POSIX tests.
type virtualBoundaryClient struct{ localMetadata }

func (v virtualBoundaryClient) plan(name string) (boundaryPlan, error) {
	for _, p := range boundaryPlans() {
		if p.name == name {
			return p, nil
		}
	}
	return boundaryPlan{}, fmt.Errorf("unknown boundary file %s", name)
}
func (v virtualBoundaryClient) WriteFileSyncOpen(_ context.Context, name string, data []byte) (executor.OpResult, error) {
	return executor.OpResult{Bytes: int64(len(data))}, nil
}
func (v virtualBoundaryClient) ReleaseFile(context.Context) (executor.OpResult, error) {
	return executor.OpResult{}, nil
}
func (v virtualBoundaryClient) WriteAtSync(_ context.Context, name string, offset int64, data []byte) (executor.OpResult, error) {
	return executor.OpResult{Bytes: int64(len(data))}, nil
}
func (v virtualBoundaryClient) TruncateSync(context.Context, string, int64) (executor.OpResult, error) {
	return executor.OpResult{}, nil
}
func (v virtualBoundaryClient) Stat(_ context.Context, name string) (executor.FileMetadata, executor.OpResult, error) {
	p, err := v.plan(name)
	return executor.FileMetadata{Size: p.size}, executor.OpResult{}, err
}
func (v virtualBoundaryClient) DigestFile(_ context.Context, name string) (string, int64, executor.OpResult, error) {
	p, err := v.plan(name)
	if err != nil {
		return "", 0, executor.OpResult{}, err
	}
	claim := p.expected()
	return claim.SHA256, claim.Size, executor.OpResult{Bytes: claim.Size}, nil
}
func (v virtualBoundaryClient) ReadAt(_ context.Context, name string, offset int64, size int) ([]byte, executor.OpResult, error) {
	p, err := v.plan(name)
	if err != nil {
		return nil, executor.OpResult{}, err
	}
	var out []byte
	for i := 0; i < size && offset+int64(i) < p.size; i++ {
		b := p.base
		if p.overwrite && offset+int64(i) >= p.offset && offset+int64(i) < p.offset+4096 {
			b = p.patch
		}
		out = append(out, b)
	}
	return out, executor.OpResult{Bytes: int64(len(out))}, nil
}
