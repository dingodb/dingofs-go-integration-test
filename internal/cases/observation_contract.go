package cases

import (
	"time"

	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/report"
)

const (
	CloseToOpen      = "close-to-open"
	CacheExpiry      = "cache-expiry"
	Atomicity        = "atomicity"
	FileHandle       = "file-handle"
	FinalConsistency = "final-consistency"

	FuseAttrFlag  = "fuse_attr_cache_timeout_s"
	FuseEntryFlag = "fuse_entry_cache_timeout_s"
	InodeTTLFlag  = "vfs_meta_inode_attr_ttl_s"
	DentryTTLFlag = "vfs_meta_dentry_cache_ttl_s"
	ChunkTTLFlag  = "vfs_meta_chunk_fresh_time_s"
)

// Only the publication workflows support the configurable checkpoint
// policy and its single-mount variant. Range I/O always uses two mounts.
func usesCTOPublication(id string) bool {
	switch id {
	case "data.close_to_open_visibility", "data.close_to_open_overwrite_visibility",
		"data.close_to_open_append_visibility", "data.close_to_open_shrink_visibility",
		"data.close_to_open_extend_visibility", "data.close_to_open_chunk_visibility",
		"data.overwrite_reopen_visibility":
		return true
	}
	return false
}

// Ordinary publication checks retain a case-local window. Each case
// selects its contract independently of other cases sharing the mounts.
func CaseContract(id string) string {
	if posix.IsAtomicRace(id) {
		return Atomicity
	}
	if usesCTOPublication(id) || posix.IsRangeIO(id) {
		return CloseToOpen
	}
	switch id {
	case "meta.rename_overwrite_atomicity", "meta.remote_cache_rename_overwrite_atomicity",
		"meta.rename_overwrite_strict", "meta.exclusive_create_race", "meta.file_directory_race",
		"meta.mkdir_race", "meta.rmdir_create_race", "meta.rename_unlink_race", "meta.unlink_open_race",
		"meta.parallel_rename", "meta.parallel_create_unlink", "meta.warm_exclusive_create",
		"data.pwrite_history", "data.overlap_ranges", "data.overwrite_read_race", "data.shrink_read_race",
		"data.disjoint_pwrite":
		return Atomicity
	case "data.unlink_open_fd", "data.rename_open_fd_persistence",
		"data.hardlink_open_fd_lifecycle", "data.write_during_read_consistency", "data.rename_held_write",
		"data.replace_held_updates", "data.recreate_held_updates", "data.writeback_rename_held_fd",
		"data.held_alias_rename", "meta.replace_open_snapshot", "data.hot_replace_held":
		return FileHandle
	}
	if len(CacheFlags(id)) > 0 {
		return CacheExpiry
	}
	return FinalConsistency
}

func CacheFlags(id string) []string {
	if posix.IsAtomicRace(id) {
		return []string{InodeTTLFlag, DentryTTLFlag, FuseAttrFlag, FuseEntryFlag}
	}
	switch id {
	case "data.truncate_open_fd_visibility", "metadata.ctime_cross_client", "metadata.mtime_cross_client", "metadata.directory_attr_roundtrip":
		return []string{InodeTTLFlag}
	case "data.shrink_read_race":
		return []string{FuseAttrFlag, FuseEntryFlag}
	case "meta.directory_reuse_visibility", "meta.remote_metadata_matrix", "meta.rename_overwrite_strict":
		return []string{InodeTTLFlag, DentryTTLFlag, FuseAttrFlag, FuseEntryFlag}
	case "data.writeback_rename_held_fd", "meta.rename_overwrite_atomicity", "meta.remote_cache_rename_overwrite_atomicity",
		"meta.parallel_create_unlink", "meta.parallel_rename", "meta.rmdir_create_race", "meta.rename_unlink_race", "meta.unlink_open_race":
		return []string{DentryTTLFlag, FuseAttrFlag, FuseEntryFlag}
	case "data.unlink_open_fd", "meta.batch_namespace_visibility", "meta.directory_tree_rename_visibility",
		"meta.rename_recreate_old_visibility", "meta.rename_visibility",
		"metadata.rename_overwrite_identity", "metadata.unlink_recreate_identity":
		return []string{DentryTTLFlag}
	case "data.chunk_cache_matrix":
		return []string{ChunkTTLFlag}
	}
	return nil
}

// Both mutators have warmed each other's paths. A cold third mount and
// a held descriptor never need a path-expiry delay.
func ObserverFlags(id, role string) []string {
	if posix.IsAtomicRace(id) {
		if role == "client1" || role == "client2" {
			return CacheFlags(id)
		}
		return nil
	}
	switch id {
	case "meta.parallel_create_unlink", "meta.parallel_rename", "meta.rmdir_create_race", "meta.rename_unlink_race":
		if role == "client1" || role == "client2" {
			return CacheFlags(id)
		}
		return nil
	case "meta.directory_reuse_visibility", "data.shrink_read_race", "data.writeback_rename_held_fd", "meta.rename_overwrite_atomicity", "meta.remote_cache_rename_overwrite_atomicity", "meta.rename_overwrite_strict", "meta.unlink_open_race", "meta.remote_metadata_matrix":
		if role != "client2" {
			return nil
		}
	}
	if role == "client1" {
		return nil
	}
	return CacheFlags(id)
}

