package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"go.yaml.in/yaml/v3"
	"os"
	"testing"
	"testing/fstest"
)

type parameterRecordingClient struct {
	localClient
	names   []string
	sizes   []int
	corrupt bool
}

func (c *parameterRecordingClient) WriteFile(ctx context.Context, name string, data []byte) (executor.OpResult, error) {
	c.names = append(c.names, name)
	c.sizes = append(c.sizes, len(data))
	return c.localClient.WriteFile(ctx, name, data)
}
func (c *parameterRecordingClient) ReadFile(ctx context.Context, name string) ([]byte, executor.OpResult, error) {
	b, r, e := c.localClient.ReadFile(ctx, name)
	if c.corrupt && len(b) > 0 {
		b[0] ^= 1
	}
	return b, r, e
}
func parameterDataCase(t *testing.T, id, path string, params map[string]string) Case {
	t.Helper()
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	d, e := ParseDefinition(path, b)
	if e != nil {
		t.Fatal(e)
	}
	d.Parameters = params

	b, e = yaml.Marshal(d)
	if e != nil {
		t.Fatal(e)
	}
	cs, e := LoadCatalog(fstest.MapFS{"definitions/fs/case.yaml": {Data: b}}, map[string]Registration{id: registrations[id]})
	if e != nil {
		t.Fatal(e)
	}
	return cs[0]
}
func TestDataParametersDriveSmokeAndOverwrite(t *testing.T) {
	for _, tc := range []struct {
		id, path string
		versions int
	}{{"fs.smoke", "definitions/fs/smoke.yaml", 1}, {"data.overwrite", "definitions/data/overwrite.yaml", 2}} {
		t.Run(tc.id, func(t *testing.T) {
			c := parameterDataCase(t, tc.id, tc.path, map[string]string{"filename": "custom.bin", "version_size": "12345"})
			client := &parameterRecordingClient{localClient: localClient{t.TempDir()}}
			ledger, e := check.New(c.Spec)
			if e != nil {
				t.Fatal(e)
			}
			if e = c.Run(context.Background(), &CaseContext{Client: client, Checks: ledger, Seed: 19}); e != nil {
				t.Fatal(e)
			}
			if len(client.names) != tc.versions {
				t.Fatalf("writes=%v", client.names)
			}
			for i := range client.names {
				if client.names[i] != "custom.bin" || client.sizes[i] != 12345 {
					t.Fatalf("actual writes: %v %v", client.names, client.sizes)
				}
			}
			r := ledger.Finish()
			if r.Status != report.Pass || r.VerifiedBytes != int64(tc.versions*12345) {
				t.Fatalf("coverage: spec=%+v result=%+v", c.Spec, r)
			}
		})
	}
}
func TestDataParametersStillRejectCorruption(t *testing.T) {
	c := parameterDataCase(t, "fs.smoke", "definitions/fs/smoke.yaml", map[string]string{"filename": "custom.bin", "version_size": "12345"})
	ledger, _ := check.New(c.Spec)
	client := &parameterRecordingClient{localClient: localClient{t.TempDir()}, corrupt: true}
	err := c.Run(context.Background(), &CaseContext{Client: client, Checks: ledger, Seed: 19})
	if err == nil || ledger.Finish().Status != report.Fail {
		t.Fatal("corrupt parameterized read accepted")
	}
}

func TestDataParametersMutationCoverage(t *testing.T) {
	tests := []struct {
		id     string
		params map[string]string
		bytes  int64
	}{
		{"data.append_visibility", map[string]string{"filename": "custom.bin", "initial_size": "4096", "append_size": "3072"}, 11264},
		{"data.truncate_append_visibility", map[string]string{"filename": "custom.bin", "initial_size": "8192", "rewrite_size": "2048", "append_size": "1024"}, 13312},
		{"data.truncate_visibility", map[string]string{"filename": "custom.bin", "initial_size": "8192", "truncated_size": "2049"}, 10241},
		{"data.truncate_extend_zero_fill", map[string]string{"filename": "custom.bin", "initial_size": "2048", "extended_size": "8193"}, 10241},
		{"data.close_to_open_shrink_visibility", map[string]string{"filename": "custom.bin", "version_sizes": "8192,4096,1024"}, 13312},
		{"data.close_to_open_extend_visibility", map[string]string{"filename": "custom.bin", "version_sizes": "1024,4096,8192"}, 13312},
		{"data.close_to_open_append_visibility", map[string]string{"filename": "custom.bin", "version_sizes": "1024,4096,8192"}, 13312},
		{"data.close_to_open_overwrite_visibility", map[string]string{"filename": "custom.bin", "version_size": "8192"}, 24576},
		{"data.fsync_visibility", map[string]string{"filename": "custom.bin", "version_size": "8192"}, 8192},
		{"data.close_to_open_visibility", map[string]string{"filename": "custom.bin", "version_size": "8192"}, 8192},
		{"data.remount_persistence", map[string]string{"filename": "custom.bin", "version_size": "8192"}, 16384},
		{"data.fsync_crash_recovery", map[string]string{"filename": "custom.bin", "version_size": "8192"}, 8192},
	}
	for _, tc := range tests {
		t.Run(tc.id, func(t *testing.T) {
			original, _ := Lookup(tc.id)
			c := parameterDataCase(t, tc.id, original.Definition.SourcePath, tc.params)
			ledger, _ := check.New(c.Spec)
			ctx := successfulCaseContext(t, tc.id, ledger)
			if e := c.Run(context.Background(), ctx); e != nil {
				t.Fatal(e)
			}
			r := ledger.Finish()
			if r.Status != report.Pass || r.VerifiedBytes != tc.bytes {
				t.Fatalf("expected %d bytes, spec=%+v result=%+v", tc.bytes, c.Spec, r)
			}
		})
	}
}
func TestDataParametersRejectInvalidRelationships(t *testing.T) {
	for _, tc := range []struct {
		id     string
		params map[string]string
	}{
		{"fs.smoke", map[string]string{"filename": "../escape", "version_size": "1KiB"}},
		{"fs.smoke", map[string]string{"filename": "x", "version_size": "17MiB"}},
		{"data.truncate_visibility", map[string]string{"filename": "x", "initial_size": "1KiB", "truncated_size": "2KiB"}},
		{"data.truncate_extend_zero_fill", map[string]string{"filename": "x", "initial_size": "2KiB", "extended_size": "1KiB"}},
		{"data.append_visibility", map[string]string{"filename": "x", "initial_size": "16MiB", "append_size": "1"}},
		{"data.close_to_open_append_visibility", map[string]string{"filename": "x", "version_sizes": "1KiB,512,2KiB"}},
		{"data.close_to_open_chunk_visibility", map[string]string{"filename": "x", "version_sizes": "1KiB,1KiB,1KiB"}},
	} {
		t.Run(tc.id+tc.params["filename"], func(t *testing.T) {
			d := CaseDefinition{ID: tc.id, Parameters: tc.params}
			if handled, e := validateDataParameters(d); !handled || e == nil {
				t.Fatalf("invalid parameters accepted: %+v", tc)
			}
		})
	}
}

