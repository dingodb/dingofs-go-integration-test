package posix

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadCacheStatsIncludesRemoteWriteFillCounters(t *testing.T) {
	mount := t.TempDir()
	raw := "dingo_version : \"main-test\"\n" +
		"dingofs_remote_cache_cluster_cache_total_bytes : 42\n" +
		"dingofs_remote_cache_cluster_put_total_bytes : 7\n" +
		"dingofs_disk_cache_group_cache_total_bytes : 65536\n" +
		"dingofs_disk_cache_group_stage_total_bytes : 65536\n" +
		"dingofs_vfs_read_bps_total_count : 999\n" +
		"dingofs_block_read_block_bps_total_count : 123\n" +
		"dingofs_block_read_block_qps_total_count : 2\n" +
		"dingofs_block_write_block_bps_total_count : 456\n" +
		"unrelated_secret : hidden\n"
	if err := os.WriteFile(filepath.Join(mount, ".stats"), []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := ReadCacheStats(mount)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "dingofs_block_read_block_qps_total_count : 2") || !strings.Contains(string(got), "dingofs_vfs_read_bps_total_count : 999") || !strings.Contains(string(got), "dingofs_remote_cache_cluster_cache_total_bytes : 42") || !strings.Contains(string(got), "dingofs_remote_cache_cluster_put_total_bytes : 7") || !strings.Contains(string(got), "dingofs_disk_cache_group_cache_total_bytes : 65536") || !strings.Contains(string(got), "dingofs_disk_cache_group_stage_total_bytes : 65536") || !strings.Contains(string(got), "dingofs_block_read_block_bps_total_count : 123") || !strings.Contains(string(got), "dingofs_block_write_block_bps_total_count : 456") || strings.Contains(string(got), "unrelated_secret") {
		t.Fatalf("wrong filtered stats: %q", got)
	}
}
