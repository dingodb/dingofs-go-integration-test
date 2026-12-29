package posix

import (
	"errors"
	"fmt"
	"os"
	"sync"
	"syscall"
	"time"
)

const (
	RandomWriteSequentialRead = "io.random_write_sequential_read"
	RandomWritePeerRead       = "io.random_write_peer_read"
	ParallelFilesSingle       = "io.parallel_files_single"
	ParallelFilesTriple       = "io.parallel_files_triple"
)

func IsFilePattern(id string) bool {
	switch id {
	case RandomWriteSequentialRead, RandomWritePeerRead, ParallelFilesSingle, ParallelFilesTriple:
		return true
	}
	return false
}

func IsSingleClientIO(id string) bool {
	return SingleRequestSizes(id) || id == RandomWriteSequentialRead || id == ParallelFilesSingle
}

// Use distinct data and permutation streams for each file even on a shared mount.
func PatternSeed(seed uint64, index int) uint64 {
	return seed ^ uint64(index+1)*0xd1b54a32d192ed03
}

func PatternFileName(round, index int) string {
	return fmt.Sprintf("pattern-%d-%d", round, index+1)
}

func filePatternPlan(id string, actor int, q ClientIORequest) (clientIOPlan, error) {
	var p clientIOPlan
	invalid := errors.New("invalid file pattern role, round or stage")
	parallel := id == ParallelFilesSingle || id == ParallelFilesTriple
	if q.Round > 1 || !parallel && q.Round != 0 || IsSingleClientIO(id) && actor != 0 {
		return p, invalid
	}
	owner := actor
	switch q.Stage {
	case "write":
		if id == RandomWritePeerRead && actor != 0 {
			return p, invalid
		}
		p.write, p.create, p.sync = true, true, true
	case "read":
		if id == RandomWritePeerRead {
			if actor != 1 {
				return p, invalid
			}
			owner = 0
		}
	case "shuffled":
		if !parallel || q.Round != 0 {
			return p, invalid
		}
	case "check-client2", "check-client3":
		if id != ParallelFilesTriple || actor != 0 {
			return p, invalid
		}
		owner = clientActor(q.Stage[len("check-"):])
		p.adopt = true
	default:
		return p, invalid
	}
	p.block = 4096
	if q.Round == 1 {
		p.block, p.direct = mib, true
	}
	p.blocks = 8 * mib / p.block
	p.shuffle = q.Round == 0 && (p.write || q.Stage == "shuffled")
	p.name = PatternFileName(q.Round, owner)
	p.patternIndex = owner
	return p, nil
}

// Prepare all descriptors on the helper thread, including ownership tracking.
// Only the per-file I/O runs concurrently. Workers never mutate the root maps.
func (r *Root) parallelFiles(id string, q ClientIORequest, base clientIOPlan) (v ClientIOEvidence, err error) {
	if q.Inode != 0 {
		return v, errors.New("unexpected single-mount inode")
	}
	var files [3]*os.File
	var plans [3]clientIOPlan
	var requests [3]ClientIORequest
	defer func() {
		for _, f := range files {
			if f != nil {
				err = errors.Join(err, f.Close())
			}
		}
	}()
	for i := range files {
		p := base
		p.name = PatternFileName(q.Round, i)
		p.patternIndex = i
		plans[i], requests[i] = p, q
		if !p.write {
			info := r.owned[p.name]
			if info == nil {
				return v, fmt.Errorf("unknown worker file %s", p.name)
			}
			requests[i].Inode = info.Sys().(*syscall.Stat_t).Ino
		}
		files[i], err = r.openClientIO(p, requests[i])
		if err != nil {
			return v, err
		}
	}
	v.Workers = make([]ClientIOEvidence, len(files))
	var errs [3]error
	var ready, done sync.WaitGroup
	start := make(chan struct{})
	var origin time.Time
	for i := range files {
		ready.Add(1)
		done.Add(1)
		go func() {
			defer done.Done()
			ready.Done()
			<-start
			v.Workers[i], errs[i] = r.runOpenedClientIO(id, 0, requests[i], plans[i], files[i], origin)
			files[i] = nil // runOpenedClientIO closed this descriptor.
		}()
	}
	ready.Wait()
	origin = time.Now()
	close(start)
	done.Wait()
	for i, worker := range v.Workers {
		v.Bytes += worker.Bytes
		if errs[i] != nil {
			err = errors.Join(err, fmt.Errorf("worker %d: %w", i+1, errs[i]))
		}
	}
	return v, err
}
