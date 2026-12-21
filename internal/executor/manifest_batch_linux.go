package executor

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/payload"
)

const manifestBatchSize = 128

func validManifestBatch(root string, start, count int64) bool {
	return posix.SafeRelativePath(root) && start >= 0 && count > 0 && count <= manifestBatchSize && start <= 10000-count
}

// CreateManifestFiles amortizes SSH and identity checks over bounded requests.
// A failed or unconfirmed write is never retried.
func (s *Supervisor) CreateManifestFiles(ctx context.Context, root string, seed uint64, count int) (OpResult, error) {
	return s.createNumberedFiles(ctx, root, "manifest_write", seed, count, 10000, 64)
}

// CreatePaginationFiles publishes the same one-byte numbered entries as the
// sequential path. Neither directory handle is opened until every file closes.
func (s *Supervisor) CreatePaginationFiles(ctx context.Context, root string, count int) (OpResult, error) {
	return s.createNumberedFiles(ctx, root, "pagination_write", 0, count, 5000, 1)
}

func (s *Supervisor) createNumberedFiles(ctx context.Context, root, op string, seed uint64, count, limit, size int) (OpResult, error) {
	if count < 1 || count > limit || !posix.SafeRelativePath(root) {
		return OpResult{}, fmt.Errorf("invalid manifest dataset")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var total OpResult
	for start := 0; start < count; start += manifestBatchSize {
		n := min(manifestBatchSize, count-start)
		r, err := s.exchange(ctx, frame{header: header{Op: op}, Path: root, Seed: seed, Offset: int64(start), Size: int64(n)})
		total.Bytes += r.Result.Bytes
		total.Errno = r.Result.Errno
		if err != nil {
			return total, fmt.Errorf("manifest entries starting at %d: %w", start, err)
		}
		if total.Errno != 0 {
			return total, nil
		}
		if r.Result.Bytes != int64(n*size) {
			s.broken = true
			return total, fmt.Errorf("short manifest batch at %d", start)
		}
	}
	return total, nil
}

// TreeBatchSize limits the payload and paths in a single helper request.
const TreeBatchSize = 128
const treeFileSize = 256

func validTreeBatch(names []string, data []byte) bool {
	if len(names) == 0 || len(names) > TreeBatchSize || len(data) != len(names)*treeFileSize {
		return false
	}
	for i, name := range names {
		if len(name) > 1024 || !strings.HasPrefix(name, "dataset/") || !posix.SafeRelativePath(name) || (i > 0 && name <= names[i-1]) {
			return false
		}
	}
	return true
}

// WriteTreeBatch only publishes independent leaves in pre-created directories.
// The expected manifest is written separately after every close succeeds.
func (s *Supervisor) WriteTreeBatch(ctx context.Context, names []string, data []byte) (OpResult, error) {
	if !validTreeBatch(names, data) {
		return OpResult{}, fmt.Errorf("invalid tree batch")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "tree_write"}, Path: "dataset", Names: names, Data: data})
	if err == nil && r.Result.Errno == 0 && r.Result.Bytes != int64(len(data)) {
		s.broken = true
		return r.Result, fmt.Errorf("short tree batch at %s", names[0])
	}
	return r.Result, err
}

// Only the coordinator opens paths and updates ownership. A slow close holds
// one slot, not the whole batch. Drain all descriptors before returning.
func writeManifestBatch(ctx context.Context, root *posix.Root, f frame) (int64, error) {
	count := int(f.Size)
	if f.Op == "tree_write" {
		count = len(f.Names)
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	slots := make(chan struct{}, posix.StableManifestWorkers)
	errs := make([]error, count)
	sizes := make([]int64, count)
	var wg sync.WaitGroup
	for i := range count {
		slots <- struct{}{}
		if ctx.Err() != nil {
			<-slots
			break
		}
		var name string
		var data []byte
		if f.Op == "tree_write" {
			name = f.Names[i]
			data = f.Data[i*treeFileSize : (i+1)*treeFileSize]
		} else if f.Op == "pagination_write" {
			index := f.Offset + int64(i)
			name = fmt.Sprintf("%s/f%05d", f.Path, index)
			data = []byte{byte(index)}
		} else {
			index := f.Offset + int64(i)
			name = fmt.Sprintf("%s/f-%05d", f.Path, index)
			data = make([]byte, 64)
			payload.Fill(data, f.Seed, name, uint64(index+1), 0)
		}
		file, err := root.OpenFile(name, true)
		if err != nil {
			<-slots
			errs[i] = fmt.Errorf("create %s: %w", name, err)
			break
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-slots }()
			n, e := posix.FullWrite(file, data)
			sizes[i] = n
			if e = errors.Join(e, file.Close()); e != nil {
				errs[i] = fmt.Errorf("write %s: %w", name, e)
				cancel()
			}
		}()
	}
	wg.Wait()
	var total int64
	for _, n := range sizes {
		total += n
	}
	if err := errors.Join(errs...); err != nil {
		return total, err
	}
	return total, ctx.Err()
}