// The inode freshness predicate is strict. Dentry and read-chunk entries
// remain usable at equality, so cross the next whole-second tick.
func NewCacheBoundary(role, flag string, seconds int, source string) report.CacheBoundary {
	window := seconds
	if flag == DentryTTLFlag || flag == ChunkTTLFlag {
		window++
	}
	return report.CacheBoundary{Role: role, Flag: flag, TTLS: seconds, WindowS: window, Source: source}
}

func (c *CaseContext) cacheWindow(role, flag string) time.Duration {
	for _, b := range c.CacheBoundaries {
		if b.Role == role && b.Flag == flag {
			return time.Duration(b.WindowS) * time.Second
		}
	}
	// Direct handlers may run without the runner's configuration snapshot.
	return time.Duration(NewCacheBoundary(role, flag, 10, "default").WindowS) * time.Second
}

func (c *CaseContext) checkBoundary(key string, window, elapsed time.Duration, matched bool) error {
	if window == 0 {
		return c.Checks.Bool(key, true, matched)
	}
	return c.Checks.Duration(key, window, elapsed)
}

// No probes while waiting. All relevant caches age from the same quiet
// boundary. The runner records and verifies the flags of each warm reader.
func (c *CaseContext) updateWindow(vfs string) time.Duration {
	var w time.Duration
	for _, b := range c.CacheBoundaries {
		if b.Flag == FuseAttrFlag || b.Flag == FuseEntryFlag || b.Flag == vfs {
			w = max(w, time.Duration(b.WindowS)*time.Second)
		}
	}
	return w
}

func (c *CaseContext) observationWindow(phase string) (time.Duration, error) {
	if (c.caseID == "meta.directory_reuse_visibility" || posix.IsAtomicRace(c.caseID)) && phase == "final" {
		return max(c.updateWindow(InodeTTLFlag), c.updateWindow(DentryTTLFlag)), nil
	}
	switch c.caseID {
	case "data.shrink_read_race":
		if phase == "final" {
			return c.updateWindow(""), nil
		}
	case "data.writeback_rename_held_fd":
		if phase == "new" {
			return c.updateWindow(DentryTTLFlag), nil
		}
	case "meta.rename_overwrite_atomicity", "meta.remote_cache_rename_overwrite_atomicity", "meta.rmdir_create_race", "meta.rename_unlink_race":
		if phase == "final" {
			return c.updateWindow(DentryTTLFlag), nil
		}
	case "meta.parallel_create_unlink", "meta.parallel_rename":
		if phase == "published" {
			return c.updateWindow(DentryTTLFlag), nil
		}
	case "meta.unlink_open_race":
		if phase == "unlink" {
			return c.updateWindow(DentryTTLFlag), nil
		}
	}
	switch c.rule {
	case CloseToOpen, Atomicity, FileHandle:
		return 0, nil
	case CacheExpiry:
		switch c.caseID {
		case "meta.remote_metadata_matrix":
			if phase == "renamed" {
				return max(c.cacheWindow("client2", DentryTTLFlag), c.updateWindow("")), nil
			}
			if phase == "overwritten" || phase == "truncated" {
				return max(c.cacheWindow("client2", InodeTTLFlag), c.updateWindow("")), nil
			}
			return c.cacheWindow("client2", InodeTTLFlag), nil
		case "data.truncate_open_fd_visibility", "metadata.ctime_cross_client", "metadata.mtime_cross_client", "metadata.directory_attr_roundtrip":
			return c.cacheWindow("client2", InodeTTLFlag), nil
		case "metadata.rename_overwrite_identity", "metadata.unlink_recreate_identity":
			return c.cacheWindow("client2", DentryTTLFlag), nil
		}
	}
	return visibilityWindow(c.ConsistencyWindow)
}

func (e ExecutionRequirements) Contract() string {
	if len(e.ConsistencyContracts) == 0 {
		return ""
	}
	return e.ConsistencyContracts[0]
}

// PublicationWindow applies to ordinary final checks, including the
// non-rename phases of mixed namespace workflows.
func (c Case) PublicationWindow() time.Duration {
	if len(c.Execution.ConsistencyContracts) == 0 {
		return 0
	}
	if c.Execution.ConsistencyWindow > 0 {
		return c.Execution.ConsistencyWindow
	}
	switch c.ID {
	case "meta.batch_namespace_visibility", "meta.directory_tree_rename_visibility", "meta.rename_recreate_old_visibility", "meta.rename_visibility":
		return defaultConsistencyWindow
	}
	if c.Execution.Contract() == FinalConsistency {
		return defaultConsistencyWindow
	}
	return 0
}
