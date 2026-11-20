package posix

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestReadDirPagesAt(t *testing.T) {
	mount := t.TempDir()
	root, err := Open(mount, "run", "pages")
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close(true)
	if err := root.Mkdir("many"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 23; i++ {
		f, e := root.OpenFile(fmt.Sprintf("many/f%03d", i), true)
		if e != nil {
			t.Fatal(e)
		}
		if e = f.Close(); e != nil {
			t.Fatal(e)
		}
	}
	pages, err := root.ReadDirPagesAt("many", 7)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, page := range pages {
		if len(page) == 0 || len(page) > 7 {
			t.Fatalf("bad page size %d", len(page))
		}
		for _, name := range page {
			if seen[name] {
				t.Fatalf("duplicate %s", name)
			}
			seen[name] = true
		}
	}
	if len(seen) != 23 {
		t.Fatalf("seen %d", len(seen))
	}
	if _, err := os.Stat(filepath.Join(mount, ".dingofs-test", "run", "pages", "many")); err != nil {
		t.Fatal(err)
	}
}
