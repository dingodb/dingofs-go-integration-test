package posix

import "testing"

func TestMountInfo(t *testing.T) {
	data := "12 1 0:4 /bind\\040root /mnt/test\\040space rw - fuse.dingofs source rw\n13 1 0:5 / /mnt/test\\040space rw - fuse.dingofs new rw\n"
	id, err := ParseMountInfo(data, "/mnt/test space")
	if err != nil || id.MountID != 13 || id.Source != "new" {
		t.Fatalf("%+v %v", id, err)
	}
	id, err = ParseMountInfo(data[:len(data)-len("13 1 0:5 / /mnt/test\\040space rw - fuse.dingofs new rw\n")], "/mnt/test space")
	if err != nil || id.Root != "/bind root" {
		t.Fatalf("%+v %v", id, err)
	}
	if _, err = ParseMountInfo(data, "/mnt/test space/subdir"); err == nil {
		t.Fatal("accepted non-root")
	}
}

func TestProbeIncludesHostIdentity(t *testing.T) {
	id, err := Probe("/", "")
	if err != nil || id.HostID == "" {
		t.Fatalf("mount probe has no host identity: %+v %v", id, err)
	}
}
