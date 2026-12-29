package cases

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// dataSizeList is used only after the catalog has validated every element.
func dataSizeList(raw string, fallback []int) []int {
	if raw == "" {
		return fallback
	}
	out, err := parseDataSizeList(raw)
	if err != nil {
		panic(err)
	}
	return out
}
func parseDataSizeList(raw string) ([]int, error) {
	parts := strings.Split(raw, ",")
	if len(parts) != 3 {
		return nil, fmt.Errorf("expected exactly three sizes, got %q", raw)
	}
	sizes := make([]int, 3)
	for i, part := range parts {
		n, e := parseParameterSize(strings.TrimSpace(part))
		if e != nil {
			return nil, e
		}
		if n > 65<<20+64<<10 {
			return nil, fmt.Errorf("data size exceeds 65 MiB + 64 KiB backend limit")
		}
		sizes[i] = n
	}
	return sizes, nil
}

var ioMatrixPatterns = [...]string{"sequential", "reverse", "random", "overlap"}

// validateDataParameters checks executable inputs and backend limits before execution.
func validateDataParameters(d CaseDefinition) (bool, error) {
	if d.ID == "io.block_size_integrity_matrix" {
		if err := validateParameterKeys(d, "block_sizes"); err != nil {
			return true, err
		}
		sizes, err := parseIOMatrixSizes(d.Parameters["block_sizes"])
		want := []int64{4 << 10, 128 << 10, 4 << 20, 16 << 20, 64 << 20}
		if err != nil || !slices.Equal(sizes, want) {
			return true, fmt.Errorf("block_sizes must be 4KiB,128KiB,4MiB,16MiB,64MiB")
		}
		return true, nil
	}
	if d.ID == "io.random_sequential_pattern_matrix" {
		keys := []string{"file_size"}
		// Older definitions spelled out the fixed matrix as an input.
		if patterns, ok := d.Parameters["patterns"]; ok {
			if patterns != strings.Join(ioMatrixPatterns[:], ",") {
				return true, fmt.Errorf("invalid io patterns")
			}
			keys = append(keys, "patterns")
		}
		if err := validateParameterKeys(d, keys...); err != nil {
			return true, err
		}
		sizes, err := parseIOMatrixSizes(d.Parameters["file_size"])
		if err != nil || len(sizes) != 1 || sizes[0] <= 0 || sizes[0] > 64<<20 {
			return true, fmt.Errorf("invalid io pattern file_size")
		}
		return true, nil
	}
	if d.ID == "data.hardlink_open_fd_lifecycle" {
		return true, validateParameterKeys(d)
	}
	if d.ID == "data.rename_open_fd_persistence" || d.ID == "data.truncate_open_fd_visibility" {
		if err := validateParameterKeys(d, "filename"); err != nil {
			return true, err
		}
		return true, validateParameterName(d.Parameters["filename"])
	}
	if d.ID == "data.write_during_read_consistency" || d.ID == "data.overwrite_reopen_visibility" {
		if err := validateParameterKeys(d, "filename", "version_size"); err != nil {
			return true, err
		}
		if err := validateParameterName(d.Parameters["filename"]); err != nil {
			return true, err
		}
		n, err := parseParameterSize(d.Parameters["version_size"])
		if err != nil || n > 16<<20 {
			return true, fmt.Errorf("invalid held read version_size")
		}
		return true, nil
	}
	if d.ID == "data.writeback_rename_publish" || d.ID == "data.writeback_rename_held_fd" || d.ID == "data.writeback_recreate_inode" || d.ID == "data.two_writer_truncate_append" || d.ID == "meta.remote_metadata_matrix" {
		if err := validateParameterKeys(d, "filename", "version_size"); err != nil {
			return true, err
		}
		if err := validateParameterName(d.Parameters["filename"]); err != nil {
			return true, err
		}
		size, err := parseParameterSize(d.Parameters["version_size"])
		if err != nil {
			return true, err
		}
		if size < 2 || size > 16<<20 {
			return true, fmt.Errorf("normal publication version_size must be in 2..16 MiB")
		}
		return true, nil
	}
	if d.ID == "data.chunk_cache_matrix" {
		if err := validateParameterKeys(d, "filename"); err != nil {
			return true, err
		}
		return true, validateParameterName(d.Parameters["filename"])
	}
	if d.ID == "data.generation_invalidation_matrix" || d.ID == "data.generation_first_open" {
		if err := validateParameterKeys(d, "filename", "version_size", "shrink_size", "iterations"); err != nil {
			return true, err
		}
		if err := validateParameterName(d.Parameters["filename"]); err != nil {
			return true, err
		}
		size, err := parseParameterSize(d.Parameters["version_size"])
		if err != nil {
			return true, err
		}
		shrink, err := parseParameterSize(d.Parameters["shrink_size"])
		if err != nil {
			return true, err
		}
		count, err := strconv.Atoi(d.Parameters["iterations"])
		if size > 16<<20 || shrink <= 0 || shrink >= size || err != nil || count < 5 || count > 100 {
			return true, fmt.Errorf("invalid generation matrix sizes or iterations")
		}
		return true, nil
	}
	if d.ID == "data.size_transition_matrix" {
		if err := validateParameterKeys(d, "filename", "small_size", "medium_size", "large_size"); err != nil {
			return true, err
		}
		if err := validateParameterName(d.Parameters["filename"]); err != nil {
			return true, err
		}
		values := make([]int, 3)
		for i, key := range []string{"small_size", "medium_size", "large_size"} {
			n, err := parseParameterSize(d.Parameters[key])
			if err != nil {
				return true, err
			}
			values[i] = n
		}
		if values[0] <= 0 || values[0] >= values[1] || values[1] >= values[2] || values[2] > 65<<20+64<<10 {
			return true, fmt.Errorf("size transition boundaries must increase within backend limit")
		}
		return true, nil
	}
	if d.ID == "data.writeback_stale_stage_no_replay" {
		if err := validateParameterKeys(d, "filename", "version_size", "read_count"); err != nil {
			return true, err
		}
		if d.Parameters["filename"] != "payload" {
			return true, fmt.Errorf("ownership transfer requires payload filename")
		}
		size, err := parseParameterSize(d.Parameters["version_size"])
		if err != nil {
			return true, err
		}
		if size <= 0 || size > 16<<20 {
			return true, fmt.Errorf("stale-stage version_size must be in 1..16 MiB")
		}
		count, err := strconv.Atoi(d.Parameters["read_count"])
		if err != nil || count < 2 || count > 100 {
			return true, fmt.Errorf("read_count must be in 2..100")
		}
		return true, nil
	}
	switch d.ID {
	case "data.seeded_truncate_mix", "data.random_overwrite_remount", "data.random_overwrite_drained", "data.chunk_remote_first", "data.size_boundary_transitions", "data.truncate_append_handoff", "data.held_reopen_first", "data.fsync_open_sample", "data.writeback_close_history", "data.overlap_ranges", "data.overwrite_read_race", "data.shrink_read_race", "data.regrow_cycles", "data.seeded_boundary_patches", "data.shrink_sparse_patch", "data.seam_handoff", "data.empty_peer_rewrite", "data.linked_name_reuse", "data.replace_linked_pair", "data.rotate_then_patch", "data.same_page_writes", "data.truncate_patch_cycles", "data.alias_patch_refresh", "data.shrink_prefix_race", "data.replace_alias_race", "data.recreate_dual_write", "data.sliding_handoff", "data.deep_tree_move", "data.mixed_seam_swap", "data.mixed_tail_handoff", "data.sync_rename_close", "data.sparse_double_seam", "data.negative_alias_publish", "data.held_alias_rename", "data.alias_append_after_cut", "data.fdatasync_replace", "data.chunk_cut_regrow", "data.writer_return", "data.replace_held_updates", "data.recreate_held_updates", "data.fsync_two_readers":
		return true, validateParameterKeys(d)
	case "data.disjoint_pwrite":
		if e := validateParameterKeys(d, "filename"); e != nil {
			return true, e
		}
		return true, validateParameterName(d.Parameters["filename"])
	case "data.sparse_seek_write":
		if e := validateParameterKeys(d, "filename", "hole_offset"); e != nil {
			return true, e
		}
		if e := validateParameterName(d.Parameters["filename"]); e != nil {
			return true, e
		}
		offset, e := parseParameterSize(d.Parameters["hole_offset"])
		if e != nil {
			return true, e
		}
		if offset < 4096 || offset > 64<<20 {
			return true, fmt.Errorf("hole_offset must be in 4KiB..64MiB")
		}
		return true, nil
	case "fs.smoke", "data.overwrite", "data.overwrite_visibility", "data.unlink_recreate_visibility", "data.unlink_recreate_immediate", "data.serial_strict_matrix",
		"data.fsync_visibility", "data.close_to_open_visibility", "data.close_to_open_overwrite_visibility",
		"data.remount_persistence", "data.writeback_restart_recovery", "data.writeback_remote_persistence",
		"data.fsync_crash_recovery", "data.fdatasync_open_crash_recovery", "data.close_only_crash_diagnostic", "data.open_unsynced_crash_diagnostic",
		"data.multi_reader_visibility", "data.unlink_open_fd":
		if e := validateParameterKeys(d, "filename", "version_size"); e != nil {
			return true, e
		}
		if e := validateParameterName(d.Parameters["filename"]); e != nil {
			return true, e
		}
		size, e := parseParameterSize(d.Parameters["version_size"])
		if e != nil {
			return true, e
		}
		if size > 16<<20 {
			return true, fmt.Errorf("data size exceeds 16 MiB read limit")
		}
		return true, nil
	}
	var keys []string
	switch d.ID {
	case "data.append_visibility":
		keys = []string{"filename", "initial_size", "append_size"}
	case "data.truncate_append_visibility", "data.truncate_append_continuous_visibility":
		keys = []string{"filename", "initial_size", "rewrite_size", "append_size"}
	case "data.truncate_visibility":
		keys = []string{"filename", "initial_size", "truncated_size"}
	case "data.truncate_extend_zero_fill":
		keys = []string{"filename", "initial_size", "extended_size"}
	case "data.close_to_open_shrink_visibility", "data.close_to_open_extend_visibility", "data.close_to_open_append_visibility", "data.close_to_open_chunk_visibility":
		keys = []string{"filename", "version_sizes"}
	case "data.chunk_boundary_partial_overwrite":
		keys = []string{"initial_size", "overwrite_offsets", "overwrite_size", "truncate_sizes"}
	default:
		return false, nil
	}
	if e := validateParameterKeys(d, keys...); e != nil {
		return true, e
	}
	sizes := map[string]int{}
	for _, key := range keys {
		if key == "filename" {
			if e := validateParameterName(d.Parameters[key]); e != nil {
				return true, e
			}
			continue
		}
		if key == "version_sizes" || key == "overwrite_offsets" || key == "truncate_sizes" {
			continue
		}
		n, e := parseParameterSize(d.Parameters[key])
		if e != nil {
			return true, e
		}
		if n > 65<<20+64<<10 {
			return true, fmt.Errorf("%s exceeds 65 MiB + 64 KiB backend limit", key)
		}
		sizes[key] = n
	}
	if d.ID == "data.append_visibility" || d.ID == "data.truncate_append_visibility" || d.ID == "data.truncate_append_continuous_visibility" || d.ID == "data.truncate_visibility" || d.ID == "data.truncate_extend_zero_fill" {
		for key, n := range sizes {
			if n > 16<<20 {
				return true, fmt.Errorf("%s exceeds 16 MiB read limit", key)
			}
		}
	}
	switch d.ID {
	case "data.append_visibility":
		if sizes["initial_size"]+sizes["append_size"] > 16<<20 {
			return true, fmt.Errorf("final size exceeds 16 MiB read limit")
		}
		return true, nil
	case "data.truncate_append_visibility", "data.truncate_append_continuous_visibility":
		if sizes["rewrite_size"] >= sizes["initial_size"] || sizes["rewrite_size"]+sizes["append_size"] >= sizes["initial_size"] {
			return true, fmt.Errorf("rewrite and final size must be smaller than initial size to exercise discarded tail")
		}
		return true, nil
	case "data.truncate_visibility":
		if sizes["truncated_size"] >= sizes["initial_size"] {
			return true, fmt.Errorf("truncated_size must be smaller than initial_size")
		}
		return true, nil
	case "data.truncate_extend_zero_fill":
		if sizes["extended_size"] <= sizes["initial_size"] {
			return true, fmt.Errorf("extended_size must exceed initial_size")
		}
		return true, nil
	case "data.chunk_boundary_partial_overwrite":
		if sizes["overwrite_size"] > 4096 {
			return true, fmt.Errorf("overwrite_size exceeds 4 KiB positioned I/O limit")
		}
		offsets, e := parseDataSizeList(d.Parameters["overwrite_offsets"])
		if e != nil {
			return true, e
		}
		ends, e := parseDataSizeList(d.Parameters["truncate_sizes"])
		if e != nil {
			return true, e
		}
		for _, positions := range [][]int{offsets, ends} {
			if positions[0] >= int(boundary) || positions[1] != int(boundary) || positions[2] <= int(boundary) {
				return true, fmt.Errorf("boundary positions must be below, at, and above 64 MiB")
			}
		}
		if offsets[0]+sizes["overwrite_size"] <= int(boundary) {
			return true, fmt.Errorf("first overwrite must cross 64 MiB boundary")
		}
		for i := range offsets {
			if offsets[i]+sizes["overwrite_size"] >= sizes["initial_size"] || ends[i] >= sizes["initial_size"] {
				return true, fmt.Errorf("overwrite with right guard and truncated sizes must fit initial_size")
			}
		}
		return true, nil
	default:
		versions, e := parseDataSizeList(d.Parameters["version_sizes"])
		if e != nil {
			return true, e
		}
		switch d.ID {
		case "data.close_to_open_shrink_visibility":
			if !(versions[0] > versions[1] && versions[1] > versions[2]) {
				return true, fmt.Errorf("shrink versions must strictly decrease")
			}
		case "data.close_to_open_extend_visibility", "data.close_to_open_append_visibility":
			if !(versions[0] < versions[1] && versions[1] < versions[2]) {
				return true, fmt.Errorf("extend/append versions must strictly increase")
			}
		case "data.close_to_open_chunk_visibility":
			if versions[0] != versions[1] || versions[1] != versions[2] || versions[0] <= int(boundary)+3072 {
				return true, fmt.Errorf("chunk versions must have equal sizes beyond the 64 MiB patch")
			}
		}
		if d.ID == "data.close_to_open_append_visibility" && (versions[1]-versions[0] > 64<<10 || versions[2]-versions[1] > 64<<10) {
			return true, fmt.Errorf("each append must not exceed 64 KiB publication limit")
		}
		return true, nil
	}
}
