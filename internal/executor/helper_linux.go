package executor

import (
	"bufio"
	"context"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/payload"
	"errors"
	"fmt"
	"io"
	"os"
	"os/user"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func metadataFromFileInfo(info os.FileInfo) FileMetadata {
	metadata := FileMetadata{Size: info.Size(), Mode: uint32(info.Mode().Perm()), IsDir: info.IsDir(), IsSymlink: info.Mode()&os.ModeSymlink != 0, ModTimeUnixNano: info.ModTime().UnixNano()}
	if stat, ok := info.Sys().(*syscall.Stat_t); ok {
		metadata.Inode = stat.Ino
		metadata.Nlink = uint64(stat.Nlink)
		metadata.CTimeUnixNano = stat.Ctim.Sec*int64(time.Second) + stat.Ctim.Nsec
	}
	return metadata
}

type probeFunc func(string, string) (Identity, error)

func currentProcessIdentity() ProcessIdentity {
	uid, gid := os.Geteuid(), os.Getegid()
	name := strconv.Itoa(uid)
	if current, err := user.Current(); err == nil && current.Username != "" {
		name = current.Username
	}
	groups, _ := os.Getgroups()
	sort.Ints(groups)
	unique := groups[:0]
	for _, group := range groups {
		if len(unique) == 0 || unique[len(unique)-1] != group {
			unique = append(unique, group)
		}
	}
	return ProcessIdentity{User: name, UID: uid, GID: gid, Groups: unique}
}

func Serve(ctx context.Context, in io.Reader, out, stderr io.Writer) error {
	return serve(ctx, in, out, posix.Probe)
}
func serve(ctx context.Context, in io.Reader, out io.Writer, probe probeFunc) error {
	scan := bufio.NewScanner(in)
	scan.Buffer(make([]byte, 4096), maxFrame+1)
	var initial header
	var spec StartSpec
	var identity Identity
	var root *posix.Root
	var file *os.File
	var held *posix.HeldFile
	var mode string
	defer func() {
		if file != nil {
			_ = file.Close()
		}
		if held != nil {
			_ = held.Close()
		}
		if root != nil {
			_ = root.Close(false)
		}
	}()
	seq := uint64(0)
	for scan.Scan() {
		if err := ctx.Err(); err != nil {
			return err
		}
		f, err := decode(scan.Bytes())
		if err != nil {
			return err
		}
		seq++
		if f.Version != Protocol || f.Build != Build || f.Seq != seq {
			return fmt.Errorf("protocol version/build/sequence mismatch")
		}
		if seq == 1 {
			if f.Op != "hello" || f.Spec == nil {
				return fmt.Errorf("missing handshake")
			}
			spec = *f.Spec
			initial = f.header
			if !posix.SafeName(spec.RunID) || !posix.SafeName(spec.InstanceID) || !posix.SafeName(spec.SessionID) || !posix.SafeName(spec.ActorID) {
				return fmt.Errorf("invalid identity")
			}
			if spec.AllowSharedMutation && (!spec.JoinExisting || !spec.CrossHost || spec.ProbeOnly || spec.Reclaim || spec.OperationViewRoot) {
				return fmt.Errorf("shared mutation requires cross-host join")
			}
			if f.RunID != spec.RunID || f.SessionID != spec.SessionID || f.InstanceID != spec.InstanceID || f.ActorID != spec.ActorID {
				return fmt.Errorf("handshake identity mismatch")
			}
		} else if f.RunID != initial.RunID || f.SessionID != initial.SessionID || f.InstanceID != initial.InstanceID || f.ActorID != initial.ActorID {
			return fmt.Errorf("identity mismatch")
		}
		r := frame{header: f.header}
		helperStarted := time.Now()
		current, e := probeInitialMount(ctx, spec, seq == 1, probe)
		if e != nil {
			r.Error = e.Error()
		} else if seq == 1 && spec.ExpectedIdentity != nil && current != *spec.ExpectedIdentity {
			r.Error = "prepared mount identity changed"
		} else if seq == 1 && spec.ExpectedMountID != 0 && current.MountID != spec.ExpectedMountID {
			r.Error = "prepared mount identity changed"
		} else if seq > 1 && current != identity {
			r.Error = "mount identity changed"
		}
		if r.Error == "" && seq == 1 {
			if e = posix.CheckTestSubdir(spec.Mount, spec.TestSubdir); e != nil {
				r.Error = e.Error()
			} else if spec.OperationViewRoot && (spec.TestSubdir != "" || spec.JoinExisting || spec.Reclaim || spec.CrossHost) {
				r.Error = "operation view root is incompatible with namespace options"
			}
		}
		validated := time.Now()
		operationStarted := time.Now()
		operationExecuted := r.Error == ""
		if r.Error == "" {
			switch f.Op {
			case "hello":
				if seq != 1 {
					return fmt.Errorf("duplicate handshake")
				}
				identity = current
				r.Identity = identity
				r.ProcessIdentity = currentProcessIdentity()
				if !spec.ProbeOnly {
					dirMode, fileMode := spec.CrossHostDirectoryMode, spec.CrossHostFileMode
					if dirMode == 0 && fileMode == 0 {
						dirMode, fileMode = 0755, 0644
					}
					if spec.OperationViewRoot {
						root, e = posix.OpenView(spec.Mount)
					} else if spec.Reclaim {
						if spec.JoinExisting {
							e = fmt.Errorf("reclaim requires a local managed owner")
						} else {
							if spec.CrossHost && len(spec.ReclaimFiles) > 0 {
								root, e = posix.OpenReclaimedCrossHostManifestAt(spec.Mount, spec.TestSubdir, spec.RunID, spec.InstanceID, spec.ReclaimToken, spec.ReclaimFiles, dirMode, fileMode)
							} else if spec.CrossHost {
								root, e = posix.OpenReclaimedCrossHostAt(spec.Mount, spec.TestSubdir, spec.RunID, spec.InstanceID, spec.ReclaimToken, spec.ReclaimSHA256, spec.ReclaimSize, dirMode, fileMode)
							} else if len(spec.ReclaimFiles) > 0 {
								root, e = posix.OpenReclaimedManifestAt(spec.Mount, spec.TestSubdir, spec.RunID, spec.InstanceID, spec.ReclaimToken, spec.ReclaimFiles)
							} else {
								root, e = posix.OpenReclaimedAt(spec.Mount, spec.TestSubdir, spec.RunID, spec.InstanceID, spec.ReclaimToken, spec.ReclaimSHA256, spec.ReclaimSize)
							}
						}
					} else if spec.JoinExisting && spec.CrossHost {
						if spec.AllowSharedMutation {
							root, e = posix.OpenMutableSharedCrossHostAtWithPermissions(spec.Mount, spec.TestSubdir, spec.RunID, spec.InstanceID, dirMode, fileMode)
						} else {
							root, e = posix.OpenSharedCrossHostAtWithPermissions(spec.Mount, spec.TestSubdir, spec.RunID, spec.InstanceID, dirMode, fileMode)
						}
					} else if spec.JoinExisting {
						root, e = posix.OpenSharedAt(spec.Mount, spec.TestSubdir, spec.RunID, spec.InstanceID)
					} else if spec.CrossHost {
						root, e = posix.OpenCrossHostAtWithPermissions(spec.Mount, spec.TestSubdir, spec.RunID, spec.InstanceID, dirMode, fileMode)
					} else {
						root, e = posix.OpenAt(spec.Mount, spec.TestSubdir, spec.RunID, spec.InstanceID)
					}
				}
			case "write", "write_sync", "write_datasync", "append":
				if root == nil || !posix.SafeRelativePath(f.Path) || len(f.Data) > chunkSize || f.Op == "append" && len(f.Data) == 0 {
					return fmt.Errorf("invalid write")
				}
				if file == nil {
					if f.Op == "append" {
						file, e = root.AppendFile(f.Path)
					} else {
						file, e = root.OpenFile(f.Path, true)
					}
					mode = f.Op + ":" + f.Path
				}
				if e == nil && mode != f.Op+":"+f.Path {
					return fmt.Errorf("interleaved file operation")
				}
				if e == nil {
					r.Result.Bytes, e = posix.FullWrite(file, f.Data)
				}
				if e == nil && f.Op == "write_sync" && f.Final {
					e = file.Sync()
				}
				if e == nil && f.Op == "write_datasync" && f.Final {
					e = syscall.Fdatasync(int(file.Fd()))
				}
				if file != nil && (e != nil || f.Final && f.Op != "write_sync" && f.Op != "write_datasync") {
					closeErr := file.Close()
					file = nil
					if e == nil {
						e = closeErr
					}
				}
			case "write_seeded_sync_open":
				if root == nil || file != nil || held != nil || !posix.SafeRelativePath(f.Path) || f.Size <= 0 || f.Size > maxSeededFileSize || len(f.Data) != 0 {
					e = fmt.Errorf("invalid seeded write")
					break
				}
				file, e = root.OpenFile(f.Path, true)
				if e == nil {
					mode = f.Op
					r.Result.Bytes, e = writeSeededAndSync(file, f.Path, f.Seed, f.Size)
					if e != nil {
						_ = file.Close()
						file = nil
					}
				}
			case "release_file":
				if file == nil || !(mode == "write_seeded_sync_open" || strings.HasPrefix(mode, "write_sync:") || strings.HasPrefix(mode, "write_datasync:")) || f.Path != "" {
					return fmt.Errorf("invalid release state")
				}
				e = file.Close()
				file = nil
			case "open_read_held":
				if root == nil || file != nil || !posix.SafeRelativePath(f.Path) {
					return fmt.Errorf("invalid held read open state")
				}
				file, e = root.OpenFile(f.Path, false)
				if e == nil {
					mode = "held_read:" + f.Path
				}
			case "read_held":
				if file == nil || !strings.HasPrefix(mode, "held_read:") {
					return fmt.Errorf("invalid held read state")
				}
				buf := make([]byte, chunkSize)
				var n int
				n, e = file.Read(buf)
				r.Data = buf[:n]
				r.Result.Bytes = int64(n)
				if e == io.EOF {
					e = nil
					r.Final = true
				}
				if e != nil || r.Final {
					closeErr := file.Close()
					file = nil
					if e == nil {
						e = closeErr
					}
				}
			case "close_read_held":
				if file != nil {
					if !strings.HasPrefix(mode, "held_read:") {
						return fmt.Errorf("invalid held read close state")
					}
					e = file.Close()
					file = nil
				}
			case "open_held":
				if root == nil || held != nil || !posix.SafeRelativePath(f.Path) {
					return fmt.Errorf("invalid held open state")
				}
				held, e = root.OpenHeld(f.Path, f.Keep)
			case "read_held_at":
				if held == nil || f.Offset < 0 || f.Size < 0 || f.Size > chunkSize || len(f.Data) != 0 {
					return fmt.Errorf("invalid held read state")
				}
				r.Data, e = held.ReadAt(f.Offset, int(f.Size))
				r.Result.Bytes = int64(len(r.Data))
				// An EOF probe is a successful short read. Keep the handle open.
				if e == io.EOF {
					e = nil
				}
			case "write_held_at":
				if held == nil || f.Offset < 0 || len(f.Data) == 0 || len(f.Data) > chunkSize {
					return fmt.Errorf("invalid held write state")
				}
				var n int
				n, e = held.WriteAt(f.Offset, f.Data)
				r.Result.Bytes = int64(n)
			case "stat_held":
				if held == nil || f.Path != "" || f.Offset != 0 || f.Size != 0 || len(f.Data) != 0 {
					return fmt.Errorf("invalid held stat state")
				}
				var info os.FileInfo
				info, e = held.Stat()
				if e == nil {
					r.Metadata = metadataFromFileInfo(info)
				}
			case "close_held":
				if held == nil || f.Path != "" {
					return fmt.Errorf("invalid held close state")
				}
				e = held.Close()
				held = nil
			case "read", "read_direct":
				if root == nil || !posix.SafeRelativePath(f.Path) {
					return fmt.Errorf("invalid read")
				}
				if file == nil {
					if f.Op == "read_direct" {
						file, e = root.OpenFileDirect(f.Path)
					} else {
						file, e = root.OpenFile(f.Path, false)
					}
					mode = f.Op + ":" + f.Path
				}
				if e == nil && mode != f.Op+":"+f.Path {
					return fmt.Errorf("interleaved file operation")
				}
				if e == nil {
					var b []byte
					if f.Op == "read_direct" {
						b, e = syscall.Mmap(-1, 0, chunkSize, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANON)
					} else {
						b = make([]byte, chunkSize)
					}
					var n int
					if e == nil {
						n, e = file.Read(b)
						r.Data = append([]byte(nil), b[:n]...)
					}
					if f.Op == "read_direct" && b != nil {
						_ = syscall.Munmap(b)
					}
					r.Result.Bytes = int64(n)
					if e == io.EOF {
						e = nil
						r.Final = true
					}
				}
				if file != nil && (e != nil || r.Final) {
					closeErr := file.Close()
					file = nil
					if e == nil {
						e = closeErr
					}
				}
			case "cache_stats":
				if root == nil || file != nil || f.Path != "" {
					return fmt.Errorf("invalid cache stats state")
				}
				r.Data, e = posix.ReadCacheStats(spec.Mount)
				r.Result.Bytes = int64(len(r.Data))
			case "clear_local_cache":
				if root == nil || file != nil || f.Path != "" || spec.CacheAPIPort < 1024 || spec.CacheAPIPort > 65535 {
					return fmt.Errorf("invalid local cache clear state")
				}
				r.CacheClear, e = posix.ClearLocalCacheViaAPI(ctx, spec.CacheAPIPort)
			case "remove":
				if root == nil || file != nil {
					return fmt.Errorf("invalid remove state")
				}
				e = root.Remove(f.Path)
			case "exists":
				if root == nil || file != nil {
					return fmt.Errorf("invalid exists state")
				}
				r.Exists, e = root.Exists(f.Path)
			case "stat":
				if root == nil || file != nil {
					return fmt.Errorf("invalid stat state")
				}
				var info os.FileInfo
				info, e = root.Stat(f.Path)
				if e == nil {
					r.Metadata = metadataFromFileInfo(info)
				}
			case "lstat":
				if root == nil || file != nil {
					return fmt.Errorf("invalid lstat state")
				}
				var info os.FileInfo
				info, e = root.Lstat(f.Path)
				if e == nil {
					r.Metadata = metadataFromFileInfo(info)
				}
			case "stat_follow":
				if root == nil || file != nil {
					return fmt.Errorf("invalid stat-follow state")
				}
				var info os.FileInfo
				info, e = root.StatFollow(f.Path)
				if e == nil {
					r.Metadata = metadataFromFileInfo(info)
				}
			case "chmod":
				if root == nil || file != nil || held != nil || f.Permissions > 0777 {
					return fmt.Errorf("invalid chmod state")
				}
				e = root.Chmod(f.Path, os.FileMode(f.Permissions))
			case "link":
				if root == nil || file != nil {
					return fmt.Errorf("invalid link state")
				}
				e = root.Link(f.Path, f.NewPath)
			case "symlink":
				if root == nil || file != nil {
					return fmt.Errorf("invalid symlink state")
				}
				e = root.Symlink(f.Target, f.Path)
			case "readlink":
				if root == nil || file != nil {
					return fmt.Errorf("invalid readlink state")
				}
				r.Target, e = root.Readlink(f.Path)
			case "setxattr":
				if root == nil || file != nil {
					return fmt.Errorf("invalid setxattr state")
				}
				e = root.SetXattr(f.Path, f.XattrKey, f.Data, f.XattrFlags)
			case "getxattr":
				if root == nil || file != nil {
					return fmt.Errorf("invalid getxattr state")
				}
				r.Data, e = root.GetXattr(f.Path, f.XattrKey)
				r.Result.Bytes = int64(len(r.Data))
			case "listxattr":
				if root == nil || file != nil {
					return fmt.Errorf("invalid listxattr state")
				}
				r.Names, e = root.ListXattr(f.Path)
			case "removexattr":
				if root == nil || file != nil {
					return fmt.Errorf("invalid removexattr state")
				}
				e = root.RemoveXattr(f.Path, f.XattrKey)
			case "readdir":
				if root == nil || file != nil || f.Path != "" {
					return fmt.Errorf("invalid readdir state")
				}
				r.Names, e = root.ReadDir()
			case "rsync_incremental":
				if root == nil || file != nil || held != nil {
					return fmt.Errorf("invalid rsync state")
				}
				e = root.RsyncIncremental(ctx, f.Pattern, f.Target)
				var mismatch posix.RsyncMismatch
				if errors.As(e, &mismatch) {
					r.Data, e = []byte(mismatch), nil
				}
			case "build_manifest":
				if root == nil || file != nil {
					return fmt.Errorf("invalid manifest state")
				}
				var summary posix.ManifestSummary
				summary, e = root.BuildManifest(f.Path)
				if e == nil {
					r.Manifest = &summary
					r.Result.Bytes = summary.Entries
				}
			case "rename":
				if root == nil || file != nil {
					return fmt.Errorf("invalid rename state")
				}
				e = root.Rename(f.Path, f.NewPath)
			case "rename_replace":
				if root == nil || file != nil {
					return fmt.Errorf("invalid rename replacement state")
				}
				e = root.RenameReplace(f.Path, f.NewPath)
			case "mkdir", "rmdir", "readdir_at", "readdir_pages_at":
				if root == nil || file != nil {
					return fmt.Errorf("invalid directory operation state")
				}
				switch f.Op {
				case "mkdir":
					e = root.Mkdir(f.Path)
				case "rmdir":
					e = root.Rmdir(f.Path)
				case "readdir_at":
					r.Names, e = root.ReadDirAt(f.Path)
				case "readdir_pages_at":
					r.Pages, e = root.ReadDirPagesAt(f.Path, int(f.Size))
				}
			case "publish_mutation":
				if root == nil || file != nil || f.Mutation == nil {
					return fmt.Errorf("invalid publication mutation state")
				}
				r.Result.Bytes, e = root.PublishMutation(f.Path, *f.Mutation)
			case "truncate":
				if root == nil || file != nil {
					return fmt.Errorf("invalid truncate state")
				}
				e = root.Truncate(f.Path, f.Size)
			case "pwrite_sync":
				if root == nil || file != nil {
					return fmt.Errorf("invalid pwrite state")
				}
				e = root.PwriteSync(f.Path, f.Offset, f.Data)
				if e == nil {
					r.Result.Bytes = int64(len(f.Data))
				}
			case "pwrite_shared_sync":
				if root == nil || file != nil {
					return fmt.Errorf("invalid shared pwrite state")
				}
				e = root.PwriteSharedSync(f.Path, f.Offset, f.Data)
				if e == nil {
					r.Result.Bytes = int64(len(f.Data))
				}
			case "truncate_sync":
				if root == nil || file != nil {
					return fmt.Errorf("invalid truncate sync state")
				}
				e = root.TruncateSync(f.Path, f.Size)
			case "prepare_writer_handoff", "activate_writer_handoff":
				if root == nil || file != nil || held != nil || !spec.AllowWriterHandoff || !spec.JoinExisting || spec.ActorID != "client3" || spec.AllowSharedMutation || spec.Reclaim || spec.OperationViewRoot {
					return fmt.Errorf("invalid writer handoff state")
				}
				if f.Op == "prepare_writer_handoff" {
					e = root.PrepareWriterHandoff(f.Target, f.Digest, f.Size)
				} else {
					dirMode, fileMode := os.FileMode(0700), os.FileMode(0600)
					if spec.CrossHost {
						dirMode, fileMode = spec.CrossHostDirectoryMode, spec.CrossHostFileMode
						if dirMode == 0 && fileMode == 0 {
							dirMode, fileMode = 0755, 0644
						}
					}
					e = root.ActivateWriterHandoff(f.Target, f.Digest, f.Size, dirMode, fileMode)
				}
			case "digest_first_open":
				if root == nil || file != nil {
					return fmt.Errorf("invalid first-open digest state")
				}
				r.Digest, r.Result.Bytes, e = root.DigestFirstOpen(f.Path)
			case "digest_file":
				if root == nil || file != nil {
					return fmt.Errorf("invalid digest state")
				}
				r.Digest, r.Result.Bytes, e = root.DigestFile(f.Path)
			case "read_at":
				if root == nil || file != nil {
					return fmt.Errorf("invalid positioned read state")
				}
				r.Data, e = root.ReadAt(f.Path, f.Offset, int(f.Size))
				r.Result.Bytes = int64(len(r.Data))
			case "io_pattern_write":
				if root == nil || file != nil || held != nil || !posix.SafeRelativePath(f.Path) {
					return fmt.Errorf("invalid io pattern state")
				}
				r.Digest, r.Result.Bytes, e = root.WriteIOPattern(f.Path, f.Size, uint64(f.Offset), f.Pattern)
			case "close":
				if file != nil {
					e = file.Close()
					file = nil
				}
				if held != nil {
					ce := held.Close()
					held = nil
					if e == nil {
						e = ce
					}
				}
				if root != nil {
					ce := root.Close(!f.Keep)
					root = nil
					if e == nil {
						e = ce
					}
				}
			default:
				return fmt.Errorf("unknown operation: %s", f.Op)
			}
			if e != nil {
				if errno := posix.Errno(e); errno != 0 {
					r.Result.Errno = errno
					if f.Op == "close" {
						r.Error = e.Error()
					}
				} else {
					r.Error = e.Error()
				}
			}
		}
		helperCompleted := time.Now()
		r.HelperTiming = &HelperTiming{
			StartedUnixNano: helperStarted.UnixNano(), CompletedUnixNano: helperCompleted.UnixNano(),
			Duration: helperCompleted.Sub(helperStarted), ValidationDuration: validated.Sub(helperStarted),
			OperationExecuted: operationExecuted,
		}
		if operationExecuted {
			r.HelperTiming.OperationStartedUnixNano = operationStarted.UnixNano()
			r.HelperTiming.OperationCompletedUnixNano = helperCompleted.UnixNano()
			r.HelperTiming.OperationDuration = helperCompleted.Sub(operationStarted)
		}
		if err = encode(out, r); err != nil {
			return err
		}
		if f.Op == "close" {
			return nil
		}
	}
	return scan.Err()
}

func writeSeededAndSync(file *os.File, path string, seed uint64, size int64) (int64, error) {
	buf := make([]byte, min(int64(chunkSize), size))
	var total int64
	for total < size {
		chunk := buf[:min(int64(len(buf)), size-total)]
		payload.Fill(chunk, seed, path, 1, uint64(total))
		n, err := posix.FullWrite(file, chunk)
		total += n
		if err != nil {
			return total, err
		}
	}
	return total, file.Sync()
}
