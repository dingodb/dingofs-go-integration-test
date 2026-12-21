package configfile

import "testing"

func TestCapacityGuard(t *testing.T) {
	dir := t.TempDir()
	for _, flags := range []map[string]string{
		{"cache_size_mb": "-1"},
		{"cache_size_mb": "1", "free_space_ratio": "NaN"},
		{"cache_size_mb": "1", "free_space_ratio": "1"},
		{"cache_size_mb": "8796093022207"},
	} {
		if err := CheckCapacity(dir, flags); err == nil {
			t.Fatal("accepted invalid or impossible capacity")
		}
	}
	if err := CheckCapacity(dir, map[string]string{"cache_size_mb": "1", "free_space_ratio": "0"}); err != nil {
		t.Fatal(err)
	}
}
