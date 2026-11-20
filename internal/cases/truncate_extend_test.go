package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"syscall"
	"testing"
	"time"
)

const testExtendInitialSize = 1 << 20
const testExtendFinalSize = 8 << 20

type nonZeroExtendedReader struct{ Client }

type extraByteExtendedReader struct{ Client }

func (r extraByteExtendedReader) ReadFile(ctx context.Context, name string) ([]byte, executor.OpResult, error) {
	data, result, err := r.Client.ReadFile(ctx, name)
	if err == nil && len(data) == testExtendFinalSize {
		data = append(append([]byte(nil), data...), 0)
		result.Bytes++
	}
	return data, result, err
}

func (r nonZeroExtendedReader) ReadFile(ctx context.Context, name string) ([]byte, executor.OpResult, error) {
	data, result, err := r.Client.ReadFile(ctx, name)
	if err == nil && len(data) == testExtendFinalSize {
		data = append([]byte(nil), data...)
		data[testExtendInitialSize+123] = 1
	}
	return data, result, err
}

type brieflyStaleExtendedSize struct {
	localMetadata
	stale int
}

type absentExtendedStat struct{ localMetadata }

func (m absentExtendedStat) Stat(ctx context.Context, name string) (executor.FileMetadata, executor.OpResult, error) {
	meta, result, err := m.localMetadata.Stat(ctx, name)
	if result.Errno == 0 {
		result.Errno = int(syscall.ENOENT)
	}
	return meta, result, err
}

func (m *brieflyStaleExtendedSize) Stat(ctx context.Context, name string) (executor.FileMetadata, executor.OpResult, error) {
	meta, result, err := m.localMetadata.Stat(ctx, name)
	if result.Errno == 0 && m.stale > 0 {
		m.stale--
		meta.Size = testExtendInitialSize
	}
	return meta, result, err
}

func TestTruncateExtendZeroFill(t *testing.T) {
	testCase, ok := Lookup("data.truncate_extend_zero_fill")
	if !ok {
		t.Fatal("truncate extend case missing")
	}
	for _, tc := range []struct {
		name, contract                            string
		corrupt, extraByte, staleSize, absentStat bool
		want                                      report.Status
	}{
		{name: "valid", contract: "close-to-open", want: report.Pass},
		{name: "nonzero-extended-byte", contract: "close-to-open", corrupt: true, want: report.Fail},
		{name: "extra-byte-after-eof", contract: "close-to-open", extraByte: true, want: report.Fail},
		{name: "stale-size-first-observation", contract: "close-to-open", staleSize: true, want: report.Fail},
		{name: "stale-size-converges", contract: "bounded-convergence", staleSize: true, want: report.Pass},
		{name: "stat-reports-absent", contract: "close-to-open", absentStat: true, want: report.Fail},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base := localMetadata{localClient{t.TempDir()}}
			reader := Client(base)
			if tc.corrupt {
				reader = nonZeroExtendedReader{base}
			}
			if tc.extraByte {
				reader = extraByteExtendedReader{base}
			}
			metadata := MetadataClient(base)
			if tc.staleSize {
				metadata = &brieflyStaleExtendedSize{localMetadata: base, stale: 1}
			}
			if tc.absentStat {
				metadata = absentExtendedStat{base}
			}
			ledger, err := check.New(testCase.Spec)
			if err != nil {
				t.Fatal(err)
			}
			var observations []report.VisibilityObservation
			err = testCase.Run(context.Background(), &CaseContext{Client: base, Reader: reader, ReaderMetadata: metadata, WriterMutation: base, Checks: ledger, Seed: 4, ConsistencyWindow: 5 * time.Second, ConsistencyContract: tc.contract, Observations: &observations})
			result := ledger.Finish()
			if result.Status != tc.want || (err != nil) != (tc.want == report.Fail) {
				t.Fatalf("result=%+v err=%v", result, err)
			}
			if len(observations) == 0 {
				t.Fatal("visibility evidence missing")
			}
		})
	}
}
