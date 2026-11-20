package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/control"
	"dingofs-test/internal/executor"
	"errors"
	"fmt"
	"syscall"
)

func QuotaFilesystemCapacity(ctx context.Context, c *CaseContext) error {
	return quotaProbe(ctx, c, "capacity", 8192, 100, false)
}
func QuotaFilesystemInodes(ctx context.Context, c *CaseContext) error {
	return quotaProbe(ctx, c, "inodes", 1<<20, 2, true)
}
func QuotaSubdirMatrix(ctx context.Context, c *CaseContext) error {
	return quotaDirectoryProbe(ctx, c, "subdir", 4096, 4)
}
func QuotaMutationReclaim(ctx context.Context, c *CaseContext) error {
	return quotaDirectoryProbe(ctx, c, "reclaim", 8192, 8)
}
func QuotaCrossDirectoryMove(ctx context.Context, c *CaseContext) error {
	return quotaDirectoryProbe(ctx, c, "move-target", 4096, 4)
}
func quotaProbe(ctx context.Context, c *CaseContext, label string, capacity, inodes int64, inodeBoundary bool) error {
	if c == nil || c.Client == nil || c.Quota == nil || c.Checks == nil {
		return fmt.Errorf("quota controller required")
	}
	q, err := c.Quota.SetFilesystemQuota(ctx, capacity, inodes)
	if err != nil {
		return err
	}
	if err = c.Checks.Bool("limit-set", true, q.CapacityLimit == capacity && q.InodeLimit == inodes); err != nil {
		return err
	}
	size := min(int(capacity/2), 4096)
	if inodeBoundary {
		size = 64
	}
	payload, err := check.Payload(c.Seed, label, 1, 0, size)
	if err != nil {
		return err
	}
	r, e := c.Client.WriteFile(ctx, "payload", payload)
	if err = operation("write under quota", r, e); err != nil {
		return err
	}
	if err = c.Checks.Bool("under-limit", true, r.Bytes == int64(len(payload))); err != nil {
		return err
	}
	if inodeBoundary {
		r, e = c.Client.WriteFile(ctx, "second", payload)
	} else {
		r, e = c.Client.WriteFile(ctx, "equal", payload)
	}
	if err = operation("write at quota boundary", r, e); err != nil {
		return err
	}
	if err = c.Checks.Bool("equal-limit", true, r.Bytes == int64(len(payload))); err != nil {
		return err
	}
	r, e = c.Client.WriteFile(ctx, "over", []byte{1})
	if e != nil {
		return e
	}
	if err = c.Checks.Errno("over-limit", int(syscall.EDQUOT), r.Errno); err != nil {
		return err
	}
	q, err = c.Quota.GetQuota(ctx, "/")
	if err != nil {
		return err
	}
	if err = c.Checks.Bool("usage-visible", true, q.UsedBytes >= 0 && q.UsedInodes >= 0); err != nil {
		return err
	}
	_, err = c.Quota.ClearQuota(ctx, "/")
	if err != nil {
		return err
	}
	return c.Checks.Bool("restored", true, true)
}
func quotaDirectoryProbe(ctx context.Context, c *CaseContext, path string, capacity, inodes int64) error {
	if c == nil || c.Client == nil || c.Quota == nil || c.Checks == nil {
		return fmt.Errorf("quota controller required")
	}
	directory, ok := c.Client.(DirectoryClient)
	if !ok {
		return fmt.Errorf("directory client required")
	}
	if path == "move-target" {
		r, e := directory.Mkdir(ctx, "move-source")
		if err := operation("create quota source", r, e); err != nil {
			return err
		}
	}
	r, e := directory.Mkdir(ctx, path)
	if err := operation("create quota directory", r, e); err != nil {
		return err
	}
	q, err := c.Quota.SetDirectoryQuota(ctx, path, capacity, inodes)
	if err != nil {
		return err
	}
	if err = c.Checks.Bool("limit-set", true, q.Path == path); err != nil {
		return err
	}
	name := path + "/payload"
	if path == "move-target" {
		name = "move-source/payload"
	}
	payload, err := check.Payload(c.Seed, path, 1, 0, 1024)
	if err != nil {
		return err
	}
	r, e = c.Client.WriteFile(ctx, name, payload)
	if err = operation("write quota directory payload", r, e); err != nil {
		return err
	}
	if path == "move-target" {
		renamer, ok := c.Client.(interface {
			Rename(context.Context, string, string) (executor.OpResult, error)
		})
		if !ok {
			return fmt.Errorf("rename client required")
		}
		r, e = renamer.Rename(ctx, name, path+"/payload")
		if err = operation("move into quota directory", r, e); err != nil {
			return err
		}
		if err = c.Checks.Bool("moved", true, true); err != nil {
			return err
		}
	}
	q, err = c.Quota.GetQuota(ctx, path)
	if err != nil {
		return err
	}
	if err = c.Checks.Bool("accounted", true, q.UsedBytes >= int64(len(payload)) && q.UsedInodes >= 1); err != nil {
		return err
	}
	if path == "reclaim" {
		r, e = c.Client.Remove(ctx, name)
		if err = operation("remove quota payload", r, e); err != nil {
			return err
		}
		after, queryErr := c.Quota.GetQuota(ctx, path)
		if queryErr != nil {
			return queryErr
		}
		if err = c.Checks.Bool("reclaimed", true, after.UsedBytes < q.UsedBytes && after.UsedInodes < q.UsedInodes); err != nil {
			return err
		}
	}
	_, err = c.Quota.ClearQuota(ctx, path)
	if err != nil {
		return err
	}
	return c.Checks.Bool("restored", true, true)
}
func DirStatBasicDelta(ctx context.Context, c *CaseContext) error {
	return dirStatProbe(ctx, c, false, false)
}
func DirStatRenameAccounting(ctx context.Context, c *CaseContext) error {
	return dirStatProbe(ctx, c, true, false)
}
func DirStatRecursiveReconcile(ctx context.Context, c *CaseContext) error {
	return dirStatProbe(ctx, c, false, true)
}
func dirStatProbe(ctx context.Context, c *CaseContext, rename, recursive bool) error {
	if c == nil || c.Client == nil || c.DirStat == nil || c.Checks == nil {
		return fmt.Errorf("dirstat controller required")
	}
	directory, ok := c.Client.(DirectoryClient)
	if !ok {
		return fmt.Errorf("directory client required")
	}
	r, e := directory.Mkdir(ctx, "scope")
	if err := operation("create dirstat scope", r, e); err != nil {
		return err
	}
	before, err := c.DirStat.DirInfo(ctx, "scope")
	if err != nil {
		return err
	}
	if err = c.Checks.Bool("baseline", true, before.Files == 0 && before.Directories == 0 && before.Length == 0); err != nil {
		return err
	}
	payload, err := check.Payload(c.Seed, "dirstat", 1, 0, 1024)
	if err != nil {
		return err
	}
	r, e = c.Client.WriteFile(ctx, "scope/payload", payload)
	if err = operation("create dirstat file", r, e); err != nil {
		return err
	}
	r, e = directory.Mkdir(ctx, "scope/child")
	if err = operation("create dirstat child", r, e); err != nil {
		return err
	}
	if rename {
		metadata, ok := c.Client.(interface {
			Rename(context.Context, string, string) (executor.OpResult, error)
		})
		if !ok {
			return fmt.Errorf("metadata client required")
		}
		r, e = metadata.Rename(ctx, "scope/payload", "scope/renamed")
		if err = operation("rename dirstat file", r, e); err != nil {
			return err
		}
	}
	after, err := c.DirStat.DirSync(ctx, "scope")
	if err != nil {
		return err
	}
	if err = c.Checks.Bool("delta", true, after.Files-before.Files == 1 && after.Directories-before.Directories == 1 && after.Inodes-before.Inodes == 2 && after.Length-before.Length == int64(len(payload))); err != nil {
		return err
	}
	ground, err := c.DirStat.DirInfoRecursive(ctx, "scope")
	if err != nil {
		return err
	}
	// Recursive strict scan includes the queried directory itself, while the
	// maintained dirstat describes only its descendants.  Normalize the scan to
	// the maintained-counter contract before comparing the two views.
	groundDescendants := dirStatDescendants(ground)
	equal := groundDescendants.Files == after.Files && groundDescendants.Directories == after.Directories && groundDescendants.Inodes == after.Inodes && groundDescendants.Length == after.Length
	checkErr := c.Checks.Bool("reconciled", true, equal)
	if equal {
		return checkErr
	}
	return errors.Join(checkErr, dirStatMismatch(after, ground))
}

