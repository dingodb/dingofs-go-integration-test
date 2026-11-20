package cases

import (
	"bytes"
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type unpublishedVersionReader struct {
	Client
	future       []byte
	reads        atomic.Int32
	observations *[]report.VisibilityObservation
}

func baselineVisibilityConfirmed(observations *[]report.VisibilityObservation) bool {
	if observations == nil || len(*observations) < 2 {
		return false
	}
	items := *observations
	return items[len(items)-1].Phase == "baseline" && items[len(items)-1].Elapsed-items[0].Elapsed >= visibilityStabilityPeriod
}

func (r *unpublishedVersionReader) ReadFile(ctx context.Context, path string) ([]byte, executor.OpResult, error) {
	data, result, err := r.Client.ReadFile(ctx, path)
	if baselineVisibilityConfirmed(r.observations) && r.reads.Add(1) == 1 && err == nil && result.Errno == 0 {
		// The first concurrent read precedes reader readiness and every rename.
		return r.future, executor.OpResult{Bytes: int64(len(r.future))}, nil
	}
	return data, result, err
}

func TestRenameOverwriteRejectsUnpublishedVersion(t *testing.T) {
	testCase, _ := Lookup("meta.rename_overwrite_atomicity")
	base := localMetadata{localClient{t.TempDir()}}
	future, err := check.Payload(7, "rename-overwrite", 200, 0, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	var observations []report.VisibilityObservation
	reader := &unpublishedVersionReader{Client: base, future: future, observations: &observations}
	ledger, err := check.New(testCase.Spec)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	err = testCase.Run(ctx, &CaseContext{Client: base, Reader: reader, WriterRenameReplace: base, Checks: ledger, Seed: 7, ConsistencyContract: "close-to-open", Observations: &observations})
	result := ledger.Finish()
	if err == nil || !strings.Contains(err.Error(), "unpublished version") || result.Status != report.Fail {
		t.Fatalf("unpublished version accepted: err=%v status=%s checks=%+v", err, result.Status, result.Checks)
	}
}

type overlappingPublicationClient struct {
	localMetadata
	reads                            atomic.Int32
	stages, renames                  int
	reading, published, readObserved chan struct{}
	inFlightData                     []byte
	observations                     *[]report.VisibilityObservation
}

func (c *overlappingPublicationClient) WriteFile(ctx context.Context, path string, data []byte) (executor.OpResult, error) {
	if path == "staged" {
		c.stages++
		if c.stages == 1 {
			// The reader must start before the first rename request is issued.
			select {
			case <-c.reading:
			case <-ctx.Done():
				return executor.OpResult{}, ctx.Err()
			}
		}
	}
	return c.localMetadata.WriteFile(ctx, path, data)
}

func (c *overlappingPublicationClient) ReadFile(ctx context.Context, path string) ([]byte, executor.OpResult, error) {
	if !baselineVisibilityConfirmed(c.observations) {
		return c.localMetadata.ReadFile(ctx, path)
	}
	read := c.reads.Add(1)
	if read == 3 {
		// Reaching the next read proves version 1 was accepted before rename replied.
		close(c.readObserved)
	}
	if read != 2 {
		return c.localMetadata.ReadFile(ctx, path)
	}
	close(c.reading)
	select {
	case <-c.published:
	case <-ctx.Done():
		return nil, executor.OpResult{}, ctx.Err()
	}
	data, result, err := c.localMetadata.ReadFile(ctx, path)
	c.inFlightData = data
	return data, result, err
}

func (c *overlappingPublicationClient) RenameReplace(ctx context.Context, oldName, newName string) (executor.OpResult, error) {
	c.renames++
	result, err := c.localMetadata.RenameReplace(ctx, oldName, newName)
	if c.renames == 1 {
		close(c.published)
		// The reader observes the new file before this rename response returns.
		select {
		case <-c.readObserved:
		case <-ctx.Done():
			return result, ctx.Err()
		}
	}
	return result, err
}

func TestRenameOverwriteAllowsInFlightVersion(t *testing.T) {
	testCase, _ := Lookup("meta.rename_overwrite_atomicity")
	client := &overlappingPublicationClient{localMetadata: localMetadata{localClient{t.TempDir()}}, reading: make(chan struct{}), published: make(chan struct{}), readObserved: make(chan struct{})}
	var observations []report.VisibilityObservation
	client.observations = &observations
	ledger, err := check.New(testCase.Spec)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	err = testCase.Run(ctx, &CaseContext{Client: client, Reader: client, WriterRenameReplace: client, Checks: ledger, Seed: 7, ConsistencyContract: "close-to-open", Observations: &observations})
	if result := ledger.Finish(); err != nil || result.Status != report.Pass {
		t.Fatalf("overlapping publication rejected: err=%v status=%s checks=%+v", err, result.Status, result.Checks)
	}
	want, err := check.Payload(7, "rename-overwrite", 1, 0, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(client.inFlightData, want) {
		t.Fatal("fixture did not observe version 1 before the rename response")
	}
}

type atomicityReader struct {
	Client
	corrupt      bool
	reads        atomic.Int32
	observations *[]report.VisibilityObservation
}

func (r *atomicityReader) ReadFile(ctx context.Context, path string) ([]byte, executor.OpResult, error) {
	data, result, err := r.Client.ReadFile(ctx, path)
	if r.corrupt && path == "target" && result.Errno == 0 && len(data) > 0 && baselineVisibilityConfirmed(r.observations) {
		data[0] ^= 1
	}
	return data, result, err
}

func TestRenameOverwriteAtomicity(t *testing.T) {
	for _, tc := range []struct {
		name    string
		corrupt bool
		want    report.Status
	}{
		{"complete versions", false, report.Pass},
		{"mixed version", true, report.Fail},
	} {
		t.Run(tc.name, func(t *testing.T) {
			testCase, ok := Lookup("meta.rename_overwrite_atomicity")
			if !ok {
				t.Fatal("case missing")
			}
			base := localMetadata{localClient{t.TempDir()}}
			ledger, err := check.New(testCase.Spec)
			if err != nil {
				t.Fatal(err)
			}
			reader := &atomicityReader{Client: base, corrupt: tc.corrupt}
			var observations []report.VisibilityObservation
			reader.observations = &observations
			err = testCase.Run(context.Background(), &CaseContext{
				Client: base, Reader: reader,
				WriterMetadata: base, WriterRenameReplace: base, Checks: ledger, Seed: 7,
				ConsistencyWindow: time.Second, ConsistencyContract: "close-to-open",
				Observations: &observations,
			})
			result := ledger.Finish()
			if result.Status != tc.want || (err != nil) != tc.corrupt {
				t.Fatalf("status=%s err=%v checks=%+v", result.Status, err, result.Checks)
			}
			if !tc.corrupt {
				if result.VerifiedBytes != 2*1024*1024 {
					t.Fatalf("baseline and final content accounting = %d, want 2 MiB", result.VerifiedBytes)
				}
				found := false
				for _, observation := range observations {
					if observation.Phase == "concurrent-read" {
						found = true
						break
					}
				}
				if !found {
					t.Fatal("missing concurrent read evidence")
				}
			}
		})
	}
}
