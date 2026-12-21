package posix

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"os"
	"strings"
	"sync"
	"syscall"
)

// StableManifestWorkers limits in-flight files per helper for independent
// small-file creation and immutable manifest reads.
const StableManifestWorkers = 16

const (
	maxManifestEntries = 20000
	maxManifestSamples = 32
)

type ManifestEntry struct {
	Path            string
	Type            string
	Inode           uint64
	Nlink           uint64
	Mode            uint32
	Size            int64
	ModTimeUnixNano int64
	CTimeUnixNano   int64
	ContentSHA256   string
}

const ManifestSegmentSize = 512

type ManifestSummary struct {
	ContentSegments []string `json:",omitempty"`
	Entries         int64
	Files           int64
	Directories     int64
	SHA256          string
	Samples         []ManifestEntry
	ContentSHA256   string
}

func manifestEntry(name string, info os.FileInfo, contentSHA string) (ManifestEntry, error) {
	entry := ManifestEntry{Path: name, Mode: uint32(info.Mode().Perm()), Size: info.Size(), ModTimeUnixNano: info.ModTime().UnixNano(), ContentSHA256: contentSHA}
	switch {
	case info.Mode().IsRegular():
		entry.Type = "file"
	case info.IsDir():
		entry.Type = "directory"
	case info.Mode()&os.ModeSymlink != 0:
		entry.Type = "symlink"
	default:
		return ManifestEntry{}, fmt.Errorf("unsupported manifest entry type %s", name)
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return ManifestEntry{}, fmt.Errorf("missing stat data for %s", name)
	}
	entry.Inode = stat.Ino
	entry.Nlink = uint64(stat.Nlink)
	entry.CTimeUnixNano = stat.Ctim.Sec*1e9 + stat.Ctim.Nsec
	return entry, nil
}

func writeManifestRecord(h hash.Hash, entry ManifestEntry) {
	fmt.Fprintf(h, "%d:%s%d:%s%d:%d:%d:%d:%d:%d:%d:%s\n", len(entry.Path), entry.Path, len(entry.Type), entry.Type, entry.Inode, entry.Nlink, entry.Mode, entry.Size, entry.ModTimeUnixNano, entry.CTimeUnixNano, len(entry.ContentSHA256), entry.ContentSHA256)
}

// WriteContentRecord uses only fields known before publishing the file.
// Directory sizes and inode/timestamp allocation vary between filesystems.
func WriteContentRecord(w io.Writer, path, kind string, size int64, digest string) {
	if kind == "directory" {
		fmt.Fprintf(w, "ENTRY\t%s\tdirectory\tv01\t-\t-\n", path)
		return
	}
	if kind == "file" {
		kind = "regular file"
	}
	fmt.Fprintf(w, "ENTRY\t%s\t%s\tv01\t%d\t%s\n", path, kind, size, digest)
}

func (r *Root) BuildManifest(rootPath string) (ManifestSummary, error) {
	return r.buildManifest(context.Background(), rootPath, 1)
}

// BuildStableManifest requires a published, immutable tree. Keep one ordered
// walk and bound the work queue. The two digests and samples always use walk
// order, including when a later file finishes reading before an earlier file.
func (r *Root) BuildStableManifest(ctx context.Context, rootPath string) (ManifestSummary, error) {
	return r.buildManifest(ctx, rootPath, StableManifestWorkers)
}

func (r *Root) buildManifest(ctx context.Context, rootPath string, width int) (ManifestSummary, error) {
	if !SafeRelativePath(rootPath) {
		return ManifestSummary{}, fmt.Errorf("unsafe manifest root")
	}
	rootInfo, err := r.Lstat(rootPath)
	if err != nil || !rootInfo.IsDir() {
		return ManifestSummary{}, fmt.Errorf("manifest root is not a directory: %v", err)
	}
	summary := ManifestSummary{}
	h := sha256.New()
	content := sha256.New()
	segment := sha256.New()
	flushSegment := func() {
		summary.ContentSegments = append(summary.ContentSegments, hex.EncodeToString(segment.Sum(nil)))
		segment.Reset()
	}

	batch := make([]string, 0, 128)
	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		entries := make([]ManifestEntry, len(batch))
		errs := make([]error, len(batch))
		read := func(index int) {
			entries[index], errs[index] = r.readManifestEntry(rootPath, batch[index])
		}
		if len(batch) == 1 {
			read(0)
		} else {
			var wg sync.WaitGroup
			work := make(chan int, len(batch))
			for i := range batch {
				work <- i
			}
			close(work)
			for range min(width, len(batch)) {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for i := range work {
						if ctx.Err() != nil {
							return
						}
						read(i)
						if errs[i] != nil {
							return
						}
					}
				}()
			}
			wg.Wait()
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		for i, entry := range entries {
			if errs[i] != nil {
				return fmt.Errorf("manifest %s: %w", batch[i], errs[i])
			}
			summary.Entries++
			switch entry.Type {
			case "file":
				summary.Files++
			case "directory":
				summary.Directories++
			}
			writeManifestRecord(h, entry)
			WriteContentRecord(content, entry.Path, entry.Type, entry.Size, entry.ContentSHA256)
			WriteContentRecord(segment, entry.Path, entry.Type, entry.Size, entry.ContentSHA256)
			if summary.Entries%ManifestSegmentSize == 0 {
				flushSegment()
			}
			if len(summary.Samples) < maxManifestSamples {
				summary.Samples = append(summary.Samples, entry)
			}

		}
		batch = batch[:0]
		return nil
	}
	err = fs.WalkDir(r.root.FS(), rootPath, func(name string, _ fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if name == rootPath {
			return nil
		}
		if summary.Entries+int64(len(batch)) >= maxManifestEntries {
			return fmt.Errorf("manifest exceeds %d entries", maxManifestEntries)
		}
		batch = append(batch, name)
		if width == 1 || len(batch) == cap(batch) {
			return flush()
		}
		return nil
	})
	if err == nil {
		err = flush()
	}
	if err != nil {
		return ManifestSummary{}, err
	}
	if summary.Entries%ManifestSegmentSize != 0 {
		flushSegment()
	}
	summary.SHA256 = hex.EncodeToString(h.Sum(nil))
	summary.ContentSHA256 = hex.EncodeToString(content.Sum(nil))
	return summary, nil
}

func (r *Root) readManifestEntry(rootPath, name string) (ManifestEntry, error) {
	relative := strings.TrimPrefix(name, rootPath+"/")
	if relative == name || !SafeRelativePath(relative) {
		return ManifestEntry{}, fmt.Errorf("unsafe manifest entry %q", name)
	}
	info, err := r.Lstat(name)
	if err != nil {
		return ManifestEntry{}, err
	}
	contentSHA := ""
	if info.Mode().IsRegular() {
		contentSHA, _, err = r.DigestFile(name)
		if err != nil {
			return ManifestEntry{}, err
		}
	}
	if info.Mode()&os.ModeSymlink != 0 {
		target, err := r.Readlink(name)
		if err != nil {
			return ManifestEntry{}, err
		}
		sum := sha256.Sum256([]byte(target))
		contentSHA = hex.EncodeToString(sum[:])
	}

	return manifestEntry(relative, info, contentSHA)
}
