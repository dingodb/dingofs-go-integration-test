package posix

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestAppendFilePreservesPrefix(t *testing.T) {
	mount := t.TempDir()
	writer, err := Open(mount, "run", "append")
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close(true)
	prefix := bytes.Repeat([]byte("a"), 65536)
	tail := bytes.Repeat([]byte("z"), 98304)
	f, err := writer.OpenFile("payload", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.Write(prefix); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	f, err = writer.AppendFile("payload")
	if err != nil {
		t.Fatal(err)
	}
	flags, _, errno := syscall.Syscall(syscall.SYS_FCNTL, f.Fd(), syscall.F_GETFL, 0)
	if errno != 0 || flags&syscall.O_APPEND == 0 {
		t.Fatalf("missing O_APPEND: flags=%d errno=%v", flags, errno)
	}
	if _, err = f.Write(tail); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	reader, err := OpenShared(mount, "run", "append")
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close(true)
	f, err = reader.OpenFile("payload", false)
	if err != nil {
		t.Fatal(err)
	}
	actual, err := io.ReadAll(f)
	f.Close()
	if err != nil || len(actual) != 163840 || !bytes.Equal(actual[:65536], prefix) || !bytes.Equal(actual[65536:], tail) {
		t.Fatalf("append changed content: len=%d err=%v", len(actual), err)
	}
}

func TestReclaimRetainedInstanceRequiresTokenAndExactContents(t *testing.T) {
	mount := t.TempDir()
	root, err := Open(mount, "run", "retained")
	if err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{"payload": []byte("data"), ".owner": []byte("secret-token")} {
		f, e := root.OpenFile(name, true)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = f.Write(data); e != nil {
			t.Fatal(e)
		}
		if e = f.Close(); e != nil {
			t.Fatal(e)
		}
	}
	if err := root.Close(false); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenReclaimedAt(mount, "", "run", "retained", "wrong-token", digestHex([]byte("data")), 4); err == nil {
		t.Fatal("wrong token reclaimed instance")
	}
	if _, err := OpenReclaimedAt(mount, "", "run", "retained", "secret-token", digestHex([]byte("wrong")), 5); err == nil {
		t.Fatal("wrong payload reclaimed instance")
	}
	foreign := filepath.Join(mount, ".dingofs-test", "run", "retained", "foreign")
	if err := os.WriteFile(foreign, []byte("external"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenReclaimedAt(mount, "", "run", "retained", "secret-token", digestHex([]byte("data")), 4); err == nil {
		t.Fatal("instance containing foreign file was reclaimed")
	}
	if err := os.Remove(foreign); err != nil {
		t.Fatal(err)
	}
	reclaimed, err := OpenReclaimedAt(mount, "", "run", "retained", "secret-token", digestHex([]byte("data")), 4)
	if err != nil {
		t.Fatal(err)
	}
	if err = reclaimed.Close(true); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(filepath.Join(mount, ".dingofs-test", "run", "retained")); !os.IsNotExist(err) {
		t.Fatalf("retained instance not removed: %v", err)
	}
}

func TestPreparedWriterHandoffRequiresOriginalNamespace(t *testing.T) {
	for _, change := range []string{"same inode", "replace payload", "replace marker", "change token", "change size", "replace directory", "foreign entry"} {
		t.Run(change, func(t *testing.T) {
			mount := t.TempDir()
			a, err := Open(mount, "run", "instance")
			if err != nil {
				t.Fatal(err)
			}
			defer a.Close(false)
			dir := filepath.Join(mount, ".dingofs-test", "run", "instance")
			write := func(path, data string) {
				t.Helper()
				if err := os.WriteFile(filepath.Join(dir, path), []byte(data), 0600); err != nil {
					t.Fatal(err)
				}
			}
			write("payload", "data")
			write(".owner", "owner")
			b, err := OpenShared(mount, "run", "instance")
			if err != nil {
				t.Fatal(err)
			}
			defer b.Close(false)
			digest := digestHex([]byte("data"))
			if err = b.PrepareWriterHandoff("owner", digest, 4); err != nil {
				t.Fatal(err)
			}
			if _, err = b.OpenFile("payload", true); err == nil {
				t.Fatal("writer enabled before transfer")
			}
			switch change {
			case "same inode":
				write("payload", "data")
			case "replace payload", "replace marker":
				name, value := "payload", "data"
				if change == "replace marker" {
					name, value = ".owner", "owner"
				}
				write("replacement", value)
				if err = os.Rename(filepath.Join(dir, "replacement"), filepath.Join(dir, name)); err != nil {
					t.Fatal(err)
				}
			case "change token":
				write(".owner", "other")
			case "change size":
				write("payload", "")
			case "replace directory":
				if err = os.Rename(dir, dir+"-old"); err != nil {
					t.Fatal(err)
				}
				if err = os.Mkdir(dir, 0700); err != nil {
					t.Fatal(err)
				}
				write(".owner", "owner")
				write("payload", "data")
			case "foreign entry":
				write("extra", "foreign")
			}
			err = b.ActivateWriterHandoff("owner", digest, 4, 0700, 0600)
			if (err == nil) != (change == "same inode") {
				t.Fatalf("activate: %v", err)
			}
			f, err := b.OpenFile("payload", true)
			if (err == nil) != (change == "same inode") {
				t.Fatalf("write after activation: %v", err)
			}
			if f != nil {
				f.Close()
			}
		})
	}
}

func TestReclaimManifestRequiresExactFiles(t *testing.T) {
	mount := t.TempDir()
	r, err := Open(mount, "run", "manifest")
	if err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string]string{".owner": "token", "one": "abc", "two": "def"} {
		f, e := r.OpenFile(name, true)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = f.Write([]byte(data)); e != nil {
			t.Fatal(e)
		}
		if e = f.Close(); e != nil {
			t.Fatal(e)
		}
	}
	if err = r.Close(false); err != nil {
		t.Fatal(err)
	}
	claims := []FileClaim{{Name: "one", Size: 3, SHA256: digestHex([]byte("abc"))}, {Name: "two", Size: 3, SHA256: digestHex([]byte("def"))}}
	dir := filepath.Join(mount, ".dingofs-test", "run", "manifest")
	if err = os.WriteFile(filepath.Join(dir, "extra"), []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = OpenReclaimedManifestAt(mount, "", "run", "manifest", "token", claims); err == nil {
		t.Fatal("extra file accepted")
	}
	if err = os.Remove(filepath.Join(dir, "extra")); err != nil {
		t.Fatal(err)
	}
	if err = os.Remove(filepath.Join(dir, "two")); err != nil {
		t.Fatal(err)
	}
	if err = os.Symlink("one", filepath.Join(dir, "two")); err != nil {
		t.Fatal(err)
	}
	if _, err = OpenReclaimedManifestAt(mount, "", "run", "manifest", "token", claims); err == nil {
		t.Fatal("symlink accepted")
	}
	if err = os.Remove(filepath.Join(dir, "two")); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, "two"), []byte("def"), 0600); err != nil {
		t.Fatal(err)
	}
	owned, err := OpenReclaimedManifestAt(mount, "", "run", "manifest", "token", claims)
	if err != nil {
		t.Fatal(err)
	}
	if err = owned.Close(true); err != nil {
		t.Fatal(err)
	}
}

func TestCrossHostReclaimManifestUsesSharedNamespace(t *testing.T) {
	mount := t.TempDir()
	r, err := OpenCrossHostAt(mount, "", "run", "cross-manifest")
	if err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string]string{".owner": "token", "payload": "abc"} {
		f, e := r.OpenFile(name, true)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = f.Write([]byte(data)); e != nil {
			t.Fatal(e)
		}
		if e = f.Close(); e != nil {
			t.Fatal(e)
		}
	}
	if err = r.Close(false); err != nil {
		t.Fatal(err)
	}
	claims := []FileClaim{{Name: "payload", Size: 3, SHA256: digestHex([]byte("abc"))}}
	if _, err = OpenReclaimedCrossHostManifestAt(mount, "", "run", "cross-manifest", "wrong", claims, 0755, 0644); err == nil {
		t.Fatal("wrong owner accepted")
	}
	owned, err := OpenReclaimedCrossHostManifestAt(mount, "", "run", "cross-manifest", "token", claims, 0755, 0644)
	if err != nil {
		t.Fatal(err)
	}
	if err = owned.Close(true); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(filepath.Join(mount, ".dingofs-test-cross-host", "run", "cross-manifest")); !os.IsNotExist(err) {
		t.Fatalf("namespace retained: %v", err)
	}
}

