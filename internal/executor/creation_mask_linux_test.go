package executor

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestMaskedEntriesHelper(t *testing.T) {
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	s, err := Start(t.Context(), bin, StartSpec{RunID: "run-test", SessionID: "session-test", InstanceID: "instance-test", ActorID: "client1", Mount: t.TempDir(), OutputDir: t.TempDir(), MetadataCase: "metadata.creation_mask", RequestTimeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if e := s.Close(context.Background()); e != nil {
			t.Error(e)
		}
	}()
	if op, e := s.Mkdir(t.Context(), "mask"); e != nil || op.Errno != 0 {
		t.Fatal(op, e)
	}
	if op, e := s.CreateMaskedEntries(t.Context()); e != nil || op.Errno != 0 {
		t.Fatal(op, e)
	}
	for path, mode := range map[string]uint32{"public": 0644, "private": 0600, "public-dir": 0755, "private-dir": 0700} {
		m, op, e := s.Stat(t.Context(), "mask/"+path)
		if e != nil || op.Errno != 0 || m.Mode != mode || int(m.UID) != os.Geteuid() || int(m.GID) != os.Getegid() {
			t.Fatal(path, m, op, e)
		}
	}
}

func TestGroupCreationHelper(t *testing.T) {
	for _, id := range []string{"metadata.group_mask", "metadata.setgid_directory", "metadata.unrelated"} {
		t.Run(id, func(t *testing.T) {
			bin, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			s, err := Start(t.Context(), bin, StartSpec{RunID: "run-test", SessionID: "session-test", InstanceID: "instance-test", ActorID: "client1", Mount: t.TempDir(), OutputDir: t.TempDir(), MetadataCase: id, RequestTimeout: 5 * time.Second})
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				if e := s.Close(context.Background()); e != nil && id != "metadata.unrelated" {
					t.Error(e)
				}
			}()
			if op, e := s.Mkdir(t.Context(), "mask"); e != nil || op.Errno != 0 {
				t.Fatal(op, e)
			}
			if op, e := s.Chmod(t.Context(), "mask", 0755); e != nil || op.Errno != 0 {
				t.Fatal(op, e)
			}
			op, e := s.CreateMaskedEntries(t.Context())
			if id == "metadata.unrelated" {
				if e == nil && op.Errno == 0 {
					t.Fatal("unrelated case allowed masked creation")
				}
				return
			}
			if e != nil || op.Errno != 0 {
				t.Fatal(op, e)
			}
			for path, mode := range map[string]uint32{"mask": 0755, "mask/public": 0664, "mask/private": 0640, "mask/public-dir": 0775, "mask/private-dir": 0750} {
				m, op, e := s.Stat(t.Context(), path)
				dir := path == "mask" || path == "mask/public-dir" || path == "mask/private-dir"
				if e != nil || op.Errno != 0 || m.Mode != mode || m.IsDir != dir || m.SetGID != (dir && id == "metadata.setgid_directory") || int(m.GID) != os.Getegid() {
					t.Fatal(path, m, op, e)
				}
			}
		})
	}
}
