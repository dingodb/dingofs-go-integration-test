package cases

import (
	"context"
	"dingofs-test/internal/executor"
	"errors"
	"fmt"
	"time"
)

type pagedDirectory interface {
	ReadDirPagesAt(context.Context, string, int) ([][]string, executor.OpResult, error)
}

func ReaddirPagination(ctx context.Context, c *CaseContext) error {
	if c == nil {
		return fmt.Errorf("case context required")
	}
	return readdirPagination(ctx, c, c.paramInt("file_count", 5000), c.paramInt("page_size", 257))
}

func readdirPagination(ctx context.Context, c *CaseContext, count, pageSize int) error {
	return phasesReaddirPagination(ctx, c, count, pageSize, directMetadataPhase(ctx))
}

func phasesReaddirPagination(ctx context.Context, c *CaseContext, count, pageSize int, begin workflowBegin) error {
	var phaseErr error
	ctx, phaseErr = begin("创建分页目录数据集")
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Reader == nil || c.WriterDirectory == nil || c.ReaderDirectory == nil || c.ReaderMetadata == nil || c.Checks == nil {
		return fmt.Errorf("writer, reader, directories, metadata and checks required")
	}
	writerPages, ok := c.WriterDirectory.(pagedDirectory)
	if !ok {
		return fmt.Errorf("writer does not support paged readdir")
	}
	readerPages, ok := c.ReaderDirectory.(pagedDirectory)
	if !ok {
		return fmt.Errorf("reader does not support paged readdir")
	}
	if count < 1 || count > 5000 || pageSize < 1 || pageSize > 4096 {
		return fmt.Errorf("invalid pagination parameters")
	}
	dir := c.paramString("directory", "many")
	r, e := c.WriterDirectory.Mkdir(ctx, dir)
	if e = operation("writer mkdir", r, e); e != nil {
		return e
	}
	expected := make(map[string]bool, count)
	batch, canBatch := c.Client.(interface {
		CreatePaginationFiles(context.Context, string, int) (executor.OpResult, error)
	})
	if canBatch {
		r, e = batch.CreatePaginationFiles(ctx, dir, count)
		if e = operation("writer create pagination dataset", r, e); e != nil {
			return e
		}
		if r.Bytes != int64(count) {
			return c.Checks.Length("writer-count", int64(count), r.Bytes)
		}
	}
	for i := 0; i < count; i++ {
		name := fmt.Sprintf("f%05d", i)
		expected[name] = true
		if canBatch {
			continue
		}
		r, e = c.Client.WriteFile(ctx, dir+"/"+name, []byte{byte(i)})
		if e = operation("writer create", r, e); e != nil {
			return e
		}
		if r.Bytes != 1 {
			return c.Checks.Length("writer-count", int64(count), int64(i))
		}
	}
	if e = c.Checks.Length("writer-count", int64(count), int64(count)); e != nil {
		return e
	}
	ctx, phaseErr = begin("两端分页扫描并比对清单")
	if phaseErr != nil {
		return phaseErr
	}
	pages, r, e := writerPages.ReadDirPagesAt(ctx, dir, pageSize)
	if e = operation("writer paged readdir", r, e); e != nil {
		return e
	}
	if e = checkPages(c, "writer", pages, expected, pageSize); e != nil {
		return e
	}
	window, e := visibilityWindow(c.ConsistencyWindow)
	if e != nil {
		return e
	}
	started := time.Now()
	if c.ConsistencyContract == "final-consistency" {
		if err := waitFinalBoundary(ctx, started, window); err != nil {
			return err
		}
	}
	for {
		pages, r, e = readerPages.ReadDirPagesAt(ctx, dir, pageSize)
		if e = operation("reader paged readdir", r, e); e != nil {
			return e
		}
		valid, exact := pageStatus(pages, expected, pageSize)
		if !valid {
			return c.Checks.Bool("reader-pages-valid", true, false)
		}
		if exact {
			break
		}
		if time.Since(started) >= window {
			return c.Checks.Bool("reader-manifest", true, false)
		}
		if e = pauseForVisibility(ctx, window-time.Since(started)); e != nil {
			return e
		}
	}
	if e = errors.Join(c.Checks.Bool("reader-pages-valid", true, true), c.Checks.Bool("reader-manifest", true, true)); e != nil {
		return e
	}
	ctx, phaseErr = begin("抽样核验文件属性")
	if phaseErr != nil {
		return phaseErr
	}
	for i := 0; i < count; i += max(1, count/10) {
		name := fmt.Sprintf("%s/f%05d", dir, i)
		meta, r, e := c.ReaderMetadata.Stat(ctx, name)
		if e = operation("reader sample stat", r, e); e != nil {
			return e
		}
		if meta.IsDir || meta.Size != 1 {
			return c.Checks.Bool("sample-stat", true, false)
		}
	}
	return c.Checks.Bool("sample-stat", true, true)
}

func checkPages(c *CaseContext, prefix string, pages [][]string, expected map[string]bool, pageSize int) error {
	valid, exact := pageStatus(pages, expected, pageSize)
	if e := c.Checks.Bool(prefix+"-pages-valid", true, valid); e != nil {
		return e
	}
	return c.Checks.Bool(prefix+"-manifest", true, exact)
}

func pageStatus(pages [][]string, expected map[string]bool, pageSize int) (bool, bool) {
	seen := make(map[string]bool, len(expected))
	for _, page := range pages {
		if len(page) == 0 || len(page) > pageSize {
			return false, false
		}
		for _, name := range page {
			if seen[name] || !expected[name] {
				return false, false
			}
			seen[name] = true
		}
	}
	return true, len(seen) == len(expected)
}
