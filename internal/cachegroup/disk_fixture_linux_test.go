package cachegroup

import (
	"errors"
	"reflect"
	"testing"
)

type fakeDiskFixtureOps struct {
	calls       []string
	fail        string
	free, total uint64
	removed     bool
}

func (f *fakeDiskFixtureOps) do(name string) error {
	f.calls = append(f.calls, name)
	if f.fail == name {
		return errors.New("injected " + name)
	}
	return nil
}
func (f *fakeDiskFixtureOps) CreateBacking(string, int64) error { return f.do("backing") }
func (f *fakeDiskFixtureOps) AttachLoop(string) (string, error) {
	return "/dev/loop-test", f.do("attach")
}
func (f *fakeDiskFixtureOps) MakeFilesystem(string) error { return f.do("mkfs") }
func (f *fakeDiskFixtureOps) Mount(string, string) error  { return f.do("mount") }
func (f *fakeDiskFixtureOps) Device(string) (uint64, error) {
	if e := f.do("device"); e != nil {
		return 0, e
	}
	return 77, nil
}
func (f *fakeDiskFixtureOps) Statfs(string) (uint64, uint64, error) {
	if e := f.do("statfs"); e != nil {
		return 0, 0, e
	}
	return f.free, f.total, nil
}
func (f *fakeDiskFixtureOps) Fill(_ string, n uint64) error {
	if e := f.do("fill"); e != nil {
		return e
	}
	if n < f.free {
		f.free -= n
	}
	return nil
}
func (f *fakeDiskFixtureOps) Exists(string) (bool, error) {
	if e := f.do("exists"); e != nil {
		return false, e
	}
	return !f.removed, nil
}
func (f *fakeDiskFixtureOps) RemoveFiller(string) error { return f.do("remove-filler") }
func (f *fakeDiskFixtureOps) Unmount(string) error      { return f.do("unmount") }
func (f *fakeDiskFixtureOps) Detach(string) error       { return f.do("detach") }
func (f *fakeDiskFixtureOps) Remove(string) error {
	if err := f.do("remove"); err != nil {
		return err
	}
	f.removed = true
	return nil
}

func TestPrepareDiskFixtureRecordsIdentityAndRatio(t *testing.T) {
	ops := &fakeDiskFixtureOps{free: 100 << 20, total: 500 << 20}
	e, err := prepareDiskFixture(t.TempDir(), "data-0", .10, ops)
	if err != nil {
		t.Fatal(err)
	}
	if e.SizeBytes != 500<<20 || e.LoopDevice != "/dev/loop-test" || e.Device != 77 || e.FreeRatio >= .10 || e.FillBytes == 0 {
		t.Fatalf("evidence=%+v", e)
	}
	if want := []string{"backing", "attach", "mkfs", "mount", "device", "statfs", "fill", "statfs"}; !reflect.DeepEqual(ops.calls, want) {
		t.Fatalf("calls=%v want=%v", ops.calls, want)
	}
}

func TestPrepareDiskFixtureCleansPartialSetupInReverse(t *testing.T) {
	for _, failure := range []string{"attach", "mkfs", "mount", "device", "statfs", "fill"} {
		t.Run(failure, func(t *testing.T) {
			ops := &fakeDiskFixtureOps{fail: failure, free: 100 << 20, total: 500 << 20}
			if _, err := prepareDiskFixture(t.TempDir(), "data-0", .10, ops); err == nil {
				t.Fatal("failure accepted")
			}
			calls := ops.calls
			position := func(s string) int {
				for i, v := range calls {
					if v == s {
						return i
					}
				}
				return -1
			}
			if p := position("detach"); failure != "attach" && p < 0 {
				t.Fatalf("loop not detached: %v", calls)
			}
			if p := position("unmount"); (failure == "device" || failure == "statfs" || failure == "fill") && p < 0 {
				t.Fatalf("mount not cleaned: %v", calls)
			}
			if position("remove") < 0 {
				t.Fatalf("backing not removed: %v", calls)
			}
		})
	}
}

func TestPrepareDiskFixtureRejectsUnsafeTargets(t *testing.T) {
	ops := &fakeDiskFixtureOps{free: 100 << 20, total: 500 << 20}
	for _, root := range []string{"/", ".", "/tmp/../tmp"} {
		if _, err := prepareDiskFixture(root, "data-0", .10, ops); err == nil {
			t.Fatalf("unsafe root %q accepted", root)
		}
	}
}

func TestCleanupDiskFixtureVerifiesIdentityAndCleansInOrder(t *testing.T) {
	ops := &fakeDiskFixtureOps{}
	e := DiskFixtureEvidence{BackingFile: "/safe/fixture.img", LoopDevice: "/dev/loop-test", MountPoint: "/safe/data-0", Device: 77}
	if err := cleanupDiskFixture(e, ops); err != nil {
		t.Fatal(err)
	}
	want := []string{"exists", "device", "remove-filler", "unmount", "detach", "remove"}
	if !reflect.DeepEqual(ops.calls, want) {
		t.Fatalf("calls=%v want=%v", ops.calls, want)
	}
}

func TestCleanupDiskFixtureRefusesChangedMountIdentity(t *testing.T) {
	ops := &fakeDiskFixtureOps{}
	e := DiskFixtureEvidence{BackingFile: "/safe/fixture.img", LoopDevice: "/dev/loop-test", MountPoint: "/safe/data-0", Device: 78}
	if err := cleanupDiskFixture(e, ops); err == nil {
		t.Fatal("changed mount identity accepted")
	}
	if want := []string{"exists", "device"}; !reflect.DeepEqual(ops.calls, want) {
		t.Fatalf("destructive cleanup attempted: %v", ops.calls)
	}
}

func TestCleanupDiskFixtureIsIdempotentAfterBackingRemoval(t *testing.T) {
	ops := &fakeDiskFixtureOps{removed: true}
	e := DiskFixtureEvidence{BackingFile: "/safe/fixture.img", LoopDevice: "/dev/loop-test", MountPoint: "/safe/data-0", Device: 77}
	if err := cleanupDiskFixture(e, ops); err != nil {
		t.Fatal(err)
	}
	if want := []string{"exists"}; !reflect.DeepEqual(ops.calls, want) {
		t.Fatalf("cleanup continued after completed state: %v", ops.calls)
	}
}
