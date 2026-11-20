package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"testing"
)

type subdirView struct {
	*semanticsClient
	prefix string
}

func (s subdirView) path(name string) string {
	if s.prefix == "" {
		return name
	}
	return s.prefix + "/" + name
}
func (s subdirView) WriteFile(ctx context.Context, n string, b []byte) (executor.OpResult, error) {
	return s.semanticsClient.WriteFile(ctx, s.path(n), b)
}
func (s subdirView) ReadFile(ctx context.Context, n string) ([]byte, executor.OpResult, error) {
	return s.semanticsClient.ReadFile(ctx, s.path(n))
}
func (s subdirView) Remove(ctx context.Context, n string) (executor.OpResult, error) {
	return s.semanticsClient.Remove(ctx, s.path(n))
}
func (s subdirView) Exists(ctx context.Context, n string) (bool, executor.OpResult, error) {
	return s.semanticsClient.Exists(ctx, s.path(n))
}

func TestSubdirBidirectionalVisibility(t *testing.T) {
	shared := newSemanticsClient()
	full, sub := subdirView{shared, ""}, subdirView{shared, "scope"}
	ledger, _ := check.New(check.Spec{Required: []string{"full-created", "sub-read", "sub-created", "full-read", "full-overwrite", "sub-overwrite-read", "sub-removed", "full-absent"}})
	err := SubdirBidirectionalVisibility(context.Background(), &CaseContext{Client: full, Reader: sub, Checks: ledger})
	if err != nil || ledger.Finish().Status != report.Pass {
		t.Fatalf("err=%v result=%+v", err, ledger.Finish())
	}
}

func TestSubdirRemountPersistence(t *testing.T) {
	shared := newSemanticsClient()
	full, sub := subdirView{shared, ""}, subdirView{shared, "scope"}
	ledger, _ := check.New(check.Spec{Required: []string{"published", "before-remount", "remounted", "after-remount"}})
	err := SubdirRemountPersistence(context.Background(), &CaseContext{Client: full, Reader: sub, Checks: ledger, Remount: func(context.Context, []byte) (Client, bool, error) { return sub, true, nil }})
	if err != nil || ledger.Finish().Status != report.Pass {
		t.Fatalf("err=%v result=%+v", err, ledger.Finish())
	}
}
