package cases

import (
	"fmt"
	"strings"
	"time"
)

// validateCacheParameters checks executable inputs and backend limits before execution.
func validateCacheParameters(d CaseDefinition) (bool, error) {
	if IsLocalHotCase(d.ID) {
		return true, validateHotParameters(d)
	}
	if strings.HasPrefix(d.ID, "cache.joint_remote_") {
		if err := validateParameterKeys(d, "filename", "version_size"); err != nil {
			return true, err
		}
		if err := validateParameterName(d.Parameters["filename"]); err != nil {
			return true, err
		}
		size, err := parseParameterSize(d.Parameters["version_size"])
		if err != nil || size <= 0 || size > 16<<20 {
			return true, fmt.Errorf("joint payload must be positive and at most 16MiB")
		}
		if (d.ID == "cache.joint_remote_fill_write_read" || d.ID == "cache.joint_remote_expire_refill") && size != 16<<20 {
			return true, fmt.Errorf("measured remote fill requires 16MiB")
		}
		if d.ID == "cache.joint_remote_capacity_cycle" && (size != 32<<10 || d.Parameters["filename"] != "payload") {
			return true, fmt.Errorf("capacity cycle requires payload at 32KiB")
		}
		if strings.HasSuffix(d.ID, "direct_read") && size != 1<<20+1 {
			return true, fmt.Errorf("direct read requires 1MiB+1")
		}
		if size < 2 && (strings.HasSuffix(d.ID, "truncate_refresh") || strings.HasSuffix(d.ID, "delete_recreate")) {
			return true, fmt.Errorf("half-size mutation requires at least 2 bytes")
		}
		return true, nil
	}
	stage := false
	switch d.ID {
	case "cache.layered_read", "cache.local_stage_remote_fill_true_writeback_read", "cache.local_stage_remote_fill_false_writeback_read":
		stage = true
	case "cache.writeback_hot_mutation", "cache.writeback_suffix":
		if len(d.Parameters["filename"]) > 246 {
			return true, fmt.Errorf("local cache probe name too long")
		}
	case "cache.local_expire_refill", "cache.remote_group_isolation", "cache.layered_peer_handoff", "cache.remote_node_reuse", "cache.remote_lazy_reuse", "cache.remote_peer_handoff", "cache.remote_path_isolation", "cache.layered_path_isolation", "cache.refresh_remote_cycles", "cache.refresh_layered_cycles", "cache.refresh_local_cycles", "cache.refresh_local_overwrite", "cache.refresh_local_recreate", "cache.refresh_writeback_shorten", "cache.refresh_writeback_replace", "cache.refresh_remote_shorten", "cache.refresh_remote_replace", "cache.refresh_layered_recreate", "cache.refresh_layered_replace", "cache.member_outage_overwrite_visibility", "cache.member_outage_read", "cache.no_cache_read", "data.remote_cache_overwrite_visibility", "data.remote_shared_cache_overwrite_visibility",
		"cache.remote_read", "cache.remote_read_fill_false", "cache.remote_writeback_read", "cache.local_disk_read",
		"cache.local_disk_writeback_read", "cache.local_stage_remote_fill_false_cto_read", "cache.local_stage_remote_fill_true_cto_read":
	default:
		return false, nil
	}
	keys := []string{"filename", "version_size"}
	if stage {
		keys = append(keys, "stage_wait", "cache_clear_wait")
	}
	if err := validateParameterKeys(d, keys...); err != nil {
		return true, err
	}
	if err := validateParameterName(d.Parameters["filename"]); err != nil {
		return true, fmt.Errorf("filename: %w", err)
	}
	size, err := parseParameterSize(d.Parameters["version_size"])
	if err != nil || size <= 0 || size > 16<<20 || size%4096 != 0 {
		return true, fmt.Errorf("version_size must be a positive multiple of 4KiB, at most 16MiB (got %q)", d.Parameters["version_size"])
	}
	if (d.ID == "cache.writeback_hot_mutation" || d.ID == "cache.writeback_suffix") && (size < 8192 || size > 4<<20) {
		return true, fmt.Errorf("local probes require 8KiB to 4MiB")
	}
	if stage {
		for _, key := range []string{"stage_wait", "cache_clear_wait"} {
			duration, err := time.ParseDuration(d.Parameters[key])
			if err != nil || duration <= 0 || duration > 10*time.Minute {
				return true, fmt.Errorf("%s must be positive and at most 10m", key)
			}
		}
	}
	return true, nil
}
