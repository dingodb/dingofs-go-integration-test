package posix

import (
	"fmt"
	"os"
	"reflect"
	"testing"
)

func TestBuildManifestIsStableAndSensitiveToMetadataAndContent(t *testing.T) {
	mount := t.TempDir()
	writer, err := Open(mount, "run", "manifest-summary")
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close(true)
	if err = writer.Mkdir("tree"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 10; i++ {
		name := fmt.Sprintf("tree/file-%02d", i)
		writeOwnedFile(t, writer, name, []byte(fmt.Sprintf("value-%02d", i)))
	}
	first, err := writer.BuildManifest("tree")
	if err != nil {
		t.Fatal(err)
	}
	second, err := writer.BuildManifest("tree")
	if err != nil || !reflect.DeepEqual(first, second) {
		t.Fatalf("manifest unstable: first=%+v second=%+v err=%v", first, second, err)
	}
	if first.Entries != 10 || first.Files != 10 || first.Directories != 0 || len(first.SHA256) != 64 || len(first.Samples) != 10 {
		t.Fatalf("unexpected summary: %+v", first)
	}
	f, err := writer.OpenFile("tree/file-03", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.Write([]byte("changed!")); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	changed, err := writer.BuildManifest("tree")
	if err != nil || changed.SHA256 == first.SHA256 {
		t.Fatalf("content mutation not reflected: %+v err=%v", changed, err)
	}
	if err = os.Chmod(filepathForOwnedTest(mount, "run", "manifest-summary", "tree/file-04"), 0400); err != nil {
		t.Fatal(err)
	}
	modeChanged, err := writer.BuildManifest("tree")
	if err != nil || modeChanged.SHA256 == changed.SHA256 {
		t.Fatalf("mode mutation not reflected: %+v err=%v", modeChanged, err)
	}
}

func TestBuildManifestCapsSamplesAndEntries(t *testing.T) {
	root, _ := newLinkXattrRoot(t)
	if err := root.Mkdir("large"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 40; i++ {
		writeOwnedFile(t, root, fmt.Sprintf("large/f-%02d", i), []byte{byte(i)})
	}
	summary, err := root.BuildManifest("large")
	if err != nil {
		t.Fatal(err)
	}
	if summary.Entries != 40 || len(summary.Samples) != 32 || summary.Samples[0].Path != "f-00" || summary.Samples[31].Path != "f-31" {
		t.Fatalf("unexpected bounded summary: %+v", summary)
	}
	if _, err = root.BuildManifest("../escape"); err == nil {
		t.Fatal("unsafe manifest root accepted")
	}
}

func filepathForOwnedTest(mount, run, instance, name string) string {
	return mount + "/.dingofs-test/" + run + "/" + instance + "/" + name
}
