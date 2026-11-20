package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"go.yaml.in/yaml/v3"
	"os"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func TestMetadataYAMLParametersDriveExecution(t *testing.T) {
	b, err := os.ReadFile("definitions/metadata/negative_dentry_create_publish.yaml")
	if err != nil {
		t.Fatal(err)
	}
	b = []byte(strings.ReplaceAll(strings.ReplaceAll(string(b), "version_size: 1MiB", "version_size: 2KiB"), "filename: published", "filename: chosen"))
	catalog, err := LoadCatalog(fstest.MapFS{"definitions/metadata/case.yaml": &fstest.MapFile{Data: b}}, map[string]Registration{"meta.negative_dentry_create_publish": registrations["meta.negative_dentry_create_publish"]})
	if err != nil {
		t.Fatal(err)
	}
	c := catalog[0]
	ledger, _ := check.New(c.Spec)
	base := localMetadata{localClient{t.TempDir()}}
	recorded := &metadataParameterRecorder{Client: base}
	ctx := &CaseContext{Client: recorded, Reader: base, WriterMetadata: base, ReaderMetadata: base, Checks: ledger, Seed: 7, ConsistencyWindow: time.Second, ConsistencyContract: "close-to-open"}
	if err := c.Run(context.Background(), ctx); err != nil {
		t.Fatal(err)
	}
	if recorded.path != "chosen" || recorded.size != 2048 {
		t.Fatalf("write path=%q size=%d", recorded.path, recorded.size)
	}
	if result := ledger.Finish(); result.Status != report.Pass || result.VerifiedBytes != 2048 {
		t.Fatalf("result=%+v", result)
	}
}

func TestMetadataNonDefaultParameters(t *testing.T) {
	tests := []struct {
		id     string
		params map[string]string
		bytes  int64
	}{
		{"meta.rename_visibility", map[string]string{"source": "from", "destination": "to", "version_size": "3KiB"}, 6144},
		{"meta.negative_dentry_rename_publish", map[string]string{"source": "from", "destination": "to", "version_size": "3KiB"}, 3072},
		{"meta.rename_recreate_old_visibility", map[string]string{"source": "from", "destination": "to", "v1_size": "1KiB", "v2_size": "2KiB"}, 5120},
		{"meta.batch_namespace_visibility", map[string]string{"file_count": "5", "rename_count": "2", "file_size": "1KiB"}, 7168},
		{"meta.directory_tree_rename_visibility", map[string]string{"source": "from", "destination": "to", "file_sizes": "1KiB,2KiB,3KiB"}, 12288},
		{"meta.deep_path_functionality", map[string]string{"depth": "3", "source": "from", "renamed": "to", "final": "last", "leaf": "item"}, 162},
		{"meta.single_dir_create_visibility", map[string]string{"directory": "chosen", "file_count": "3"}, 156},
	}
	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			original, _ := Lookup(tt.id)
			d := original.Definition
			d.Parameters = tt.params

			data, err := yaml.Marshal(d)
			if err != nil {
				t.Fatal(err)
			}
			loaded, err := LoadCatalog(fstest.MapFS{"definitions/metadata/case.yaml": &fstest.MapFile{Data: data}}, map[string]Registration{tt.id: registrations[tt.id]})
			if err != nil {
				t.Fatal(err)
			}
			testCase := loaded[0]
			ledger, err := check.New(testCase.Spec)
			if err != nil {
				t.Fatal(err)
			}
			ctx := successfulCaseContext(t, tt.id, ledger)
			if err := testCase.Run(context.Background(), ctx); err != nil {
				t.Fatal(err)
			}
			result := ledger.Finish()
			if result.Status != report.Pass || result.VerifiedBytes != tt.bytes {
				t.Fatalf("expected=%d result=%+v", tt.bytes, result)
			}
		})
	}
}

