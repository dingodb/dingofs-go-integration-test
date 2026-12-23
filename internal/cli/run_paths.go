package cli

import (
	"os"
	"path/filepath"
)

// Only redirect missing files in a configs/runs directory. An archived
// manifest or an explicit file supplied by the caller takes precedence.
var legacyRunPaths = map[string]string{
	"cluster/40-dingofs-DingoStore/process-fault.yaml": "fault/worker-process-fault.yaml",
	"cluster/40-dingofs-DingoStore/diagnostics.yaml":   "fault/diagnostics.yaml",
	"cluster/40-dingofs-DingoStore/capacity.yaml":      "cache/capacity.yaml",
	"dev/full.yaml":                    "selftest/full.yaml",
	"dev/quick.yaml":                   "selftest/quick.yaml",
	"dev/recovery.yaml":                "selftest/recovery.yaml",
	"dev/smoke-cache-consistency.yaml": "selftest/smoke-cache-consistency.yaml",
	"dev/smoke-distributed-cache.yaml": "selftest/smoke-distributed-cache.yaml",
	"dev/smoke.yaml":                   "selftest/smoke.yaml",
	"dev/standard.yaml":                "selftest/standard.yaml",

	"cluster/16-TiKV/regression.yaml":                    "client/integration.yaml",
	"client-baseline.yaml":                               "client/baseline.yaml",
	"client-supplement.yaml":                             "client/supplement.yaml",
	"cache-consistency.yaml":                             "cache/consistency.yaml",
	"cache-observation-regression.yaml":                  "cache/observation.yaml",
	"process-fault.yaml":                                 "fault/process-fault.yaml",
	"16-tikv-regression.yaml":                            "client/integration.yaml",
	"cluster40-capacity.yaml":                            "cache/capacity.yaml",
	"cluster40-diagnostics.yaml":                         "fault/diagnostics.yaml",
	"cluster40-process-fault.yaml":                       "fault/worker-process-fault.yaml",
	"dedicated/process-fault.yaml":                       "fault/process-fault.yaml",
	"dedicated/16-TiKV/regression.yaml":                  "client/integration.yaml",
	"dedicated/40-dingofs-DingoStore/capacity.yaml":      "cache/capacity.yaml",
	"dedicated/40-dingofs-DingoStore/diagnostics.yaml":   "fault/diagnostics.yaml",
	"dedicated/40-dingofs-DingoStore/process-fault.yaml": "fault/worker-process-fault.yaml",
}

func resolveRunPath(file string) string {
	dir := filepath.Dir(file)
	for filepath.Base(dir) != "runs" || filepath.Base(filepath.Dir(dir)) != "configs" {
		parent := filepath.Dir(dir)
		if parent == dir {
			return file
		}
		dir = parent
	}
	rel, err := filepath.Rel(dir, file)
	if err != nil {
		return file
	}
	dest, ok := legacyRunPaths[filepath.ToSlash(rel)]
	if !ok {
		return file
	}
	if _, err := os.Lstat(file); !os.IsNotExist(err) {
		return file
	}
	next := filepath.Join(dir, dest)
	if st, err := os.Stat(next); err == nil && st.Mode().IsRegular() {
		return next
	}
	return file
}
