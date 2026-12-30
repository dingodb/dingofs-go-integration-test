package cases

import (
	"context"
	"maps"
	"strings"
	"testing"

	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
)

type xattrLinkFaultClient struct {
	*semanticsClient
	fault string
}

func (f *xattrLinkFaultClient) SetXattr(ctx context.Context, path, key string, value []byte, flags int) (executor.OpResult, error) {
	if f.fault == "discard-old-attribute" && string(value) == "old" {
		return executor.OpResult{}, nil
	}
	if f.fault == "overwrite-neighbour" && key == "user.middle" && flags == xattrReplace {
		f.xattrs[path]["user.alpha"] = []byte("damaged")
	}
	r, err := f.semanticsClient.SetXattr(ctx, path, key, value, flags)
	if r.Errno != 0 {
		switch f.fault {
		case "ignore-flags":
			r.Errno = 0
		case "corrupt-after-rejection":
			f.xattrs[path]["user.omega"] = []byte("damaged")
		case "leak-missing-key":
			if flags == xattrReplace {
				f.xattrs[path][key] = value
			}
		}
	}
	return r, err
}

func (f *xattrLinkFaultClient) RemoveXattr(ctx context.Context, path, key string) (executor.OpResult, error) {
	if f.fault == "damage-surviving-value" {
		f.xattrs[path]["user.omega"] = []byte("damaged")
	}
	return f.semanticsClient.RemoveXattr(ctx, path, key)
}

func (f *xattrLinkFaultClient) Link(ctx context.Context, source, alias string) (executor.OpResult, error) {
	r, err := f.semanticsClient.Link(ctx, source, alias)
	if f.fault == "copy-attributes-on-link" {
		f.xattrs[alias] = maps.Clone(f.xattrs[source])
	}
	return r, err
}

func (f *xattrLinkFaultClient) Remove(ctx context.Context, path string) (executor.OpResult, error) {
	if f.fault == "ignore-unlink" {
		return executor.OpResult{}, nil
	}
	return f.semanticsClient.Remove(ctx, path)
}

func (f *xattrLinkFaultClient) Lstat(ctx context.Context, path string) (executor.FileMetadata, executor.OpResult, error) {
	m, r, err := f.semanticsClient.Lstat(ctx, path)
	switch f.fault {
	case "zero-inode":
		m.Inode = 0
	case "wrong-reader-inodes":
		m.Inode++
	case "wrong-source-inode":
		if path == "source" {
			m.Inode++
		}
	case "stale-link-count":
		if path == "alias" {
			m.Nlink = 2
		}
	}
	return m, r, err
}

func (f *xattrLinkFaultClient) RenameReplace(ctx context.Context, a, b string) (executor.OpResult, error) {
	if f.fault == "lost-source-on-noop" {
		return f.Remove(ctx, a)
	}
	return f.semanticsClient.RenameReplace(ctx, a, b)
}

func (f *xattrLinkFaultClient) StatFollow(ctx context.Context, path string) (executor.FileMetadata, executor.OpResult, error) {
	m, r, err := f.semanticsClient.StatFollow(ctx, path)
	if f.fault == "wrong-followed-inode" {
		m.Inode++
	}
	return m, r, err
}

func TestXattrAndHardlinkRejectFalsePasses(t *testing.T) {
	for _, tc := range []struct {
		id, fault  string
		readerOnly bool
	}{
		{"xattr.unlink_recreate_isolation", "discard-old-attribute", false},
		{"data.symlink_semantics", "wrong-followed-inode", true},
		{"xattr.namespace_mutation_matrix", "ignore-flags", false},
		{"xattr.namespace_mutation_matrix", "corrupt-after-rejection", false},
		{"xattr.namespace_mutation_matrix", "leak-missing-key", false},
		{"xattr.namespace_mutation_matrix", "overwrite-neighbour", false},
		{"xattr.namespace_mutation_matrix", "damage-surviving-value", false},
		{"xattr.rename_preservation", "zero-inode", false},
		{"xattr.cross_directory_move_preservation", "zero-inode", false},
		{"xattr.truncate_preservation", "zero-inode", false},
		{"xattr.hardlink_inode_sharing", "copy-attributes-on-link", false},
		{"xattr.hardlink_inode_sharing", "wrong-source-inode", true},
		{"data.hardlink_inode_coherence", "lost-source-on-noop", false},
		{"data.hardlink_inode_coherence", "ignore-unlink", false},
		{"data.hardlink_inode_coherence", "wrong-reader-inodes", true},
		{"data.hardlink_inode_coherence", "stale-link-count", true},
	} {
		t.Run(tc.id+"/"+tc.fault, func(t *testing.T) {
			scenario, ok := Lookup(tc.id)
			if !ok {
				t.Fatal(tc.id)
			}
			ledger, err := check.New(scenario.Spec)
			if err != nil {
				t.Fatal(err)
			}
			base := newSemanticsClient()
			client := &xattrLinkFaultClient{base, tc.fault}
			c := &CaseContext{Client: client, Reader: client, Checks: ledger, WriterMetadata: base, WriterDirectory: base, WriterMutation: base}
			if tc.readerOnly {
				c.Client = base
			}
			if err := scenario.Run(context.Background(), c); err == nil {
				t.Fatalf("accepted %s", tc.fault)
			} else if tc.fault == "leak-missing-key" && !strings.Contains(err.Error(), "user.missing") {
				t.Fatalf("missing unexpected key in evidence: %v", err)
			}
		})
	}
}
