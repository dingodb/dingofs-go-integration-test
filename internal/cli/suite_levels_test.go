package cli

import (
	"testing"
)

// Retired one-case and one-profile suites must still be selectable with the
// CLI. Pin the selected count and the process-fault boundary independently.
func TestSuiteLevelEntryPoints(t *testing.T) {
	const normal = "../../configs/environments/40-dingostore.yaml"
	const fault = "../../examples/joint-cache/environment.yaml"
	const attached = "../../configs/environments/16-tikv.yaml"
	const managed = "../../configs/environments/16-tikv.yaml"
	for _, tc := range []struct {
		file, env, suite, filter, value string
		tasks, faults                   int
	}{
		{"managed/client/cache", normal, "local-remote-cache", "", "", 1, 0},
		{"managed/client/recovery", normal, "integration", "", "", 3, 0},
		{"managed/client/recovery", fault, "fault", "--case", "data.fsync_crash_recovery", 4, 1},
		{"managed/client/recovery", fault, "fault", "--case", "data.fdatasync_open_crash_recovery", 1, 1},
		{"managed/client/consistency", normal, "close-to-open", "--case", "data.overwrite_reopen_visibility", 4, 0},
		{"managed/client/consistency", normal, "metadata-cache", "--case", "data.two_writer_truncate_append", 7, 0},
		{"managed/client/consistency", normal, "metadata-cache", "--case", "meta.remote_metadata_matrix", 6, 0},
		{"managed/filesystem/basic-operations", normal, "tools", "--tag", "rsync", 2, 0},
		{"managed/filesystem/basic-operations", normal, "tools", "--tag", "tar", 1, 0},
		{"attached/filesystem", attached, "integration", "--environment-profile", "single-client", 6, 0},
		{"attached/filesystem", attached, "integration", "--environment-profile", "cross-client", 52, 0},
		{"managed/cluster-specific/16-tikv", managed, "integration", "--environment-profile", "cache-members", 8, 4},
		{"managed/cluster-specific/16-tikv", managed, "integration", "--environment-profile", "three-clients", 3, 0},
	} {
		t.Run(tc.file+"/"+tc.suite+"/"+tc.value, func(t *testing.T) {
			args := []string{"plan", "--dry-run", "--config", "../../configs/suites/" + tc.file + ".yaml", "--environment", tc.env, "--suite", tc.suite}
			if tc.filter != "" {
				args = append(args, tc.filter, tc.value)
			} else {
				args = append(args, "--strict-coverage")
			}
			p, _ := testSelection(t, 0, args...)
			if p.DryRun.SelectedTasks != tc.tasks || len(p.ProcessFaultCases) != tc.faults {
				t.Errorf("got %d tasks and %d fault cases, want %d and %d", p.DryRun.SelectedTasks, len(p.ProcessFaultCases), tc.tasks, tc.faults)
			}
			scope := "suite-filter"
			if tc.filter == "--case" {
				scope = "suite-case"
			}
			if tc.filter != "" && (p.SuiteFilters == nil || p.SelectionScope != scope) {
				t.Error("partial selection reported as complete")
			}
		})
	}
}
