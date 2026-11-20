package runner

import "testing"

func TestParseStageBlocks(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	for _, tc := range []struct {
		name string
		raw  string
		want uint64
		bad  bool
	}{
		{"two disks", "dingofs_disk_cache_0_stage_blocks : 2\ndingofs_disk_cache_1_stage_blocks : 3\n", 5, false},
		{"empty", "dingofs_disk_cache_0_stage_blocks : 0\n", 0, false},
		{"missing", "dingofs_disk_cache_0_cache_blocks : 1\n", 0, true},
		{"negative", "dingofs_disk_cache_0_stage_blocks : -1\n", 0, true},
		{"duplicate", "dingofs_disk_cache_0_stage_blocks : 1\ndingofs_disk_cache_0_stage_blocks : 2\n", 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseStageBlocks([]byte(tc.raw))
			if got != tc.want || (err != nil) != tc.bad {
				t.Fatalf("got=%d err=%v", got, err)
			}
		})
	}
}
