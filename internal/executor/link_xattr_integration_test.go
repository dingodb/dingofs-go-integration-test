package executor

import (
	"context"
	"slices"
	"syscall"
	"testing"
)

func TestLinkSymlinkAndXattrUseSupervisedHelper(t *testing.T) {
	s, _ := startTestHelper(t)
	ctx := context.Background()
	if result, err := s.WriteFile(ctx, "source", []byte("payload")); err != nil || result.Errno != 0 {
		t.Fatalf("write: %+v %v", result, err)
	}
	if result, err := s.Link(ctx, "source", "alias"); err != nil || result.Errno != 0 {
		t.Fatalf("link: %+v %v", result, err)
	}
	source, result, err := s.Lstat(ctx, "source")
	if err != nil || result.Errno != 0 || source.Inode == 0 || source.Nlink != 2 || source.CTimeUnixNano == 0 {
		t.Fatalf("source metadata: %+v %+v %v", source, result, err)
	}
	alias, result, err := s.Lstat(ctx, "alias")
	if err != nil || result.Errno != 0 || alias.Inode != source.Inode || alias.Nlink != 2 {
		t.Fatalf("alias metadata: %+v %+v %v", alias, result, err)
	}
	if result, err = s.SetXattr(ctx, "alias", "user.test", []byte("hello"), 0); err != nil || result.Errno != 0 {
		t.Fatalf("setxattr: %+v %v", result, err)
	}
	value, result, err := s.GetXattr(ctx, "source", "user.test")
	if err != nil || result.Errno != 0 || string(value) != "hello" {
		t.Fatalf("getxattr: %q %+v %v", value, result, err)
	}
	names, result, err := s.ListXattr(ctx, "source")
	if err != nil || result.Errno != 0 || !slices.Equal(names, []string{"user.test"}) {
		t.Fatalf("listxattr: %v %+v %v", names, result, err)
	}
	if result, err = s.RemoveXattr(ctx, "source", "user.test"); err != nil || result.Errno != 0 {
		t.Fatalf("removexattr: %+v %v", result, err)
	}
	if _, result, err = s.GetXattr(ctx, "alias", "user.test"); err != nil || result.Errno != int(syscall.ENODATA) {
		t.Fatalf("removed xattr: %+v %v", result, err)
	}
	if result, err = s.Symlink(ctx, "source", "symbolic"); err != nil || result.Errno != 0 {
		t.Fatalf("symlink: %+v %v", result, err)
	}
	target, result, err := s.Readlink(ctx, "symbolic")
	if err != nil || result.Errno != 0 || target != "source" {
		t.Fatalf("readlink: %q %+v %v", target, result, err)
	}
	linkMeta, result, err := s.Lstat(ctx, "symbolic")
	if err != nil || result.Errno != 0 || !linkMeta.IsSymlink {
		t.Fatalf("symlink metadata: %+v %+v %v", linkMeta, result, err)
	}
	followed, result, err := s.StatFollow(ctx, "symbolic")
	if err != nil || result.Errno != 0 || followed.Inode != source.Inode || followed.IsSymlink {
		t.Fatalf("followed metadata: %+v %+v %v", followed, result, err)
	}
}

func TestLinkXattrProtocolRejectsUnsafeAndOversizedInputs(t *testing.T) {
	s, _ := startTestHelper(t)
	ctx := context.Background()
	if result, err := s.WriteFile(ctx, "payload", []byte("data")); err != nil || result.Errno != 0 {
		t.Fatalf("write: %+v %v", result, err)
	}
	if _, err := s.SetXattr(ctx, "payload", "security.test", []byte("x"), 0); err == nil {
		t.Fatal("non-user xattr accepted by supervisor")
	}
	if _, err := s.SetXattr(ctx, "payload", "user.large", make([]byte, 65537), 0); err == nil {
		t.Fatal("oversized xattr accepted by supervisor")
	}
	if _, err := s.Link(ctx, "payload", "../escape"); err == nil {
		t.Fatal("unsafe hardlink destination accepted")
	}
	if _, err := s.Symlink(ctx, "/etc/passwd", "escape"); err == nil {
		t.Fatal("absolute symlink target accepted")
	}
}
