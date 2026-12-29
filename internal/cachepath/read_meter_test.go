package cachepath

import "testing"

func TestCacheReadAttributionMeter(t *testing.T) {
	const vfs = "dingofs_vfs_read_bps_total_count : 4294967297\n"
	const object = "dingofs_block_read_block_bps_total_count : 0\n"
	for _, raw := range []string{"", vfs, object, vfs + object + vfs, object + vfs + object, object + "dingofs_vfs_read_bps_total_count: -1\n", object + "dingofs_vfs_read_bps: 123\n", vfs + "dingofs_block_read_block_bps_total_count: x\n"} {
		if readMeter([]byte(raw)).Valid {
			t.Fatalf("accepted missing, rate-only, malformed or repeated meter: %q", raw)
		}
	}
	s, err := Parse(append(metrics("v", 0, 0, 0, 0), vfs+object...), "host")
	if err != nil || s.Meter != (ReadMeter{Valid: true, VFSBytes: 4294967297}) {
		t.Fatal(s, err)
	}
	l, err := ParseLocal(append(localMetrics(0, 0, 0), vfs+object...), "host")
	if err != nil || l.Meter != s.Meter {
		t.Fatal(l, err)
	}
}