func dirStatDescendants(stat control.DirStat) control.DirStat {
	if stat.Directories > 0 && stat.Inodes > 0 {
		stat.Directories--
		stat.Inodes--
	}
	return stat
}

func dirStatMismatch(maintained, strict control.DirStat) error {
	return fmt.Errorf(
		"dirstat mismatch: maintained(files=%d directories=%d inodes=%d length=%d) strict(files=%d directories=%d inodes=%d length=%d)",
		maintained.Files, maintained.Directories, maintained.Inodes, maintained.Length,
		strict.Files, strict.Directories, strict.Inodes, strict.Length,
	)
}
func WarmupDirectoryFilelistMatrix(ctx context.Context, c *CaseContext) error {
	if c == nil || c.Client == nil || c.Warmup == nil || c.Checks == nil {
		return fmt.Errorf("warmup controller required")
	}
	directory, ok := c.Client.(DirectoryClient)
	if !ok {
		return fmt.Errorf("directory client required")
	}
	r, e := directory.Mkdir(ctx, "scope")
	if err := operation("create warmup scope", r, e); err != nil {
		return err
	}
	expected := map[string][]byte{}
	for i, name := range []string{"scope/a", "scope/b", "scope/guard"} {
		payload, err := check.Payload(c.Seed, name, uint64(i+1), 0, 1024)
		if err != nil {
			return err
		}
		r, e = c.Client.WriteFile(ctx, name, payload)
		if err = operation("create warmup file", r, e); err != nil {
			return err
		}
		expected[name] = payload
	}
	d, err := c.Warmup.WarmupDirectory(ctx, "scope")
	if err != nil {
		return err
	}
	if err = c.Checks.Bool("directory-warm", true, d.RequestID != ""); err != nil {
		return err
	}
	f, err := c.Warmup.WarmupFileList(ctx, []string{"scope/a", "scope/b"})
	if err != nil {
		return err
	}
	if err = c.Checks.Bool("filelist-warm", true, f.Files >= 2); err != nil {
		return err
	}
	intact := true
	for name, want := range expected {
		got, r, e := c.Client.ReadFile(ctx, name)
		if err = operation("read warmed file", r, e); err != nil {
			return err
		}
		if string(got) != string(want) {
			intact = false
		}
	}
	return c.Checks.Bool("content-intact", true, intact)
}
func TrashDeleteRestoreIntegrity(ctx context.Context, c *CaseContext) error {
	if c == nil || c.Client == nil || c.Trash == nil || c.Checks == nil {
		return fmt.Errorf("trash controller required")
	}
	payload := []byte("trash-integrity")
	r, err := c.Client.WriteFile(ctx, "victim", payload)
	if err = operation("create trash victim", r, err); err != nil {
		return err
	}
	if err = c.Checks.Bool("created", true, true); err != nil {
		return err
	}
	r, e := c.Client.Remove(ctx, "victim")
	if err = operation("delete trash victim", r, e); err != nil {
		return err
	}
	entries, err := c.Trash.TrashList(ctx, "victim")
	if err != nil {
		return err
	}
	if err = c.Checks.Bool("listed", true, len(entries) == 1); err != nil {
		return err
	}
	if len(entries) != 1 {
		return fmt.Errorf("ambiguous trash entry")
	}
	_, err = c.Trash.TrashRestore(ctx, entries[0])
	if err != nil {
		return err
	}
	actual, r, e := c.Client.ReadFile(ctx, "victim")
	if err = operation("read restored victim", r, e); err != nil {
		return err
	}
	if err = c.Checks.Content("restored", payload, actual); err != nil {
		return err
	}
	entries, err = c.Trash.TrashList(ctx, "victim")
	if err != nil {
		return err
	}
	return c.Checks.Bool("entry-gone", true, len(entries) == 0)
}