func TestMetadataParametersRejectInvalidInputs(t *testing.T) {
	tests := []struct{ id, key, value string }{
		{"meta.rename_visibility", "source", "../escape"},
		{"meta.rename_visibility", "source", "new"},
		{"meta.rename_visibility", "version_size", "0"},
		{"meta.rename_visibility", "version_szie", "2KiB"},
		{"meta.rename_overwrite_atomicity", "rounds", "10000"},
		{"meta.batch_namespace_visibility", "rename_count", "32"},
		{"meta.deep_path_functionality", "depth", "101"},
		{"meta.single_dir_create_visibility", "file_count", "1"},
		{"meta.directory_tree_rename_visibility", "file_sizes", "1KiB,2KiB"},
		{"meta.remote_cache_rename_overwrite_atomicity", "cache_quiet_period", "0s"},
	}
	for _, tt := range tests {
		t.Run(tt.id+"/"+tt.key, func(t *testing.T) {
			c, _ := Lookup(tt.id)
			c.Definition.Parameters[tt.key] = tt.value
			if _, err := validateMetadataParameters(c.Definition); err == nil {
				t.Fatal("invalid input accepted")
			}
		})
	}
}

type metadataParameterRecorder struct {
	Client
	path string
	size int
}

func (r *metadataParameterRecorder) WriteFile(ctx context.Context, path string, data []byte) (executor.OpResult, error) {
	r.path = path
	r.size = len(data)
	return r.Client.WriteFile(ctx, path, data)
}

type metadataParameterCorruption struct{ Client }

func (r metadataParameterCorruption) ReadFile(ctx context.Context, path string) ([]byte, executor.OpResult, error) {
	data, op, err := r.Client.ReadFile(ctx, path)
	if len(data) > 0 {
		data[0] ^= 0xff
	}
	return data, op, err
}

func TestMetadataParameterizedReadRejectsCorruption(t *testing.T) {
	c, _ := Lookup("meta.negative_dentry_create_publish")
	d := c.Definition
	d.Parameters = map[string]string{"filename": "chosen", "version_size": "2KiB"}

	data, err := yaml.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadCatalog(fstest.MapFS{"definitions/metadata/case.yaml": &fstest.MapFile{Data: data}}, map[string]Registration{d.ID: registrations[d.ID]})
	if err != nil {
		t.Fatal(err)
	}
	ledger, _ := check.New(loaded[0].Spec)
	base := localMetadata{localClient{t.TempDir()}}
	ctx := &CaseContext{Client: base, Reader: metadataParameterCorruption{base}, WriterMetadata: base, ReaderMetadata: base, Checks: ledger, Seed: 7, ConsistencyWindow: time.Second, ConsistencyContract: "close-to-open"}
	if err := loaded[0].Run(context.Background(), ctx); err == nil {
		t.Fatal("corrupted read accepted")
	}
	if result := ledger.Finish(); result.Status != report.Fail {
		t.Fatalf("result=%+v", result)
	}
}

func TestMetadataAtomicityParametersDriveVersions(t *testing.T) {
	original, _ := Lookup("meta.rename_overwrite_atomicity")
	d := original.Definition
	d.Parameters["rounds"] = "3"
	d.Parameters["version_size"] = "4KiB"

	data, err := yaml.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadCatalog(fstest.MapFS{"definitions/metadata/case.yaml": &fstest.MapFile{Data: data}}, map[string]Registration{d.ID: registrations[d.ID]})
	if err != nil {
		t.Fatal(err)
	}
	c := loaded[0]
	ledger, _ := check.New(c.Spec)
	client := &overlappingPublicationClient{localMetadata: localMetadata{localClient{t.TempDir()}}, reading: make(chan struct{}), published: make(chan struct{}), readObserved: make(chan struct{})}
	var observations []report.VisibilityObservation
	client.observations = &observations
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err = c.Run(ctx, &CaseContext{Client: client, Reader: client, WriterRenameReplace: client, Checks: ledger, Seed: 7, ConsistencyContract: "close-to-open", Observations: &observations})
	if result := ledger.Finish(); err != nil || result.Status != report.Pass || result.VerifiedBytes != 8192 || client.stages != 3 || len(client.inFlightData) != 4096 {
		t.Fatalf("err=%v stages=%d in-flight bytes=%d result=%+v", err, client.stages, len(client.inFlightData), result)
	}
}