func TestPatternMatrixFileSizeWithFixedPatterns(t *testing.T) {
	for _, tc := range []struct {
		name   string
		params map[string]string
		valid  bool
	}{
		{"size-only", map[string]string{"file_size": "2MiB"}, true},
		{"legacy-full-matrix", map[string]string{"file_size": "2MiB", "patterns": "sequential,reverse,random,overlap"}, true},
		{"incomplete-matrix", map[string]string{"file_size": "2MiB", "patterns": "sequential"}, false},
		{"oversized", map[string]string{"file_size": "65MiB"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := CaseDefinition{ID: "io.random_sequential_pattern_matrix", Parameters: tc.params}
			handled, err := validateDataParameters(d)
			if !handled || (err == nil) != tc.valid {
				t.Fatalf("handled=%t err=%v, want valid=%t", handled, err, tc.valid)
			}
		})
	}
}

func TestDataParametersRespectBackendLimits(t *testing.T) {
	for _, params := range []map[string]string{
		{"filename": "x", "version_sizes": "1MiB,2MiB,3MiB"},
		{"filename": "x", "version_sizes": "64MiB,65MiB,66MiB"},
	} {
		d := CaseDefinition{ID: "data.close_to_open_append_visibility", Parameters: params}
		if _, e := validateDataParameters(d); e == nil {
			t.Fatalf("backend-rejected append accepted: %v", params)
		}
	}
	for _, params := range []map[string]string{
		{"initial_size": "66MiB", "overwrite_offsets": "64MiB-1,64MiB,64MiB+1", "overwrite_size": "4KiB", "truncate_sizes": "64MiB-1,64MiB,64MiB+1"},
		{"initial_size": "64MiB+64KiB", "overwrite_offsets": "64MiB-1,64MiB,64MiB+1", "overwrite_size": "8KiB", "truncate_sizes": "64MiB-1,64MiB,64MiB+1"},
	} {
		d := CaseDefinition{ID: "data.chunk_boundary_partial_overwrite", Parameters: params}
		if _, e := validateDataParameters(d); e == nil {
			t.Fatalf("backend-rejected boundary parameters accepted: %v", params)
		}
	}
}

// With no aggregate byte threshold, each content check must still reject
// shortened data and a complete but incorrect generation independently.
type parameterInvalidReadClient struct {
	Client
	mode string
}

func (c parameterInvalidReadClient) ReadFile(ctx context.Context, path string) ([]byte, executor.OpResult, error) {
	data, result, err := c.Client.ReadFile(ctx, path)
	if err != nil {
		return data, result, err
	}
	switch c.mode {
	case "truncated":
		data = data[:len(data)-1]
	case "wrong-version":
		data, err = check.Payload(19, path, 2, 0, len(data))
	}
	result.Bytes = int64(len(data))
	return data, result, err
}

func TestParameterizedReadRejectsTruncationAndWrongVersion(t *testing.T) {
	for _, mode := range []string{"truncated", "wrong-version"} {
		t.Run(mode, func(t *testing.T) {
			c := parameterDataCase(t, "fs.smoke", "definitions/fs/smoke.yaml", map[string]string{"filename": "chosen.bin", "version_size": "12345"})
			ledger, err := check.New(c.Spec)
			if err != nil {
				t.Fatal(err)
			}
			client := parameterInvalidReadClient{Client: localClient{t.TempDir()}, mode: mode}
			err = c.Run(context.Background(), &CaseContext{Client: client, Checks: ledger, Seed: 19})
			result := ledger.Finish()
			if err == nil || result.Status != report.Fail {
				t.Fatalf("invalid read accepted: err=%v result=%+v", err, result)
			}
			contentFailed := false
			for _, check := range result.Checks {
				if check.Key == "content/v1" && !check.Passed {
					contentFailed = true
				}
			}
			if !contentFailed {
				t.Fatalf("content check did not detect %s: %+v", mode, result.Checks)
			}
		})
	}
}
