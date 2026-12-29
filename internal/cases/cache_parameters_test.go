package cases

import (
	"context"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"os"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

type parameterCacheClient struct {
	*cacheFixture
	names []string
}

func (f *parameterCacheClient) WriteFile(ctx context.Context, name string, data []byte) (executor.OpResult, error) {
	f.names = append(f.names, name)
	return f.cacheFixture.WriteFile(ctx, name, data)
}
func (f *parameterCacheClient) ReadFileDirect(ctx context.Context, name string) ([]byte, executor.OpResult, error) {
	f.names = append(f.names, name)
	return f.cacheFixture.ReadFileDirect(ctx, name)
}
func (f *parameterCacheClient) Remove(ctx context.Context, name string) (executor.OpResult, error) {
	f.names = append(f.names, name)
	return f.cacheFixture.Remove(ctx, name)
}
func (f *parameterCacheClient) Exists(ctx context.Context, name string) (bool, executor.OpResult, error) {
	f.names = append(f.names, name)
	return f.cacheFixture.Exists(ctx, name)
}

func TestCacheYAMLParametersDriveExecution(t *testing.T) {
	raw, err := os.ReadFile("definitions/cache/remote_read.yaml")
	if err != nil {
		t.Fatal(err)
	}
	changed := strings.Replace(string(raw), "filename: payload, version_size: 64KiB", "filename: configured.bin, version_size: 8KiB", 1)
	catalog, err := LoadCatalog(fstest.MapFS{"definitions/cache/remote_read.yaml": &fstest.MapFile{Data: []byte(changed)}}, map[string]Registration{"cache.remote_read": registrations["cache.remote_read"]})
	if err != nil {
		t.Fatal(err)
	}
	for _, corrupt := range []bool{false, true} {
		t.Run(map[bool]string{false: "valid", true: "corrupt"}[corrupt], func(t *testing.T) {
			c := catalog[0]
			f := &parameterCacheClient{cacheFixture: &cacheFixture{stats: [][]byte{cacheMetrics(100, 1, 0, 0), cacheMetrics(100, 1, 0, 0), cacheMetrics(8292, 2, 0, 0)}}}
			if corrupt {
				f.corruptRead = 2
			}
			ledger, err := check.New(c.Spec)
			if err != nil {
				t.Fatal(err)
			}
			err = c.Run(context.Background(), &CaseContext{Client: f, Cache: f, Checks: ledger, CacheEvidence: &cachepath.Evidence{}, CacheQuietPeriod: time.Millisecond})
			if len(f.payload) != 8192 {
				t.Fatalf("YAML size ignored: wrote %d bytes", len(f.payload))
			}
			for _, name := range f.names {
				if name != "configured.bin" {
					t.Fatalf("YAML name ignored: %q", name)
				}
			}
			got := ledger.Finish()
			if corrupt {
				if err == nil || got.Status != report.Fail {
					t.Fatalf("corrupt parameterized payload accepted: err=%v result=%+v", err, got)
				}
				return
			}
			if err != nil || got.Status != report.Pass || got.VerifiedBytes != 16384 {
				t.Fatalf("dynamic verification mismatch: err=%v result=%+v", err, got)
			}
		})
	}
}

// Every cache variant must continue to satisfy its fixed check contract when
// the input data size changes; reported verified bytes reflect the planned reads.
func TestCacheVariantsUseParameterizedPayloads(t *testing.T) {
	for _, original := range Catalog() {
		// Joint cases use phase evidence and have their own parameter/contract tests.
		if original.Execution.JointMode != "" {
			continue
		}
		if !strings.HasPrefix(original.ID, "cache.") || original.ID == "meta.remote_cache_rename_overwrite_atomicity" {
			continue
		}
		t.Run(original.ID, func(t *testing.T) {
			raw, err := os.ReadFile(original.Definition.SourcePath)
			if err != nil {
				t.Fatal(err)
			}
			changed := strings.NewReplacer("filename: payload", "filename: custom.bin", "version_size: 64KiB", "version_size: 8KiB").Replace(string(raw))
			if original.ID == "cache.local_expire_refill" {
				changed = strings.Replace(changed, "8MiB", "8KiB", 1)
			}
			if IsLocalHotCase(original.ID) {
				changed = strings.NewReplacer("8MiB", "32KiB", "6MiB", "24KiB", "4MiB", "16KiB", "3MiB", "12KiB").Replace(changed)
			}
			catalog, err := LoadCatalog(fstest.MapFS{original.Definition.SourcePath: &fstest.MapFile{Data: []byte(changed)}}, map[string]Registration{original.ID: registrations[original.ID]})
			if err != nil {
				t.Fatal(err)
			}
			c := catalog[0]
			ledger, err := check.New(c.Spec)
			if err != nil {
				t.Fatal(err)
			}
			ctx := sizedCaseContext(t, c.ID, ledger, 8192)
			err = c.Run(context.Background(), ctx)
			result := ledger.Finish()
			if err != nil || result.Status != report.Pass {
				t.Fatalf("parameterized variant failed: err=%v result=%+v", err, result)
			}
			expected := int64(16384)
			switch original.ID {
			case "cache.local_expire_refill":
				expected = 4 * 8192
			case "cache.writeback_hot_mutation":
				expected = 10 * 8192
			case "cache.writeback_suffix":
				expected = 6 * 8192
			case "cache.local_hot_overwrite", "cache.local_hot_append", "cache.local_hot_truncate", "cache.local_hot_rename_recreate", "cache.local_hot_unlink_recreate":
				old, _ := parseParameterSize(c.Definition.Parameters["version_size"])
				next, _ := parseParameterSize(c.Definition.Parameters["updated_size"])
				expected = int64(2 * (old + next))
				if original.ID == "cache.local_hot_rename_recreate" {
					expected += int64(2 * old)
				}
			case "cache.no_cache_read":
				expected = 8192
			case "cache.member_outage_overwrite_visibility", "cache.member_outage_read", "data.remote_cache_overwrite_visibility", "cache.local_stage_remote_fill_true_writeback_read":
				expected = 24576
			case "cache.layered_peer_handoff":
				expected = 6 * 8192
			case "cache.remote_group_isolation", "cache.remote_peer_handoff":
				expected = 3 * 8192
			case "cache.remote_path_isolation", "cache.layered_path_isolation":
				expected = 5 * 8192
			case "cache.refresh_remote_cycles", "cache.refresh_layered_cycles":
				expected = 2 * (4*8192 + 4096)
			case "cache.refresh_local_cycles":
				expected = 5 * 2 * 8192
			case "cache.refresh_local_overwrite", "cache.refresh_local_recreate", "cache.refresh_writeback_shorten", "cache.refresh_writeback_replace", "cache.refresh_remote_shorten", "cache.refresh_remote_replace", "cache.refresh_layered_recreate", "cache.refresh_layered_replace":
				expected = 32768
				if strings.HasSuffix(original.ID, "_shorten") {
					expected = 24576
				}
			case "cache.layered_read", "data.remote_shared_cache_overwrite_visibility":
				expected = 32768
			}
			if result.VerifiedBytes != expected {
				t.Fatalf("coverage did not scale: got bytes=%d want=%d", result.VerifiedBytes, expected)
			}
		})
	}
}

func TestCacheParameterValidation(t *testing.T) {
	original, _ := Lookup("cache.local_stage_remote_fill_false_writeback_read")
	for _, tc := range []struct{ key, value string }{
		{"filename", "../escape"}, {"filename", ".owner"}, {"version_size", "0"}, {"version_size", "4097"}, {"version_size", "128MiB"}, {"version_size", "invalid"}, {"stage_wait", "0s"}, {"cache_clear_wait", "-1s"}, {"stage_wait", "11m"}, {"unknown", "value"},
	} {
		t.Run(tc.key+"="+tc.value, func(t *testing.T) {
			d := cloneDefinition(original.Definition)
			d.Parameters[tc.key] = tc.value
			if handled, err := validateCacheParameters(d); !handled || err == nil {
				t.Fatalf("invalid parameter accepted: %+v", tc)
			}
		})
	}
}

func TestCacheClearUsesConfiguredDeadline(t *testing.T) {
	original, _ := Lookup("cache.local_stage_remote_fill_false_writeback_read")
	raw, err := os.ReadFile(original.Definition.SourcePath)
	if err != nil {
		t.Fatal(err)
	}
	changed := strings.Replace(string(raw), "cache_clear_wait: 60s", "cache_clear_wait: 25ms", 1)
	catalog, err := LoadCatalog(fstest.MapFS{original.Definition.SourcePath: &fstest.MapFile{Data: []byte(changed)}}, map[string]Registration{original.ID: registrations[original.ID]})
	if err != nil {
		t.Fatal(err)
	}
	c := catalog[0]
	ledger, _ := check.New(c.Spec)
	ctx := successfulCaseContext(t, c.ID, ledger)
	called := false
	ctx.ClearLocalCache = func(clearCtx context.Context) (cachepath.CacheClearEvidence, error) {
		called = true
		deadline, ok := clearCtx.Deadline()
		if !ok || time.Until(deadline) > 25*time.Millisecond {
			t.Errorf("configured clear deadline absent: %v %v", deadline, ok)
		}
		<-clearCtx.Done()
		return cachepath.CacheClearEvidence{}, clearCtx.Err()
	}
	err = c.Run(context.Background(), ctx)
	if !called || err == nil || ledger.Finish().Status == report.Pass {
		t.Fatalf("cache clear timeout accepted: called=%v err=%v", called, err)
	}
}
