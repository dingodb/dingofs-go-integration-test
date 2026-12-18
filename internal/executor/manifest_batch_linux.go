package executor

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/payload"
)

const manifestBatchSize = 64

func validManifestBatch(root string, start, count int64) bool {
	return posix.SafeRelativePath(root) && start >= 0 && count > 0 && count <= manifestBatchSize && start <= 10000-count
}

// CreateManifestFiles amortizes SSH and identity checks over bounded requests.
// A failed or unconfirmed write is never retried.
func (s *Supervisor) CreateManifestFiles(ctx context.Context, root string, seed uint64, count int) (OpResult, error) {
	if count < 1 || count > 10000 || !posix.SafeRelativePath(root) {
		return OpResult{}, fmt.Errorf("invalid manifest dataset")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var total OpResult
	for start := 0; start < count; start += manifestBatchSize {
		n := min(manifestBatchSize, count-start)
		r, err := s.exchange(ctx, frame{header: header{Op: "manifest_write"}, Path: root, Seed: seed, Offset: int64(start), Size: int64(n)})
		total.Bytes += r.Result.Bytes
		total.Errno = r.Result.Errno
		if err != nil {
			return total, fmt.Errorf("manifest entries starting at %d: %w", start, err)
		}
		if total.Errno != 0 {
			return total, nil
		}
		if r.Result.Bytes != int64(n*64) {
			s.broken = true
			return total, fmt.Errorf("short manifest batch at %d", start)
		}
	}
	return total, nil
}

// Only the coordinator opens paths and updates the root's ownership maps.
// Workers own distinct descriptors. Drain each wave before advancing or cleanup.
func writeManifestBatch(ctx context.Context, root *posix.Root, f frame) (int64, error) {
	const width = 4
	var total int64
	for start := f.Offset; start < f.Offset+f.Size; start += width {
		var wg sync.WaitGroup
		var errs [width]error
		var sizes [width]int64
		for i := range min(int64(width), f.Offset+f.Size-start) {
			if err := ctx.Err(); err != nil {
				errs[i] = err
				break
			}
			index := start + i
			name := fmt.Sprintf("%s/f-%05d", f.Path, index)
			file, err := root.OpenFile(name, true)
			if err != nil {
				errs[i] = fmt.Errorf("create %s: %w", name, err)
				break
			}
			wg.Add(1)
			go func() {
				defer wg.Done()
				var data [64]byte
				payload.Fill(data[:], f.Seed, name, uint64(index+1), 0)
				n, err := posix.FullWrite(file, data[:])
				sizes[i] = n
				if err = errors.Join(err, file.Close()); err != nil {
					errs[i] = fmt.Errorf("write %s: %w", name, err)
				}
			}()
		}
		wg.Wait()
		for _, n := range sizes {
			total += n
		}
		if err := errors.Join(errs[:]...); err != nil {
			return total, err
		}
	}
	return total, nil
}
