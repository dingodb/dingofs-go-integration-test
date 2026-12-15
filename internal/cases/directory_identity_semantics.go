package cases

import (
	"context"
	"crypto/sha256"
	"dingofs-test/internal/executor"
	"errors"
	"fmt"
	"slices"
	"time"
)

func createIdentityDirectory(ctx context.Context, c *CaseContext) ([]string, error) {
	directory := c.WriterDirectory
	if directory == nil {
		directory, _ = c.Client.(DirectoryClient)
	}
	if directory == nil {
		return nil, fmt.Errorf("writer directory capability required")
	}
	if r, e := directory.Mkdir(ctx, "identity-dir"); e != nil || r.Errno != 0 {
		return nil, operation("mkdir", r, e)
	}
	names := []string{"alpha", "beta", "gamma"}
	for _, n := range names {
		r, e := c.Client.WriteFile(ctx, "identity-dir/"+n, []byte("content-"+n))
		if e = operation("create "+n, r, e); e != nil {
			return nil, e
		}
	}
	return names, nil
}

func exactNames(want, got []string) bool {
	a := append([]string(nil), want...)
	b := append([]string(nil), got...)
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(a, b)
}

func ReaddirStatManifestConsistency(ctx context.Context, c *CaseContext) error {
	return phasesReaddirStatManifestConsistency(ctx, c, directMetadataPhase(ctx))
}

func phasesReaddirStatManifestConsistency(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	ctx, phaseErr := begin("创建目录清单样本")
	if phaseErr != nil {
		return phaseErr
	}
	want, err := createIdentityDirectory(ctx, c)
	if err != nil {
		return err
	}
	published := time.Now()
	if err := c.Checks.Length("baseline", 3, int64(len(want))); err != nil {
		return err
	}
	ctx, phaseErr = begin("核验读端目录项")
	if phaseErr != nil {
		return phaseErr
	}
	if c.ReaderDirectory == nil || c.ReaderMetadata == nil {
		return fmt.Errorf("reader directory metadata required")
	}
	if barrierErr := finalConsistencyBarrierAt(ctx, c, "directory_identity_semantics", published); barrierErr != nil {
		return barrierErr
	}
	names, r, err := c.ReaderDirectory.ReadDirAt(ctx, "identity-dir")
	if err = operation("reader readdir", r, err); err != nil {
		return err
	}
	setOK := exactNames(want, names)
	if err = c.Checks.Bool("exact-set", true, setOK); err != nil {
		return err
	}
	ctx, phaseErr = begin("核验读端文件身份")
	if phaseErr != nil {
		return phaseErr
	}
	seen := map[uint64]bool{}
	valid := setOK
	for _, n := range names {
		m, rr, e := c.ReaderMetadata.Stat(ctx, "identity-dir/"+n)
		if e = operation("reader stat", rr, e); e != nil {
			return e
		}
		valid = valid && !m.IsDir && m.Inode != 0 && !seen[m.Inode]
		seen[m.Inode] = true
	}
	if err = c.Checks.Bool("stat-identities", true, valid); err != nil {
		return err
	}
	ctx, phaseErr = begin("比对写端和读端清单")
	if phaseErr != nil {
		return phaseErr
	}
	wm, wok := c.Client.(ManifestClient)
	rm, rok := c.Reader.(ManifestClient)
	if !wok || !rok {
		return fmt.Errorf("manifest capability required")
	}
	a, rr, e := wm.BuildManifest(ctx, "identity-dir")
	if e = operation("writer manifest", rr, e); e != nil {
		return e
	}
	b, rr, e := rm.BuildManifest(ctx, "identity-dir")
	if e = operation("reader manifest", rr, e); e != nil {
		return e
	}
	return errors.Join(
		c.Checks.Bool("writer-manifest-expected", true, matchesIdentityFixture(a, want)),
		c.Checks.Bool("reader-manifest-expected", true, matchesIdentityFixture(b, want)),
		c.Checks.Bool("manifest-match", true, a.SHA256 == b.SHA256),
	)
}

func matchesIdentityFixture(summary executor.ManifestSummary, names []string) bool {
	count := int64(len(names))
	if summary.Entries != count || summary.Files != count || summary.Directories != 0 || len(summary.Samples) != len(names) {
		return false
	}
	// This three-file fixture fits entirely in the bounded manifest sample.
	paths := make([]string, 0, len(names))
	for _, entry := range summary.Samples {
		content := []byte("content-" + entry.Path)
		if entry.Type != "file" || entry.Size != int64(len(content)) || entry.ContentSHA256 != fmt.Sprintf("%x", sha256.Sum256(content)) {
			return false
		}
		paths = append(paths, entry.Path)
	}
	return exactNames(names, paths)
}

func ThreeClientConvergence(ctx context.Context, c *CaseContext) error {
	return phasesThreeClientConvergence(ctx, c, directMetadataPhase(ctx))
}

