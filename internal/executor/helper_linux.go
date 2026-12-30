package executor

import (
	"bufio"
	"context"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/payload"
	"dingofs-test/internal/steptrace"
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
	metadata := FileMetadata{Size: info.Size(), Mode: uint32(info.Mode().Perm()), SetGID: info.Mode()&os.ModeSetgid != 0, IsDir: info.IsDir(), IsSymlink: info.Mode()&os.ModeSymlink != 0, ModTimeUnixNano: info.ModTime().UnixNano()}
	if stat, ok := info.Sys().(*syscall.Stat_t); ok {
		metadata.UID, metadata.GID = stat.Uid, stat.Gid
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
	groupName := ""
	if group, err := user.LookupGroupId(strconv.Itoa(gid)); err == nil {
		groupName = group.Name
	}
	return ProcessIdentity{PrimaryGroup: groupName, User: name, UID: uid, GID: gid, Groups: unique}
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
	var streamOffset int64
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
		record := func(api string, fd int, err error) *steptrace.FileCall {
			c := steptrace.FileCall{API: api, FD: fd, Errno: posix.Errno(err)}
			if err == io.EOF {
				c.EOF = true
			} else if err != nil {
				c.Error = err.Error()
			}
			r.Calls = append(r.Calls, c)
			return &r.Calls[len(r.Calls)-1]
		}
		helperStarted := time.Now()
		current, e := probeInitialMount(ctx, spec, seq == 1, probe)
		openStream := func(write bool) {
			streamOffset = 0
			flags := -1
			api := "Root.OpenFile"
			switch f.Op {
			case "append":
				api = "Root.AppendFile"
				file, e = root.AppendFileWithFlags(f.Path, &flags)
			case "read_first":
				api = "Root.OpenFirst"
				file, e = root.OpenFirst(f.Path)
			case "read_direct":
				api = "Root.OpenFileDirect"
				file, e = root.OpenFileDirectWithFlags(f.Path, &flags)
			default:
				file, e = root.OpenFileWithFlags(f.Path, write, &flags)
			}
			fd := -1
			if file != nil {
				fd = int(file.Fd())
			}
			c := record(api, fd, e)
			if flags >= 0 {
				c.Flags = &flags
			}
		}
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
				r.HelperPID = os.Getpid()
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
					openStream(true)
					mode = f.Op + ":" + f.Path
				}
				if e == nil && mode != f.Op+":"+f.Path {
					return fmt.Errorf("interleaved file operation")
				}
				if e == nil {
					n := len(f.Data)
					r.Offset = streamOffset
					r.Result.Bytes, e = posix.FullWrite(file, f.Data)
					streamOffset += r.Result.Bytes
					call := record("posix.FullWrite", int(file.Fd()), e)
					call.Count = &n
					call.Returned = &r.Result.Bytes
				}
				if e == nil && f.Op == "write_sync" && f.Final {
					e = file.Sync()
					record("File.Sync", int(file.Fd()), e)
					if e == nil {
						mode = "synced:" + f.Path
					}
				}
				if e == nil && f.Op == "write_datasync" && f.Final {
					e = syscall.Fdatasync(int(file.Fd()))
					record("syscall.Fdatasync", int(file.Fd()), e)
				}
				if file != nil && (e != nil || f.Final && f.Op != "write_sync" && f.Op != "write_datasync") {
					fd := int(file.Fd())
					closeErr := file.Close()
					record("File.Close", fd, closeErr)
					file = nil
					if e == nil {
						e = closeErr
					}
				}
			case "write_seeded_sync_open":
				if root == nil || file != nil || held != nil || !posix.SafeRelativePath(f.Path) || !spec.validSeededSize(f.Path, f.Size) || len(f.Data) != 0 {
					e = fmt.Errorf("invalid seeded write")
					break
				}
				openStream(true)
				if e == nil {
					mode = f.Op
					r.Result.Bytes, e = writeSeededAndSync(file, f.Path, f.Seed, f.Size)
					record("writeSeededAndSync", int(file.Fd()), e).Returned = &r.Result.Bytes
					if e != nil {
						fd := int(file.Fd())
						record("File.Close", fd, file.Close())
						file = nil
					}
				}
			case "release_file":
				if file == nil || !(mode == "write_seeded_sync_open" || strings.HasPrefix(mode, "synced:") || strings.HasPrefix(mode, "write_datasync:")) || f.Path != "" {
					return fmt.Errorf("invalid release state")
				}
				fd := int(file.Fd())
				e = file.Close()
				record("File.Close", fd, e)
				file = nil
			case "open_read_held":
				if root == nil || file != nil || !posix.SafeRelativePath(f.Path) {
					return fmt.Errorf("invalid held read open state")
				}
				openStream(false)
				if e == nil {
					mode = "held_read:" + f.Path
				}
			case "read_held":
				if file == nil || !strings.HasPrefix(mode, "held_read:") {
					return fmt.Errorf("invalid held read state")
				}
				buf := make([]byte, chunkSize)
				var n int
				r.Offset = streamOffset
				n, e = file.Read(buf)
				streamOffset += int64(n)
				count := len(buf)
				call := record("File.Read", int(file.Fd()), e)
				call.Count = &count
				call.Returned = &r.Result.Bytes
				r.Data = buf[:n]
				r.Result.Bytes = int64(n)
				if e == io.EOF {
					e = nil
					r.Final = true
				}
				if e != nil || r.Final {
					fd := int(file.Fd())
					closeErr := file.Close()
					record("File.Close", fd, closeErr)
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
					fd := int(file.Fd())
					e = file.Close()
					record("File.Close", fd, e)
					file = nil
				}
			case "open_held":
				if root == nil || held != nil || !posix.SafeRelativePath(f.Path) {
					return fmt.Errorf("invalid held open state")
				}
				held, e = root.OpenHeld(f.Path, f.Keep)
				fd, flags := held.OpenEvidence()
				call := record("Root.OpenHeld", fd, e)
				if flags >= 0 {
					call.Flags = &flags
				}
			case "read_held_at":
				if held == nil || f.Offset < 0 || f.Size < 0 || f.Size > chunkSize || len(f.Data) != 0 {
					return fmt.Errorf("invalid held read state")
				}
				fd, _ := held.OpenEvidence()
				r.Data, e = held.ReadAt(f.Offset, int(f.Size))
				call := record("HeldFile.ReadAt", fd, e)
				count := int(f.Size)
				call.Count = &count
				call.Returned = &r.Result.Bytes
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
				fd, _ := held.OpenEvidence()
				n, e = held.WriteAt(f.Offset, f.Data)
				call := record("HeldFile.WriteAt", fd, e)
				count := len(f.Data)
				call.Count = &count
				call.Returned = &r.Result.Bytes
				r.Result.Bytes = int64(n)
			case "sync_held":
				if held == nil || f.Path != "" || len(f.Data) != 0 {
					return fmt.Errorf("invalid held sync state")
				}
				fd, _ := held.OpenEvidence()
				e = held.Sync()
				record("HeldFile.Sync", fd, e)
			case "masked_entries":
				if root == nil || held != nil || file != nil || spec.JoinExisting || spec.OperationViewRoot || spec.Reclaim || spec.ActorID != "client1" || f.Path != "mask" {
					return fmt.Errorf("invalid masked creation state")
				}
				switch spec.MetadataCase {
				case "metadata.creation_mask":
					e = root.CreateMaskedEntries()
					record("Root.CreateMaskedEntries", -1, e).Value = "file 0666 directory 0777 umask 0022/0077"
				case "metadata.group_mask", "metadata.setgid_directory":
					sg := spec.MetadataCase == "metadata.setgid_directory"
					e = root.CreateGroupEntries(sg)
					record("Root.CreateGroupEntries", -1, e).Value = fmt.Sprintf("file 0666 directory 0777 umask 0002/0027 parent setgid=%t", sg)
				default:
					return fmt.Errorf("invalid masked creation case")
				}
			case "client_io":
				if root == nil || held != nil || file != nil || spec.OperationViewRoot || spec.Reclaim || spec.AllowSharedMutation || spec.JoinExisting != (spec.ActorID != "client1") || f.ClientIO == nil || f.Pattern != spec.MetadataCase {
					return fmt.Errorf("invalid client I/O state")
				}
				var v posix.ClientIOEvidence
				v, e = root.RunClientIO(spec.MetadataCase, spec.ActorID, *f.ClientIO)
				r.ClientIOResult = &v
				r.Result.Bytes = v.Bytes
				call := record("Root.RunClientIO", -1, e)
				call.Flags = &v.Flags
				call.Value = fmt.Sprintf("case=%s stage=%s round=%d seed=%d inode=%d synced=%t writes=%v reads=%v versions=%s eof=%t digest=%s mismatch=%s",
					f.Pattern, f.ClientIO.Stage, f.ClientIO.Round, f.ClientIO.Seed, v.Inode, v.Synced, v.Writes, v.Reads, v.Versions, v.EOF, v.Digest, v.Mismatch)
				if posix.IsRangeIO(f.Pattern) {
					call.Value += fmt.Sprintf(" size=%d aligned4096=%t failed_call=%q", v.FileSize, v.Aligned4096, v.FailedCall)
					if v.Mapping != nil {
						call.Value += fmt.Sprintf(" mapping=%+v", *v.Mapping)
					}
					if v.Range != nil {
						call.Value += fmt.Sprintf(" fallocate(mode=%#x offset=%d length=%d)", v.Range.Mode, v.Range.Offset, v.Range.Length)
					}
				}
				if len(v.Workers) > 0 {
					call.Flags = nil
					call.Value = fmt.Sprintf("case=%s stage=%s round=%d seed=%d", f.Pattern, f.ClientIO.Stage, f.ClientIO.Round, f.ClientIO.Seed)
					for i, w := range v.Workers {
						call.Value += fmt.Sprintf(" worker=%d file=%s inode=%d flags=%d interval=[%s,%s] bytes=%d sync=%v eof=%v sha256=%s md5=%s mismatch=%q writes=%v reads=%v", i+1, posix.PatternFileName(f.ClientIO.Round, i), w.Inode, w.Flags, w.Started, w.Completed, w.Bytes, w.Synced, w.EOF, w.Digest, w.MD5, w.Mismatch, w.Writes, w.Reads)
					}
				}
				if v.MD5 != "" {
					call.Value += " md5=" + v.MD5
				}
				if len(v.Transfers) > 0 {
					call.Value += fmt.Sprintf(" transfers(offset,requested,returned)=%v", v.Transfers)
				}
			case "probe_basic_io":
				if root == nil || held != nil || file != nil || spec.JoinExisting || spec.OperationViewRoot || spec.Reclaim || spec.ActorID != "client1" || f.Pattern != spec.MetadataCase || f.Path != posix.BasicIOFile {
					return fmt.Errorf("invalid basic I/O probe state")
				}
				var probe posix.BasicIOEvidence
				probe, e = root.ProbeBasicIO(f.Pattern, f.Seed)
				r.BasicIO = &probe
				record("Root.ProbeBasicIO", -1, e).Value = fmt.Sprintf("case=%s seed=%d writes=%v reads=%v positions=%d", f.Pattern, f.Seed, probe.Writes, probe.Reads, probe.Positions)
			case "probe_offsets":
				if root == nil || held != nil || file != nil || spec.JoinExisting || spec.OperationViewRoot || spec.Reclaim || spec.MetadataCase != "fs.open_offsets_eof" || spec.ActorID != "client1" {
					return fmt.Errorf("invalid offset probe state")
				}
				var probe posix.OffsetProbe
				probe, e = root.ProbeOffsets()
				r.OffsetProbe = &probe
				record("Root.ProbeOffsets", -1, e)
			case "change_publication", "accept_publication":
				if root == nil || held != nil || file != nil || spec.OperationViewRoot || spec.Reclaim || spec.MetadataCase != "meta.publish_peer_changes" || f.PublicationChange == nil {
					return fmt.Errorf("invalid publication state")
				}
				if f.Op == "change_publication" && spec.JoinExisting && spec.ActorID == "client2" {
					r.Metadata.Inode, e = root.ChangePublication(*f.PublicationChange, f.Data)
					record("Root.ChangePublication", -1, e)
				} else if f.Op == "accept_publication" && !spec.JoinExisting && spec.ActorID == "client1" {
					e = root.AcceptPublication(*f.PublicationChange)
					record("Root.AcceptPublication", -1, e)
				} else {
					return fmt.Errorf("invalid publication role")
				}
			case "stat_held":
				if held == nil || f.Path != "" || f.Offset != 0 || f.Size != 0 || len(f.Data) != 0 {
					return fmt.Errorf("invalid held stat state")
				}
				var info os.FileInfo
				fd, _ := held.OpenEvidence()
				info, e = held.Stat()
				statCall := record("HeldFile.Stat", fd, e)
				if e == nil {
					r.Metadata = metadataFromFileInfo(info)
					statCall.Value = fmt.Sprintf("inode=%d size=%d mode=%04o uid=%d gid=%d nlink=%d", r.Metadata.Inode, r.Metadata.Size, r.Metadata.Mode, r.Metadata.UID, r.Metadata.GID, r.Metadata.Nlink)
				}
			case "close_held":
				if held == nil || f.Path != "" {
					return fmt.Errorf("invalid held close state")
				}
				fd, _ := held.OpenEvidence()
				e = held.Close()
				record("HeldFile.Close", fd, e)
				held = nil
			case "read", "read_direct", "read_first":
				if f.Op == "read_first" && (f.Path != "payload" || !spec.JoinExisting || held != nil ||
					(spec.MetadataCase != "data.held_reopen_first" && spec.MetadataCase != "data.fsync_open_sample" && spec.MetadataCase != posix.CloseHistory)) {
					return fmt.Errorf("invalid first-open reader")
				}
				if root == nil || !posix.SafeRelativePath(f.Path) {
					return fmt.Errorf("invalid read")
				}
				if file == nil {
					openStream(false)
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
						r.Offset = streamOffset
						count := len(b)
						n, e = file.Read(b)
						streamOffset += int64(n)
						returned := int64(n)
						call := record("File.Read", int(file.Fd()), e)
						call.Count = &count
						call.Returned = &returned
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
					fd := int(file.Fd())
					if f.Op == "read_first" && e == nil {
						var info os.FileInfo
						info, e = file.Stat()
						if e == nil && !info.Mode().IsRegular() {
							e = errors.New("first-open target not regular")
						}
						record("File.Stat", fd, e)
					}
					closeErr := file.Close()
					record("File.Close", fd, closeErr)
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
				record("Root.Remove", -1, e)
			case "exists":
				if root == nil || file != nil {
					return fmt.Errorf("invalid exists state")
				}
				r.Exists, e = root.Exists(f.Path)
				record("Root.Exists", -1, e).Value = fmt.Sprint(r.Exists)
			case "stat":
				if root == nil || (file != nil && mode != "synced:"+f.Path) {
					return fmt.Errorf("invalid stat state")
				}
				var info os.FileInfo
				var statCall *steptrace.FileCall
				if file != nil {
					// Same-mount CTO captures the synced writer's attributes before
					// close. No lookup can intervene between close and the first open.
					info, e = file.Stat()
					statCall = record("File.Stat", int(file.Fd()), e)
				} else {
					info, e = root.Stat(f.Path)
					statCall = record("Root.Stat", -1, e)
				}
				if e == nil {
					r.Metadata = metadataFromFileInfo(info)
					statCall.Value = fmt.Sprintf("inode=%d size=%d mode=%04o uid=%d gid=%d nlink=%d", r.Metadata.Inode, r.Metadata.Size, r.Metadata.Mode, r.Metadata.UID, r.Metadata.GID, r.Metadata.Nlink)
				}
			case "lstat":
				if root == nil || file != nil {
					return fmt.Errorf("invalid lstat state")
				}
				var info os.FileInfo
				info, e = root.Lstat(f.Path)
				statCall := record("Root.Lstat", -1, e)
				if e == nil {
					r.Metadata = metadataFromFileInfo(info)
					statCall.Value = fmt.Sprintf("inode=%d size=%d mode=%04o uid=%d gid=%d nlink=%d", r.Metadata.Inode, r.Metadata.Size, r.Metadata.Mode, r.Metadata.UID, r.Metadata.GID, r.Metadata.Nlink)
				}
			case "stat_follow":
				if root == nil || file != nil {
					return fmt.Errorf("invalid stat-follow state")
				}
				var info os.FileInfo
				info, e = root.StatFollow(f.Path)
				statCall := record("Root.StatFollow", -1, e)
				if e == nil {
					r.Metadata = metadataFromFileInfo(info)
					statCall.Value = fmt.Sprintf("inode=%d size=%d mode=%04o uid=%d gid=%d nlink=%d", r.Metadata.Inode, r.Metadata.Size, r.Metadata.Mode, r.Metadata.UID, r.Metadata.GID, r.Metadata.Nlink)
				}
			case "chmod":
				if root == nil || file != nil || held != nil || f.Permissions > 0777 {
					return fmt.Errorf("invalid chmod state")
				}
				e = root.Chmod(f.Path, os.FileMode(f.Permissions))
				record("Root.Chmod", -1, e)
			case "link":
				if root == nil || file != nil {
					return fmt.Errorf("invalid link state")
				}
				e = root.Link(f.Path, f.NewPath)
				record("Root.Link", -1, e)
			case "symlink":
				if root == nil || file != nil {
					return fmt.Errorf("invalid symlink state")
				}
				e = root.Symlink(f.Target, f.Path)
				record("Root.Symlink", -1, e)
			case "name_limit":
				if root == nil || file != nil || held != nil {
					return fmt.Errorf("invalid name limit state")
				}
				r.Size, e = root.NameLimit()
				record("Root.NameLimit", -1, e).Value = fmt.Sprint(r.Size)
			case "unlink_symlink":
				if root == nil || file != nil || held != nil {
					return fmt.Errorf("invalid unlink symlink state")
				}
				e = root.UnlinkSymlink(f.Path)
				record("Root.UnlinkSymlink", -1, e)
			case "readlink":
				if root == nil || file != nil {
					return fmt.Errorf("invalid readlink state")
				}
				r.Target, e = root.Readlink(f.Path)
				record("Root.Readlink", -1, e).Value = r.Target
			case "setxattr":
				if root == nil || file != nil {
					return fmt.Errorf("invalid setxattr state")
				}
				e = root.SetXattr(f.Path, f.XattrKey, f.Data, f.XattrFlags)
				record("Root.SetXattr", -1, e).Key = f.XattrKey
			case "getxattr":
				if root == nil || file != nil {
					return fmt.Errorf("invalid getxattr state")
				}
				r.Data, e = root.GetXattr(f.Path, f.XattrKey)
				call := record("Root.GetXattr", -1, e)
				call.Key = f.XattrKey
				if e == nil {
					n := int64(len(r.Data))
					call.Returned = &n
				}
				r.Result.Bytes = int64(len(r.Data))
			case "listxattr":
				if root == nil || file != nil {
					return fmt.Errorf("invalid listxattr state")
				}
				r.Names, e = root.ListXattr(f.Path)
				record("Root.ListXattr", -1, e).Value = fmt.Sprintf("%d 项", len(r.Names))
			case "removexattr":
				if root == nil || file != nil {
					return fmt.Errorf("invalid removexattr state")
				}
				e = root.RemoveXattr(f.Path, f.XattrKey)
				record("Root.RemoveXattr", -1, e).Key = f.XattrKey
			case "readdir":
				if root == nil || file != nil || f.Path != "" {
					return fmt.Errorf("invalid readdir state")
				}
				r.Names, e = root.ReadDir()
				record("Root.ReadDir", -1, e).Value = fmt.Sprintf("%d 项", len(r.Names))
			case "rsync_incremental":
				if root == nil || file != nil || held != nil {
					return fmt.Errorf("invalid rsync state")
				}
				e = root.RsyncIncremental(ctx, f.Pattern, f.Target)
				record("Root.RsyncIncremental", -1, e)
				var mismatch posix.RsyncMismatch
				if errors.As(e, &mismatch) {
					r.Data, e = []byte(mismatch), nil
				}
			case "tree_write":
				if root == nil || file != nil || held != nil || spec.JoinExisting || spec.OperationViewRoot || spec.Reclaim || f.Path != "dataset" || !validTreeBatch(f.Names, f.Data) {
					return fmt.Errorf("invalid tree write")
				}
				r.Result.Bytes, e = writeManifestBatch(ctx, root, f)
				record("writeManifestBatch", -1, e).Value = fmt.Sprintf("first=%s count=%d", f.Names[0], len(f.Names))
			case "manifest_write", "pagination_write":
				if root == nil || file != nil || held != nil || spec.JoinExisting || spec.OperationViewRoot || !validManifestBatch(f.Path, f.Offset, f.Size) ||
					f.Op == "pagination_write" && (spec.Reclaim || f.Offset+f.Size > 5000) {
					return fmt.Errorf("invalid manifest write")
				}
				r.Result.Bytes, e = writeManifestBatch(ctx, root, f)
				record("writeManifestBatch", -1, e).Value = fmt.Sprintf("start=%d count=%d", f.Offset, f.Size)
			case "build_manifest", "stable_manifest":
				if root == nil || file != nil {
					return fmt.Errorf("invalid manifest state")
				}
				var summary posix.ManifestSummary
				if f.Op == "stable_manifest" {
					summary, e = root.BuildStableManifest(ctx, f.Path)
				} else {
					summary, e = root.BuildManifest(f.Path)
				}
				record("Root.BuildManifest", -1, e)
				if e == nil {
					r.Manifest = &summary
					r.Result.Bytes = summary.Entries
				}
			case "rename":
				if root == nil || file != nil {
					return fmt.Errorf("invalid rename state")
				}
				e = root.Rename(f.Path, f.NewPath)
				record("Root.Rename", -1, e)
			case "sync_instance_dir":
				if root == nil || file != nil || held != nil || spec.JoinExisting || spec.OperationViewRoot || spec.Reclaim {
					return fmt.Errorf("invalid parent sync state")
				}
				e = root.SyncInstanceDir()
				record("Root.SyncInstanceDir", -1, e)
			case "integrity_mutation":
				if root == nil || file != nil || held != nil || !spec.CrossHost || spec.InstanceID != "fault" || spec.Reclaim || spec.OperationViewRoot || f.IntegrityInodes == nil || spec.MetadataCase != "fault.integrity_race" || spec.JoinExisting != (spec.ActorID == "client2") || (!spec.JoinExisting && spec.ActorID != "client1") {
					return fmt.Errorf("invalid integrity actor")
				}
				e = root.IntegrityMutation(f.Path, f.IntegrityInodes[0], f.IntegrityInodes[1], f.IntegrityInodes[2])
				record("Root.IntegrityMutation", -1, e)
			case "rename_replace":
				if root == nil || file != nil {
					return fmt.Errorf("invalid rename replacement state")
				}
				e = root.RenameReplace(f.Path, f.NewPath)
				record("Root.RenameReplace", -1, e)
			case "mc_prepare", "mc_restore", "mc_unlink", "mc_rmdir", "mc_rename", "mc_alternate", "mc_create", "mc_recreate", "mc_link", "mc_revoke", "mc_set_a", "mc_set_b":
				if root == nil || file != nil || held != nil || spec.OperationViewRoot || spec.Reclaim || spec.AllowSharedMutation || spec.JoinExisting != (spec.ActorID != "client1") || f.NewPath != "" {
					return fmt.Errorf("invalid race helper state")
				}
				e = root.AtomicProbe(spec.MetadataCase, spec.ActorID, f.Op, f.Path, f.Metadata.Inode)
				record("Root.AtomicProbe", -1, e)
			case "md_times", "md_move_link", "md_stat_child", "md_unlink_missing", "md_unlink_repeat", "md_truncate_negative", "md_truncate_dir", "pin_child", "race_child", "link_exists", "link_missing", "deny_chmod", "race_rename", "race_unlink", "deny_write", "deny_rename", "deny_unlink", "permission_open", "rename_nonempty", "rename_conflict":
				allowed := ((spec.MetadataCase == "metadata.alias_permission" || spec.MetadataCase == "metadata.replace_permission") && spec.ActorID == "client2" && spec.JoinExisting && f.Op == "permission_open") ||
					(spec.MetadataCase == "meta.rename_unlink_race" && ((spec.ActorID == "client1" && f.Op == "race_rename") || (spec.ActorID == "client2" && f.Op == "race_unlink"))) ||
					(spec.MetadataCase == "meta.rmdir_create_race" && spec.ActorID == "client2" && spec.JoinExisting && (f.Op == "pin_child" || f.Op == "race_child")) ||
					(spec.MetadataCase == "fs.metadata_single" && spec.ActorID == "client1" && !spec.JoinExisting && (f.Op == "md_times" || f.Op == "md_move_link")) ||
					(spec.MetadataCase == "fs.metadata_errno" && spec.ActorID == "client1" && !spec.JoinExisting && (f.Op == "md_stat_child" || f.Op == "md_unlink_missing" || f.Op == "md_unlink_repeat" || f.Op == "md_truncate_negative" || f.Op == "md_truncate_dir")) ||
					(spec.MetadataCase == "fs.hardlink_failure_integrity" && spec.ActorID == "client1" && !spec.JoinExisting && (f.Op == "link_exists" || f.Op == "link_missing")) ||
					(spec.MetadataCase == "metadata.denied_mutations" && spec.ActorID == "client2" && (f.Op == "deny_chmod" || f.Op == "deny_write" || f.Op == "deny_rename" || f.Op == "deny_unlink")) ||
					(spec.MetadataCase == "fs.rename_nonempty_integrity" && spec.ActorID == "client1" && (f.Op == "rename_nonempty" || f.Op == "rename_conflict"))
				if !allowed || root == nil || file != nil || held != nil || spec.OperationViewRoot || spec.Reclaim {
					return fmt.Errorf("invalid metadata probe state")
				}
				e = root.MetadataProbe(f.Op, f.Path, f.NewPath, f.Metadata.Inode)
				record("Root.MetadataProbe", -1, e)
			case "probe_exclusive", "mkdir", "rmdir", "readdir_at", "readdir_pages_at":
				if root == nil || file != nil {
					return fmt.Errorf("invalid directory operation state")
				}
				switch f.Op {
				case "probe_exclusive":
					e = root.ProbeExclusive(f.Path)
					record("Root.ProbeExclusive", -1, e)
				case "mkdir":
					e = root.Mkdir(f.Path)
					record("Root.Mkdir", -1, e)
				case "rmdir":
					e = root.Rmdir(f.Path)
					record("Root.Rmdir", -1, e)
				case "readdir_at":
					r.Names, e = root.ReadDirAt(f.Path)
					record("Root.ReadDirAt", -1, e).Value = fmt.Sprintf("%d 项", len(r.Names))
				case "readdir_pages_at":
					r.Pages, e = root.ReadDirPagesAt(f.Path, int(f.Size))
					record("Root.ReadDirPagesAt", -1, e)
				}
			case "rewrite_shared_sync":
				if root == nil || file != nil || held != nil || spec.MetadataCase != "data.truncate_append_handoff" || spec.ActorID != "client2" || !spec.JoinExisting || spec.OperationViewRoot || spec.Reclaim || spec.AllowSharedMutation || f.Path != "payload" {
					return fmt.Errorf("invalid peer rewrite state")
				}
				r.Result.Bytes, e = root.RewriteSharedSync(f.Metadata.Inode, f.Data)
				record("Root.RewriteSharedSync", -1, e).Returned = &r.Result.Bytes
			case "publish_mutation":
				if root == nil || file != nil || f.Mutation == nil {
					return fmt.Errorf("invalid publication mutation state")
				}
				r.Result.Bytes, e = root.PublishMutation(f.Path, *f.Mutation)
				record("Root.PublishMutation", -1, e).Returned = &r.Result.Bytes
			case "truncate":
				if root == nil || file != nil {
					return fmt.Errorf("invalid truncate state")
				}
				e = root.Truncate(f.Path, f.Size)
				record("Root.Truncate", -1, e)
			case "pwrite_block_once":
				actorOK := (spec.ActorID == "client1" && !spec.JoinExisting) || (spec.ActorID == "client2" && spec.JoinExisting)
				if root == nil || file != nil || held != nil || !actorOK || spec.OperationViewRoot || spec.Reclaim || spec.AllowSharedMutation || spec.MetadataCase != "data.pwrite_history" {
					return fmt.Errorf("invalid history writer state")
				}
				r.Result.Bytes, e = root.PwriteBlockOnce(f.Path, f.Offset, f.Data)
				record("Root.PwriteBlockOnce", -1, e).Returned = &r.Result.Bytes
			case "history_commit":
				if root == nil || file != nil || held != nil || spec.MetadataCase != posix.CloseHistory || f.History == nil || f.Path != "payload" || spec.Reclaim || spec.OperationViewRoot || spec.AllowSharedMutation || spec.JoinExisting != (spec.ActorID == "client2") {
					return errors.New("invalid history writer")
				}
				var v posix.HistoryCommit
				v, e = root.CommitHistory(spec.ActorID, *f.History, f.Data)
				r.Commit = &v
				r.Result.Bytes = v.Bytes
				call := record("Root.CommitHistory", -1, e)
				call.Value = fmt.Sprintf("phase=%d inode=%d bytes=%d synced=%t closed=%t", f.History.Phase, f.History.Inode, v.Bytes, v.Synced, v.Closed)
			case "pwrite_sync":
				if root == nil || file != nil {
					return fmt.Errorf("invalid pwrite state")
				}
				e = root.PwriteSync(f.Path, f.Offset, f.Data)
				record("Root.PwriteSync", -1, e)
				if e == nil {
					r.Result.Bytes = int64(len(f.Data))
				}
			case "pwrite_shared_sync":
				if root == nil || file != nil {
					return fmt.Errorf("invalid shared pwrite state")
				}
				e = root.PwriteSharedSync(f.Path, f.Offset, f.Data)
				record("Root.PwriteSharedSync", -1, e)
				if e == nil {
					r.Result.Bytes = int64(len(f.Data))
				}
			case "truncate_sync":
				if root == nil || file != nil {
					return fmt.Errorf("invalid truncate sync state")
				}
				e = root.TruncateSync(f.Path, f.Size)
				record("Root.TruncateSync", -1, e)
			case "prepare_writer_handoff", "activate_writer_handoff":
				if root == nil || file != nil || held != nil || !spec.AllowWriterHandoff || !spec.JoinExisting || spec.ActorID != "client3" || spec.AllowSharedMutation || spec.Reclaim || spec.OperationViewRoot {
					return fmt.Errorf("invalid writer handoff state")
				}
				if f.Op == "prepare_writer_handoff" {
					e = root.PrepareWriterHandoff(f.Target, f.Digest, f.Size)
					record("Root.PrepareWriterHandoff", -1, e)
				} else {
					dirMode, fileMode := os.FileMode(0700), os.FileMode(0600)
					if spec.CrossHost {
						dirMode, fileMode = spec.CrossHostDirectoryMode, spec.CrossHostFileMode
						if dirMode == 0 && fileMode == 0 {
							dirMode, fileMode = 0755, 0644
						}
					}
					e = root.ActivateWriterHandoff(f.Target, f.Digest, f.Size, dirMode, fileMode)
					record("Root.ActivateWriterHandoff", -1, e)
				}
			case "digest_first_open":
				if root == nil || file != nil {
					return fmt.Errorf("invalid first-open digest state")
				}
				r.Digest, r.Result.Bytes, e = root.DigestFirstOpen(f.Path)
				record("Root.DigestFirstOpen", -1, e).Returned = &r.Result.Bytes
			case "digest_file":
				if root == nil || file != nil {
					return fmt.Errorf("invalid digest state")
				}
				r.Digest, r.Result.Bytes, e = root.DigestFile(f.Path)
				record("Root.DigestFile", -1, e).Returned = &r.Result.Bytes
			case "read_at":
				if root == nil || file != nil {
					return fmt.Errorf("invalid positioned read state")
				}
				r.Data, e = root.ReadAt(f.Path, f.Offset, int(f.Size))
				record("Root.ReadAt", -1, e).Returned = &r.Result.Bytes
				r.Result.Bytes = int64(len(r.Data))
			case "io_pattern_write":
				if root == nil || file != nil || held != nil || !posix.SafeRelativePath(f.Path) {
					return fmt.Errorf("invalid io pattern state")
				}
				r.Digest, r.Result.Bytes, e = root.WriteIOPattern(f.Path, f.Size, f.Seed, f.Pattern)
				record("Root.WriteIOPattern", -1, e).Returned = &r.Result.Bytes
			case "close":
				if file != nil {
					fd := int(file.Fd())
					e = file.Close()
					record("File.Close", fd, e)
					file = nil
				}
				if held != nil {
					fd, _ := held.OpenEvidence()
					ce := held.Close()
					record("HeldFile.Close", fd, ce)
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
