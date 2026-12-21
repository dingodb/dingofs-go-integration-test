package cases

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"dingofs-test/internal/check"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/executor"
)

type plannedEntry struct {
	path string
	data []byte // nil denotes a directory
}

// Each level adds one directory to the spine and three sibling branches
// under it. Only the spine grows deeper. Build the oracle before any DFS I/O.
func deepManifestPlan(seed uint64) ([]plannedEntry, []byte, error) {
	entries := make([]plannedEntry, 0, 3264)
	parent := ""
	for level := 1; level <= 48; level++ {
		parent += fmt.Sprintf("level_%04d", level)
		for branch := 0; branch <= 3; branch++ {
			prefix, dir := "main", parent
			if branch > 0 {
				prefix = fmt.Sprintf("branch_%04d", branch)
				dir += "/" + prefix
			}
			entries = append(entries, plannedEntry{path: dir})
			for i := 1; i <= 16; i++ {
				name := fmt.Sprintf("%s/%s_file_%04d.dat", dir, prefix, i)
				payload, err := check.Payload(seed, name, 1, 0, 256)
				if err != nil {
					return nil, nil, err
				}
				entries = append(entries, plannedEntry{path: name, data: payload})
			}
		}
		parent += "/"
	}
	// Fixed-width components ensure lexical order matches the helper's walk.
	slices.SortFunc(entries, func(a, b plannedEntry) int { return strings.Compare(a.path, b.path) })
	var want bytes.Buffer
	for _, entry := range entries {
		if entry.data == nil {
			posix.WriteContentRecord(&want, entry.path, "directory", 0, "")
		} else {
			posix.WriteContentRecord(&want, entry.path, "file", int64(len(entry.data)), fmt.Sprintf("%x", sha256.Sum256(entry.data)))
		}
	}
	return entries, want.Bytes(), nil
}

func firstManifestRead(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	step, err := begin("按创建计划写入深树和独立清单")
	if err != nil {
		return err
	}
	dir, ok := c.Client.(DirectoryClient)
	if !ok {
		return fmt.Errorf("missing directory capability")
	}
	entries, want, err := deepManifestPlan(c.Seed)
	if err != nil {
		return err
	}
	if err = createTestDirectory(step, dir, "dataset"); err != nil {
		return err
	}
	if err = publishDeepTree(step, c.Client, dir, entries); err != nil {
		return err
	}
	// The file is a sibling of the scanned tree, never a scan input.
	if err = writeTestFile(step, c.Client, "expected.manifest", want); err != nil {
		return err
	}
	if err = c.Checks.Length("entries-created", 3264, int64(len(entries))); err != nil {
		return err
	}
	if err = finalConsistencyBarrier(step, c, "manifest-published"); err != nil {
		return err
	}
	step, err = begin("两读端各自遍历后首次打开清单")
	if err != nil {
		return err
	}
	return compareFirstReads(step, c, want)
}

func compareFirstReads(ctx context.Context, c *CaseContext, want []byte) error {
	type sample struct {
		summary          executor.ManifestSummary
		data             []byte
		scanErr, readErr error
	}
	roles := []string{"client2", "client3"}
	samples := make([]sample, len(roles))
	var wg sync.WaitGroup
	for i, role := range roles {
		wg.Add(1)
		go func() {
			defer wg.Done()
			client := c.Clients[role]
			scanner, ok := client.(ManifestClient)
			s := &samples[i]
			if !ok {
				s.scanErr = fmt.Errorf("missing manifest reader %s", role)
				return
			}
			summary, op, e := scanStableManifest(ctx, scanner, "dataset")
			s.summary = summary
			s.scanErr = operation(role+" scan", op, e)
			// Do not let a directory mismatch mask the first-read failure.
			data, op, e := client.ReadFile(ctx, "expected.manifest")
			s.data = data
			s.readErr = operation(role+" first read", op, e)
		}()
	}
	wg.Wait()
	digest := fmt.Sprintf("%x", sha256.Sum256(want))
	var errs []error
	for i, s := range samples {
		label := roles[i] + "/"
		if s.scanErr == nil {
			errs = append(errs, c.Checks.Bool(label+"counts", true, s.summary.Entries == 3264 && s.summary.Files == 3072 && s.summary.Directories == 192),
				c.Checks.Bool(label+"tree", true, s.summary.ContentSHA256 == digest))
			if s.summary.ContentSHA256 != digest {
				errs = append(errs, fmt.Errorf("%scontent manifest expected %s, got %s", label, digest, s.summary.ContentSHA256))
			}
		} else {
			errs = append(errs, s.scanErr)
		}
		if s.readErr == nil {
			errs = append(errs, c.Checks.Length(label+"length", int64(len(want)), int64(len(s.data))), c.Checks.Content(label+"first", want, s.data))
		} else {
			errs = append(errs, s.readErr)
		}
	}
	return errors.Join(errs...)
}

// Create directories on the coordinator before their children. Each batch
// contains only distinct data leaves. The manifest itself is never batched.
func publishDeepTree(ctx context.Context, client Client, dir DirectoryClient, entries []plannedEntry) error {
	writer, batched := client.(interface {
		WriteTreeBatch(context.Context, []string, []byte) (executor.OpResult, error)
	})
	var names []string
	var data []byte
	flush := func() error {
		if len(names) == 0 {
			return nil
		}
		op, err := writer.WriteTreeBatch(ctx, names, data)
		if err = operation("write tree batch "+names[0], op, err); err != nil {
			return err
		}
		if op.Bytes != int64(len(data)) {
			return fmt.Errorf("short tree batch at %s: %d of %d", names[0], op.Bytes, len(data))
		}
		names = names[:0]
		data = data[:0]
		return nil
	}
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return err
		}
		path := "dataset/" + entry.path
		switch {
		case entry.data == nil:
			if err := createTestDirectory(ctx, dir, path); err != nil {
				return err
			}
		case !batched:
			if err := writeTestFile(ctx, client, path, entry.data); err != nil {
				return err
			}
		default:
			names = append(names, path)
			data = append(data, entry.data...)
			if len(names) == executor.TreeBatchSize {
				if err := flush(); err != nil {
					return err
				}
			}
		}
	}
	return flush()
}

func scanStableManifest(ctx context.Context, client ManifestClient, path string) (executor.ManifestSummary, executor.OpResult, error) {
	if reader, ok := client.(interface {
		BuildStableManifest(context.Context, string) (executor.ManifestSummary, executor.OpResult, error)
	}); ok {
		return reader.BuildStableManifest(ctx, path)
	}
	return client.BuildManifest(ctx, path)
}