func phasesThreeClientConvergence(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	ctx, phaseErr := begin("建立写端目录身份基准")
	if phaseErr != nil {
		return phaseErr
	}
	want, err := createIdentityDirectory(ctx, c)
	if err != nil {
		return err
	}
	published := time.Now()
	writer := c.WriterMetadata
	if writer == nil {
		writer, _ = c.Client.(MetadataClient)
	}
	if writer == nil {
		return fmt.Errorf("writer metadata required")
	}
	expected := make(map[string]executor.FileMetadata, len(want))
	seen := make(map[uint64]bool, len(want))
	for _, name := range want {
		m, r, err := writer.Stat(ctx, "identity-dir/"+name)
		if err = operation("writer stat "+name, r, err); err != nil {
			return err
		}
		if m.IsDir || m.Inode == 0 || seen[m.Inode] || m.Size != int64(len("content-"+name)) {
			return fmt.Errorf("invalid writer baseline for %s: %w", name, c.Checks.Bool("baseline", true, false))
		}
		seen[m.Inode] = true
		expected[name] = m
	}
	if err := c.Checks.Length("baseline", 3, int64(len(expected))); err != nil {
		return err
	}
	ctx, phaseErr = begin("核验两个读端的目录项")
	if phaseErr != nil {
		return phaseErr
	}
	r1, ok1 := c.Clients["client2"].(DirectoryClient)
	r2, ok2 := c.Clients["client3"].(DirectoryClient)
	m1, mok1 := c.Clients["client2"].(MetadataClient)
	m2, mok2 := c.Clients["client3"].(MetadataClient)
	if !ok1 || !ok2 || !mok1 || !mok2 {
		return fmt.Errorf("two metadata readers required")
	}
	if barrierErr := finalConsistencyBarrierAt(ctx, c, "directory_identity_semantics", published); barrierErr != nil {
		return barrierErr
	}
	a, rr, e := r1.ReadDirAt(ctx, "identity-dir")
	if e = operation("reader1 readdir", rr, e); e != nil {
		return e
	}
	b, rr, e := r2.ReadDirAt(ctx, "identity-dir")
	if e = operation("reader2 readdir", rr, e); e != nil {
		return e
	}
	if e = c.Checks.Bool("reader1-set", true, exactNames(want, a)); e != nil {
		return e
	}
	if e = c.Checks.Bool("reader2-set", true, exactNames(want, b)); e != nil {
		return e
	}
	ctx, phaseErr = begin("比对三个客户端的文件身份")
	if phaseErr != nil {
		return phaseErr
	}
	for _, n := range want {
		x, rx, er := m1.Stat(ctx, "identity-dir/"+n)
		if er = operation("reader1 stat", rx, er); er != nil {
			return er
		}
		y, ry, er := m2.Stat(ctx, "identity-dir/"+n)
		if er = operation("reader2 stat", ry, er); er != nil {
			return er
		}
		for i, observed := range []executor.FileMetadata{x, y} {
			source := expected[n]
			if observed.IsDir || observed.Inode != source.Inode || observed.Size != source.Size {
				return fmt.Errorf("client%d stat %s: inode=%d size=%d, writer inode=%d size=%d: %w", i+2, n, observed.Inode, observed.Size, source.Inode, source.Size, c.Checks.Bool("identity-convergence", true, false))
			}
		}
	}
	return c.Checks.Bool("identity-convergence", true, true)
}

func PermissionChangeVisibility(ctx context.Context, c *CaseContext) error {
	return phasesPermissionChangeVisibility(ctx, c, directMetadataPhase(ctx))
}

func phasesPermissionChangeVisibility(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	ctx, phaseErr := begin("记录写端文件 inode")
	if phaseErr != nil {
		return phaseErr
	}
	mode := c.WriterMode
	if mode == nil {
		mode, _ = c.Client.(ModeClient)
	}
	if mode == nil {
		return fmt.Errorf("writer chmod required")
	}
	r, e := c.Client.WriteFile(ctx, "permission-file", []byte("data"))
	if e = operation("create", r, e); e != nil {
		return e
	}
	writerMetadata := c.WriterMetadata
	if writerMetadata == nil {
		writerMetadata, _ = c.Client.(MetadataClient)
	}
	if writerMetadata == nil {
		return fmt.Errorf("writer metadata required")
	}
	before, rr, e := writerMetadata.Stat(ctx, "permission-file")
	if e = operation("stat before", rr, e); e != nil {
		return e
	}
	if err := c.Checks.Bool("baseline", true, !before.IsDir && before.Inode != 0); err != nil {
		return err
	}
	ctx, phaseErr = begin("发布文件权限变更")
	if phaseErr != nil {
		return phaseErr
	}
	r, e = mode.Chmod(ctx, "permission-file", 0640)
	if e = operation("chmod", r, e); e != nil {
		return e
	}
	published := time.Now()
	if err := c.Checks.Errno("mutation", 0, r.Errno); err != nil {
		return err
	}
	ctx, phaseErr = begin("核验两个读端的权限和 inode")
	if phaseErr != nil {
		return phaseErr
	}
	if barrierErr := finalConsistencyBarrierAt(ctx, c, "directory_identity_semantics", published); barrierErr != nil {
		return barrierErr
	}
	m1, ok1 := c.Clients["client2"].(MetadataClient)
	m2, ok2 := c.Clients["client3"].(MetadataClient)
	if !ok1 || !ok2 {
		return fmt.Errorf("two metadata readers required")
	}
	a, ra, e := m1.Stat(ctx, "permission-file")
	if e = operation("reader1 stat", ra, e); e != nil {
		return e
	}
	b, rb, e := m2.Stat(ctx, "permission-file")
	if e = operation("reader2 stat", rb, e); e != nil {
		return e
	}
	return errorsJoin(c.Checks.Bool("reader1-mode", true, a.Mode == 0640), c.Checks.Bool("reader2-mode", true, b.Mode == 0640), c.Checks.Bool("same-inode", true, a.Inode == before.Inode && b.Inode == before.Inode))
}