func TestAppendFileRejectsUnsafeTargets(t *testing.T) {
	mount := t.TempDir()
	writer, err := Open(mount, "run", "append-unsafe")
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close(false)
	f, err := writer.OpenFile("payload", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.Write([]byte("original")); err != nil {
		t.Fatal(err)
	}
	f.Close()
	reader, err := OpenShared(mount, "run", "append-unsafe")
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close(true)
	if _, err = reader.AppendFile("payload"); err == nil {
		t.Fatal("read-only actor appended")
	}
	if _, err = writer.AppendFile("missing"); err == nil {
		t.Fatal("missing file accepted")
	}
	instance := filepath.Join(mount, ".dingofs-test", "run", "append-unsafe")
	if err = os.WriteFile(filepath.Join(instance, "foreign"), []byte("outside"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = writer.AppendFile("foreign"); err == nil {
		t.Fatal("unowned file accepted")
	}
	if err = os.Rename(filepath.Join(instance, "payload"), filepath.Join(instance, "saved")); err != nil {
		t.Fatal(err)
	}
	if err = os.Symlink("foreign", filepath.Join(instance, "payload")); err != nil {
		t.Fatal(err)
	}
	if _, err = writer.AppendFile("payload"); err == nil {
		t.Fatal("symlink accepted")
	}
	if err = os.Remove(filepath.Join(instance, "payload")); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(instance, "payload"), []byte("replacement"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = writer.AppendFile("payload"); err == nil {
		t.Fatal("replacement accepted")
	}
	writer.unsafeMutation = true
	if _, err = writer.AppendFile("payload"); err == nil {
		t.Fatal("unsafe Root accepted")
	}
	actual, err := os.ReadFile(filepath.Join(instance, "payload"))
	if err != nil || string(actual) != "replacement" {
		t.Fatalf("replacement changed: %q %v", actual, err)
	}
}

func TestTruncateOwnedFileKeepsReaderAtExactEOF(t *testing.T) {
	mount := t.TempDir()
	writer, err := Open(mount, "run", "truncate")
	if err != nil {
		t.Fatal(err)
	}
	f, err := writer.OpenFile("payload", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte("12345678")); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	reader, err := OpenShared(mount, "run", "truncate")
	if err != nil {
		t.Fatal(err)
	}
	if err := reader.Truncate("payload", 3); err == nil {
		t.Fatal("reader truncated owned file")
	}
	if err := writer.Truncate("missing", 3); err == nil {
		t.Fatal("unowned truncate accepted")
	}
	if err := writer.Truncate("payload", 3); err != nil {
		t.Fatal(err)
	}
	read, err := reader.OpenFile("payload", false)
	if err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(read)
	read.Close()
	if err != nil || string(b) != "123" {
		t.Fatalf("wrong truncated bytes or EOF: %q %v", b, err)
	}
	if err := reader.Close(true); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(true); err != nil {
		t.Fatal(err)
	}
}

func TestPositionedMutationAndStreamingDigest(t *testing.T) {
	mount := t.TempDir()
	w, err := Open(mount, "run", "boundary")
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close(true)
	f, err := w.OpenFile("payload", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.Write([]byte("aaaaaaaa")); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	if err = w.PwriteSync("payload", 3, []byte("BC")); err != nil {
		t.Fatal(err)
	}
	r, err := OpenShared(mount, "run", "boundary")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close(false)
	b, err := r.ReadAt("payload", 0, 8)
	if err != nil || string(b) != "aaaBCaaa" {
		t.Fatalf("read=%q err=%v", b, err)
	}
	if err = w.TruncateSync("payload", 5); err != nil {
		t.Fatal(err)
	}
	b, err = r.ReadAt("payload", 5, 1)
	if err != nil || len(b) != 0 {
		t.Fatalf("EOF=%q err=%v", b, err)
	}
	hash, size, err := r.DigestFile("payload")
	if err != nil || size != 5 || hash != digestHex([]byte("aaaBC")) {
		t.Fatalf("digest=%s size=%d err=%v", hash, size, err)
	}
}

func TestPositionedOperationsRejectInvalidAndUnownedInputs(t *testing.T) {
	mount := t.TempDir()
	w, err := Open(mount, "run", "boundary-invalid")
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close(true)
	f, err := w.OpenFile("payload", true)
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	if err := w.PwriteSync("payload", -1, []byte("x")); err == nil {
		t.Fatal("negative offset accepted")
	}
	if err := w.PwriteSync("payload", 0, make([]byte, 4097)); err == nil {
		t.Fatal("oversized write accepted")
	}
	if _, err := w.ReadAt("payload", 0, 4097); err == nil {
		t.Fatal("oversized read accepted")
	}
	if err := w.PwriteSync("missing", 0, []byte("x")); err == nil {
		t.Fatal("unowned write accepted")
	}
	if err := w.TruncateSync("missing", 1); err == nil {
		t.Fatal("unowned truncate accepted")
	}
}

func TestRenameTransfersOwnershipAndPreservesReaderMetadata(t *testing.T) {
	mount := t.TempDir()
	writer, err := Open(mount, "run", "rename")
	if err != nil {
		t.Fatal(err)
	}
	f, err := writer.OpenFile("old", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte("data")); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	reader, err := OpenShared(mount, "run", "rename")
	if err != nil {
		t.Fatal(err)
	}
	if err := writer.Rename("old", "new"); err != nil {
		t.Fatal(err)
	}
	if _, err := reader.Stat("old"); !os.IsNotExist(err) {
		t.Fatalf("old name remains: %v", err)
	}
	info, err := reader.Stat("new")
	if err != nil || info.Size() != 4 {
		t.Fatalf("new metadata wrong: %+v %v", info, err)
	}
	names, err := reader.ReadDir()
	if err != nil || len(names) != 1 || names[0] != "new" {
		t.Fatalf("directory wrong: %v %v", names, err)
	}
	if err := writer.Rename("old", "other"); err == nil {
		t.Fatal("renamed-away file still owned")
	}
	if err := reader.Rename("new", "other"); err == nil {
		t.Fatal("reader renamed writer file")
	}
	if err := reader.Close(true); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(mount, ".dingofs-test", "run", "rename", "new")); !os.IsNotExist(err) {
		t.Fatalf("renamed file not cleaned: %v", err)
	}
}

func TestRenameRefusesReplacementAndUnownedSource(t *testing.T) {
	writer, err := Open(t.TempDir(), "run", "replace")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"old", "existing"} {
		f, err := writer.OpenFile(name, true)
		if err != nil {
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Rename("old", "existing"); err == nil {
		t.Fatal("replacement accepted")
	}
	if err := writer.Rename("unowned", "other"); err == nil {
		t.Fatal("unowned source accepted")
	}
	if err := writer.Close(true); err != nil {
		t.Fatal(err)
	}
}

func TestRenameReplaceOwnedFiles(t *testing.T) {
	writer, err := Open(t.TempDir(), "run", "replace-owned")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range []struct{ name, content string }{{"target", "old"}, {"staged", "new"}} {
		f, e := writer.OpenFile(entry.name, true)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = f.Write([]byte(entry.content)); e != nil {
			t.Fatal(e)
		}
		if e = f.Close(); e != nil {
			t.Fatal(e)
		}
	}
	if err = writer.RenameReplace("staged", "target"); err != nil {
		t.Fatal(err)
	}
	f, err := writer.OpenFile("target", false)
	if err != nil {
		t.Fatal(err)
	}
	b := make([]byte, 3)
	if _, err = f.Read(b); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	if string(b) != "new" {
		t.Fatalf("target=%q", b)
	}
	if err = writer.RenameReplace("staged", "target"); err == nil {
		t.Fatal("replaced from missing source")
	}
	if err = writer.Close(true); err != nil {
		t.Fatal(err)
	}
}

func TestRenameReplaceRejectsUnownedTarget(t *testing.T) {
	mount := t.TempDir()
	writer, err := Open(mount, "run", "replace-foreign")
	if err != nil {
		t.Fatal(err)
	}
	f, err := writer.OpenFile("staged", true)
	if err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	if err = os.WriteFile(filepath.Join(mount, ".dingofs-test", "run", "replace-foreign", "target"), []byte("foreign"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = writer.RenameReplace("staged", "target"); err == nil {
		t.Fatal("unowned target replaced")
	}
	if err = writer.Close(false); err != nil {
		t.Fatal(err)
	}
}

func TestRenameNoReplacePreservesDestination(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "old"), []byte("source"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "new"), []byte("destination"), 0600); err != nil {
		t.Fatal(err)
	}
	d, err := os.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err := renameNoReplace(int(d.Fd()), "old", int(d.Fd()), "new"); err == nil {
		t.Fatal("atomic rename replaced an existing destination")
	}
	for _, item := range []struct{ name, content string }{{"old", "source"}, {"new", "destination"}} {
		got, err := os.ReadFile(filepath.Join(dir, item.name))
		if err != nil || string(got) != item.content {
			t.Fatalf("%s changed after refused rename: %q %v", item.name, got, err)
		}
	}
}

func TestSharedReaderCannotChangeOrRemoveWriterNamespace(t *testing.T) {
	mount := t.TempDir()
	writer, err := Open(mount, "run", "instance")
	if err != nil {
		t.Fatal(err)
	}
	f, err := writer.OpenFile("payload", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.Write([]byte("version-one")); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	reader, err := OpenShared(mount, "run", "instance")
	if err != nil {
		t.Fatal(err)
	}
	f, err = reader.OpenFile("payload", false)
	if err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(f)
	f.Close()
	if err != nil || string(b) != "version-one" {
		t.Fatalf("reader did not see writer data: %q %v", b, err)
	}
	if _, err = reader.OpenFile("payload", true); err == nil {
		t.Fatal("shared reader opened file for write")
	}
	if err = reader.Remove("payload"); err == nil {
		t.Fatal("shared reader removed writer file")
	}
	if err = reader.Close(true); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(filepath.Join(mount, ".dingofs-test", "run", "instance", "payload")); err != nil {
		t.Fatalf("reader removed shared namespace: %v", err)
	}
	if err = writer.Close(true); err != nil {
		t.Fatal(err)
	}
}

func TestSharedReaderRejectsMissingNamespace(t *testing.T) {
	if _, err := OpenShared(t.TempDir(), "run", "missing"); err == nil {
		t.Fatal("joined absent writer namespace")
	}
	mount := t.TempDir()
	parent := filepath.Join(mount, ".dingofs-test", "run")
	if err := os.MkdirAll(parent, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(t.TempDir(), filepath.Join(parent, "instance")); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenShared(mount, "run", "instance"); err == nil {
		t.Fatal("joined symlinked reader namespace")
	}
}

func TestSharedReaderCanOpenWriterFileDirectlyWithinInstance(t *testing.T) {
	mount := t.TempDir()
	writer, err := Open(mount, "run", "instance")
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close(true)
	f, err := writer.OpenFile("payload", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.Write(make([]byte, 4096)); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	reader, err := OpenShared(mount, "run", "instance")
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close(false)
	f, err = reader.OpenFileDirect("payload")
	if err != nil {
		t.Fatalf("joined reader cannot directly open writer payload: %v", err)
	}
	f.Close()
	instance := filepath.Join(mount, ".dingofs-test", "run", "instance")
	if err = os.Symlink("payload", filepath.Join(instance, "alias")); err != nil {
		t.Fatal(err)
	}
	if _, err = reader.OpenFileDirect("alias"); err == nil {
		t.Fatal("shared reader followed a symlink")
	}
	if err = os.WriteFile(filepath.Join(instance, "foreign"), []byte("outside writer ownership"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = writer.OpenFileDirect("foreign"); err == nil {
		t.Fatal("writer directly opened an unowned file")
	}
}

func TestCrossHostNamespacePermitsReadAcrossDifferentUIDs(t *testing.T) {
	mount := t.TempDir()
	writer, err := OpenCrossHost(mount, "run", "instance")
	if err != nil {
		t.Fatal(err)
	}
	f, err := writer.OpenFile("payload", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.Write([]byte("cross-host-data")); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{".dingofs-test-cross-host", ".dingofs-test-cross-host/run", ".dingofs-test-cross-host/run/instance"} {
		info, err := os.Stat(filepath.Join(mount, path))
		if err != nil || info.Mode().Perm() != 0755 {
			t.Fatalf("shared directory %s mode=%v err=%v", path, info.Mode(), err)
		}
	}
	info, err := os.Stat(filepath.Join(mount, ".dingofs-test-cross-host", "run", "instance", "payload"))
	if err != nil || info.Mode().Perm() != 0644 {
		t.Fatalf("shared payload mode=%v err=%v", info.Mode(), err)
	}
	reader, err := OpenSharedCrossHost(mount, "run", "instance")
	if err != nil {
		t.Fatal(err)
	}
	f, err = reader.OpenFile("payload", false)
	if err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(f)
	f.Close()
	if err != nil || string(b) != "cross-host-data" {
		t.Fatalf("reader data=%q err=%v", b, err)
	}
	if err = reader.Close(true); err != nil {
		t.Fatal(err)
	}
	if err = writer.Close(true); err != nil {
		t.Fatal(err)
	}
}

func TestCrossHostNamespaceIgnoresRestrictiveUmask(t *testing.T) {
	previous := syscall.Umask(0077)
	defer syscall.Umask(previous)
	mount := t.TempDir()
	writer, err := OpenCrossHost(mount, "run", "instance")
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close(true)
	for _, path := range []string{".dingofs-test-cross-host", ".dingofs-test-cross-host/run", ".dingofs-test-cross-host/run/instance"} {
		info, err := os.Stat(filepath.Join(mount, path))
		if err != nil || info.Mode().Perm() != 0755 {
			t.Fatalf("shared directory %s mode=%v err=%v", path, info, err)
		}
	}
}

func TestCrossHostNamespaceUsesConfiguredPermissions(t *testing.T) {
	previous := syscall.Umask(0077)
	defer syscall.Umask(previous)
	mount := t.TempDir()
	writer, err := OpenCrossHostAtWithPermissions(mount, "", "run", "instance", 0750, 0640)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close(true)
	f, err := writer.OpenFile("payload", true)
	if err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(mount, ".dingofs-test-cross-host-0750-0640")
	for _, path := range []string{base, filepath.Join(base, "run"), filepath.Join(base, "run", "instance")} {
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm() != 0750 {
			t.Fatalf("shared directory %s mode=%v err=%v", path, info, err)
		}
	}
	info, err := os.Stat(filepath.Join(base, "run", "instance", "payload"))
	if err != nil || info.Mode().Perm() != 0640 {
		t.Fatalf("shared file mode=%v err=%v", info, err)
	}
	reader, err := OpenSharedCrossHostAtWithPermissions(mount, "", "run", "instance", 0750, 0640)
	if err != nil {
		t.Fatal(err)
	}
	if err = reader.Close(false); err != nil {
		t.Fatal(err)
	}
}

func TestCrossHostRejectsGroupWritableDirectory(t *testing.T) {
	if _, err := OpenCrossHostAtWithPermissions(t.TempDir(), "", "run", "instance", 0775, 0644); err == nil {
		t.Fatal("group-writable shared namespace accepted")
	}
}

type shortWriter struct{ zero bool }

func (w shortWriter) Write(b []byte) (int, error) {
	if w.zero {
		return 0, nil
	}
	return min(2, len(b)), nil
}
func TestFullWrite(t *testing.T) {
	if n, e := FullWrite(shortWriter{}, []byte("12345")); n != 5 || e != nil {
		t.Fatal(n, e)
	}
	if _, e := FullWrite(shortWriter{true}, []byte("123")); e != io.ErrNoProgress {
		t.Fatal(e)
	}
}
func TestReplacementAndNamespaceSymlink(t *testing.T) {
	m := t.TempDir()
	r, err := Open(m, "run", "instance")
	if err != nil {
		t.Fatal(err)
	}
	f, err := r.OpenFile("file", true)
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	p := filepath.Join(m, ".dingofs-test", "run", "instance", "file")
	if err = os.Remove(p); err != nil {
		t.Fatal(err)
	}
	sentinel := filepath.Join(t.TempDir(), "sentinel")
	_ = os.WriteFile(sentinel, []byte("keep"), 0600)
	_ = os.Symlink(sentinel, p)
	if r.Close(true) == nil {
		t.Fatal("replaced file accepted")
	}
	if b, e := os.ReadFile(sentinel); e != nil || string(b) != "keep" {
		t.Fatal("sentinel damaged")
	}
	m = t.TempDir()
	_ = os.Symlink(t.TempDir(), filepath.Join(m, ".dingofs-test"))
	if _, err = Open(m, "r", "i"); err == nil {
		t.Fatal("symlink namespace accepted")
	}
}

func TestTestSubdirConfinesNamespaceAndRejectsSymlink(t *testing.T) {
	mount := t.TempDir()
	subdir := filepath.Join(mount, "qa", "test")
	if err := os.MkdirAll(subdir, 0700); err != nil {
		t.Fatal(err)
	}
	writer, err := OpenAt(mount, "qa/test", "run", "instance")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(subdir, ".dingofs-test", "run", "instance")); err != nil {
		t.Fatal(err)
	}
	reader, err := OpenSharedAt(mount, "qa/test", "run", "instance")
	if err != nil {
		t.Fatal(err)
	}
	if err := reader.Close(true); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(true); err != nil {
		t.Fatal(err)
	}
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(mount, "link")); err != nil {
		t.Fatal(err)
	}
	if err := CheckTestSubdir(mount, "link"); err == nil {
		t.Fatal("accepted symlink test subdirectory")
	}
	if _, err := OpenAt(mount, "../escape", "run", "instance"); err == nil {
		t.Fatal("accepted traversal")
	}
}

func TestCleanupRetriesOwnedDirectoryUntilJoinedWriterDisappears(t *testing.T) {
	mount := t.TempDir()
	r, err := Open(mount, "run", "instance")
	if err != nil {
		t.Fatal(err)
	}
	if err = r.Mkdir("scope"); err != nil {
		t.Fatal(err)
	}
	joined := filepath.Join(mount, ".dingofs-test", "run", "instance", "scope", "joined")
	if err = os.WriteFile(joined, []byte("temporary"), 0644); err != nil {
		t.Fatal(err)
	}
	go func() {
		time.Sleep(100 * time.Millisecond)
		_ = os.Remove(joined)
	}()
	if err = r.Close(true); err != nil {
		t.Fatalf("cleanup did not wait for joined client1: %v", err)
	}
}

func digestHex(data []byte) string { sum := sha256.Sum256(data); return hex.EncodeToString(sum[:]) }

func TestSyncInstanceDirRequiresOwnership(t *testing.T) {
	mount := t.TempDir()
	owner, err := Open(mount, "publish", "instance")
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close(false)
	if err = owner.SyncInstanceDir(); err != nil {
		t.Fatal(err)
	}
	peer, err := OpenShared(mount, "publish", "instance")
	if err != nil {
		t.Fatal(err)
	}
	defer peer.Close(false)
	if err = peer.SyncInstanceDir(); err == nil {
		t.Fatal("read-only participant synced the publication directory")
	}
}

func TestRenameReplaceSameInodeKeepsBothOwned(t *testing.T) {
	w, err := Open(t.TempDir(), "run", "two-links")
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close(false)
	f, err := w.OpenFile("source", true)
	if err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	if err = w.Link("source", "alias"); err != nil {
		t.Fatal(err)
	}
	if err = w.RenameReplace("source", "alias"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"source", "alias"} {
		if err = w.Remove(name); err != nil {
			t.Fatal(err)
		}
	}
}
