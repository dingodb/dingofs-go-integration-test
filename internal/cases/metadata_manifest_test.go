package cases

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

type manifestProbe struct {
	*semanticsClient
	entered chan struct{}
	peer    chan struct{}
	failure error
}

func (p *manifestProbe) BuildManifest(ctx context.Context, path string) (executor.ManifestSummary, executor.OpResult, error) {
	close(p.entered)
	select {
	case <-p.peer:
	case <-ctx.Done():
		return executor.ManifestSummary{}, executor.OpResult{}, ctx.Err()
	}
	if p.failure != nil {
		return executor.ManifestSummary{}, executor.OpResult{}, p.failure
	}
	return p.semanticsClient.BuildManifest(ctx, path)
}

func TestManifestScansOverlapAndJoin(t *testing.T) {
	writerErr, readerErr := errors.New("writer errored"), errors.New("reader errored")
	for _, test := range []struct {
		name           string
		writer, reader error
	}{
		{"success", nil, nil},
		{"writer", writerErr, nil},
		{"reader", nil, readerErr},
		{"both", writerErr, readerErr},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			a, b := make(chan struct{}), make(chan struct{})
			writer := &manifestProbe{newSemanticsClient(), a, b, test.writer}
			reader := &manifestProbe{newSemanticsClient(), b, a, test.reader}
			writer.manifest, _ = plannedManifest(0, "manifest", 1)
			writer.manifest.SHA256 = strings.Repeat("a", 64)
			reader.manifest = writer.manifest
			ledger := semanticsLedger(t, "writer-created", "writer-manifest", "reader-manifest", "metadata-match")
			err := MetadataCrossClientManifest(ctx, &CaseContext{
				Client: writer, Reader: reader, Checks: ledger, parameters: map[string]string{"entry_count": "1"},
			})
			if ctx.Err() != nil || errors.Is(err, writerErr) != (test.writer != nil) || errors.Is(err, readerErr) != (test.reader != nil) {
				t.Fatalf("incomplete scans or missing role error: %v", err)
			}
			if test.writer == nil && test.reader == nil && (err != nil || ledger.Finish().Status != report.Pass) {
				t.Fatalf("manifest check failed: %v", err)
			}
		})
	}
}

func TestManifestIndependentOracle(t *testing.T) {
	m, err := plannedManifest(12, "manifest", 513)
	if err != nil {
		t.Fatal(err)
	}
	m.SHA256 = strings.Repeat("a", 64)
	if len(m.ContentSegments) != 2 {
		t.Fatal("missing trailing segment")
	}
	both := m
	both.ContentSegments = append([]string(nil), m.ContentSegments...)
	both.ContentSegments[1] = strings.Repeat("0", 64)
	for _, role := range []string{"writer", "reader"} {
		if err := checkPlannedManifest(role, both, m); err == nil || !strings.Contains(err.Error(), "f-00512") {
			t.Fatalf("same corruption on both sides accepted: %v", err)
		}
	}
}
