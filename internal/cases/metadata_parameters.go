package cases

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// validateMetadataParameters validates execution inputs and backend limits before a handler runs.
func validateMetadataParameters(d CaseDefinition) (bool, error) {
	var keys []string
	switch d.ID {
	case "metadata.rsync_incremental", "metadata.rsync_small_file_dataset", "metadata.tar_backup_restore", "metadata.ctime_cross_client", "metadata.mtime_cross_client", "metadata.directory_attr_roundtrip", "metadata.rename_overwrite_identity", "metadata.unlink_recreate_identity", "metadata.readdir_stat_manifest_consistency", "metadata.three_client_convergence", "metadata.permission_change_visibility":
		return true, validateParameterKeys(d)
	case "meta.readdir_mutation":
		if e := validateParameterKeys(d, "directory"); e != nil {
			return true, e
		}
		return true, validateParameterName(d.Parameters["directory"])
	case "meta.negative_dentry_create_publish":
		keys = []string{"filename", "version_size"}
	case "meta.negative_dentry_rename_publish", "meta.rename_visibility":
		keys = []string{"source", "destination", "version_size"}
	case "meta.rename_recreate_old_visibility":
		keys = []string{"source", "destination", "v1_size", "v2_size"}
	case "meta.rename_overwrite_strict", "meta.rename_overwrite_atomicity":
		keys = []string{"target", "staged", "rounds", "version_size"}
	case "meta.remote_cache_rename_overwrite_atomicity":
		keys = []string{"target", "staged", "rounds", "version_size", "cache_quiet_period"}
	case "meta.batch_namespace_visibility":
		keys = []string{"file_count", "file_size", "rename_count"}
	case "meta.directory_tree_rename_visibility":
		keys = []string{"source", "destination", "file_sizes"}
	case "meta.deep_path_functionality":
		keys = []string{"depth", "source", "renamed", "final", "leaf"}
	case "meta.single_dir_create_visibility":
		keys = []string{"directory", "file_count"}
	case "meta.readdir_pagination_large_dir":
		keys = []string{"directory", "file_count", "page_size"}
	default:
		return false, nil
	}
	fail := func(err error) (bool, error) { return true, fmt.Errorf("case %s parameters: %w", d.ID, err) }
	if err := validateParameterKeys(d, keys...); err != nil {
		return fail(err)
	}
	sizes := map[string]int{}
	counts := map[string]int{}
	names := map[string]bool{}
	for _, key := range keys {
		value := d.Parameters[key]
		switch key {
		case "filename", "source", "destination", "target", "staged", "renamed", "final", "leaf", "directory":
			if err := validateParameterName(value); err != nil {
				return fail(fmt.Errorf("%s: %w", key, err))
			}
			if names[value] {
				return fail(fmt.Errorf("path names must be distinct: %q", value))
			}
			names[value] = true
		case "version_size", "v1_size", "v2_size", "file_size":
			n, err := parseParameterSize(value)
			if err != nil {
				return fail(fmt.Errorf("%s: %w", key, err))
			}
			sizes[key] = n
			if n > 16<<20 {
				return fail(fmt.Errorf("%s must be at most 16MiB", key))
			}
		case "rounds", "depth", "file_count", "rename_count", "page_size":
			n, err := strconv.Atoi(value)
			if err != nil || n < 1 || n > 10000 {
				return fail(fmt.Errorf("%s must be an integer in 1..10000", key))
			}
			counts[key] = n
		case "cache_quiet_period":
			duration, err := time.ParseDuration(value)
			if err != nil || duration <= 0 || duration > time.Minute {
				return fail(fmt.Errorf("cache_quiet_period must be in (0,1m]"))
			}
		case "file_sizes":
			parts := strings.Split(value, ",")
			if len(parts) != 3 {
				return fail(fmt.Errorf("file_sizes requires exactly three sizes"))
			}
			for _, part := range parts {
				n, err := parseParameterSize(strings.TrimSpace(part))
				if err != nil {
					return fail(err)
				}
				if n > 16<<20 {
					return fail(fmt.Errorf("tree file size must be at most 16MiB"))
				}
			}
		}
	}
	switch d.ID {
	case "meta.rename_overwrite_strict", "meta.rename_overwrite_atomicity", "meta.remote_cache_rename_overwrite_atomicity":
		if int64(counts["rounds"]+1)*int64(sizes["version_size"]) > 256<<20 {
			return fail(fmt.Errorf("all versions together must be at most 256MiB"))
		}
	case "meta.batch_namespace_visibility":
		count, renamed := counts["file_count"], counts["rename_count"]
		if renamed >= count {
			return fail(fmt.Errorf("rename_count must be smaller than file_count"))
		}
		if int64(count)*int64(sizes["file_size"]) > 64<<20 {
			return fail(fmt.Errorf("batch content must be at most 64MiB"))
		}
	case "meta.deep_path_functionality":
		if counts["depth"] > 100 {
			return fail(fmt.Errorf("depth must be in 1..100"))
		}
	case "meta.single_dir_create_visibility":
		count := counts["file_count"]
		if count < 2 || count > 1000 {
			return fail(fmt.Errorf("file_count must be in 2..1000"))
		}
	case "meta.readdir_pagination_large_dir":
		if counts["file_count"] > 5000 || counts["page_size"] > 4096 {
			return fail(fmt.Errorf("file_count must be <=5000 and page_size <=4096"))
		}
	}
	return true, nil
}

func metadataTreeSizes(value string) []int {
	parts := strings.Split(value, ",")
	out := make([]int, len(parts))
	for i, part := range parts {
		out[i], _ = parseParameterSize(strings.TrimSpace(part))
	}
	return out
}
