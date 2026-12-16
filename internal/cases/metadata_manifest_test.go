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
			writer.manifest = executor.ManifestSummary{Entries: 1, Files: 1, SHA256: strings.Repeat("a", 64)}
			reader.manifest = writer.manifest
			ledger := semanticsLedger(t, "writer-created", "writer-manifest", "reader-manifest")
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
