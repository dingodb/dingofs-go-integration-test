package environment

import (
	"dingofs-test/internal/drivers/posix"
	"testing"
)

func TestAttachedAutoDetectsWithoutFilesystemName(t *testing.T) {
	g := GroupSpec{Mode: "attached"}
	for _, name := range []string{"old-env", "new-env"} {
		if err := g.ValidateAttachedMount(posix.Identity{FSType: "fuse.dingofs", Source: "DingoFS:" + name, Root: "/"}); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []posix.Identity{{FSType: "ext4", Source: "/dev/sda", Root: "/"}, {FSType: "fuse.dingofs", Source: "DingoFS:", Root: "/"}, {FSType: "fuse.dingofs", Source: "unknown", Root: "/"}} {
		if err := g.ValidateAttachedMount(id); err == nil {
			t.Fatalf("accepted invalid DingoFS identity: %+v", id)
		}
	}
}

func TestGenericMountExceptionStillHonorsExpectedIdentity(t *testing.T) {
	id := posix.Identity{FSType: "ext4", Source: "/dev/sda", Root: "/"}
	g := GroupSpec{AllowNonDingoFS: true}
	if err := g.ValidateAttachedMount(id); err != nil {
		t.Fatal(err)
	}
	g.ExpectedMountSource = "DingoFS:expected"
	g.ExpectedMountRoot = "/"
	if err := g.ValidateAttachedMount(id); err == nil {
		t.Fatal("optional constraint bypassed")
	}
}
