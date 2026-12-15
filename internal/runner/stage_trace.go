package runner

import (
	"context"
	"dingofs-test/internal/drivers/dingofs"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"slices"
	"time"
)

type stageTrace struct {
	inspector *dingofs.StageInspector
	evidence  []report.StageFileEvidence
}

func (t *stageTrace) close() {
	if t.inspector != nil {
		t.inspector.Close()
	}
}
func (t *stageTrace) capture(ctx context.Context, ep executor.RemoteEndpoint, r environment.Resource, phase string) (*dingofs.StageFiles, error) {
	var err error
	var snapshot *dingofs.StageFiles
	ev := report.StageFileEvidence{Phase: phase, HostID: r.HostID, StartToken: r.StartToken, PID: r.PID, CacheDir: r.CacheDir, At: time.Now().UTC()}
	if t.inspector == nil {
		t.inspector, err = dingofs.OpenStageInspector(ctx, ep)
	}
	if err == nil {
		snapshot, err = t.inspector.Snapshot(ctx, r)
	}
	if err != nil {
		ev.Error = err.Error()
	} else {
		ev.At, ev.Pending, ev.Uploaded = snapshot.At, snapshot.Pending, snapshot.Uploaded
	}
	t.evidence = append(t.evidence, ev)
	return snapshot, err
}
func selectStageKeys(keys, other []string, common bool) []string {
	var result []string
	for _, k := range keys {
		if slices.Contains(other, k) == common {
			result = append(result, k)
		}
	}
	return result
}

// Empty stage metrics on their own cannot distinguish drain from bypass.
func confirmedStageUpload(before []string, after *dingofs.StageFiles) bool {
	return after != nil && len(after.Pending) == 0 && len(selectStageKeys(after.Uploaded, before, false)) > 0
}
