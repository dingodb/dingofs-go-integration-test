package suiteindex

import (
	"os"
	"path/filepath"
	"strings"
)

// Direct --config aliases use topicPaths and splitPaths. Older names in
// movedSuites are for discovery and offline comparison of saved plans only.
const managedPrefix = "configs/suites/managed/"

const (
	pilotConfig      = managedPrefix + "client/core-matrix.yaml"
	visibilityConfig = "configs/suites/consistency/visibility.yaml"
)

// A split needs the suite as well as the file to identify the destination.
const legacyClientCache = managedPrefix + "client/cache.yaml"

var cacheSplit = map[string]string{
	"integration":        "cache-read-path",
	"cache-refresh":      "cache-refresh",
	"local-remote-cache": "cache-layered-read",
}

func cacheFile(name string) string {
	return topicPaths[managedPrefix+"client/"+name+".yaml"]
}

// A move can split suites from a shared file. Check the pair before the file.
var splitPaths = map[string]string{
	"configs/suites/filesystem/basic-operations.yaml#integration":                 "configs/suites/filesystem/file.yaml",
	"configs/suites/managed/filesystem/basic-operations.yaml#integration":         "configs/suites/filesystem/file.yaml",
	"configs/suites/filesystem/basic-operations.yaml#regression":                  "configs/suites/filesystem/file.yaml",
	"configs/suites/managed/filesystem/basic-operations.yaml#regression":          "configs/suites/filesystem/file.yaml",
	"configs/suites/filesystem/basic-operations.yaml#metadata-p0":                 "configs/suites/filesystem/permission.yaml",
	"configs/suites/managed/filesystem/basic-operations.yaml#metadata-p0":         "configs/suites/filesystem/permission.yaml",
	"configs/suites/filesystem/basic-operations.yaml#namespace-races":             "configs/suites/filesystem/namespace.yaml",
	"configs/suites/managed/filesystem/basic-operations.yaml#namespace-races":     "configs/suites/filesystem/namespace.yaml",
	"configs/suites/filesystem/basic-operations.yaml#namespace-integrity":         "configs/suites/filesystem/namespace.yaml",
	"configs/suites/managed/filesystem/basic-operations.yaml#namespace-integrity": "configs/suites/filesystem/namespace.yaml",
	"configs/suites/filesystem/basic-operations.yaml#namespace-parallel":          "configs/suites/filesystem/namespace.yaml",
	"configs/suites/managed/filesystem/basic-operations.yaml#namespace-parallel":  "configs/suites/filesystem/namespace.yaml",
	"configs/suites/filesystem/basic-operations.yaml#metadata-boundaries":         "configs/suites/filesystem/attribute.yaml",
	"configs/suites/managed/filesystem/basic-operations.yaml#metadata-boundaries": "configs/suites/filesystem/attribute.yaml",

	"configs/suites/managed/cache/integration.yaml#isolated-clients":        "configs/suites/cache/fill-policy.yaml",
	"configs/suites/managed/cache/integration.yaml#peer-cache":              "configs/suites/cache/isolation.yaml",
	"configs/suites/managed/cache/integration.yaml#node-read":               "configs/suites/cache/fill-policy.yaml",
	"configs/suites/managed/cache/integration.yaml#bounded-capacity":        "configs/suites/cache/eviction.yaml",
	"configs/suites/managed/cache/integration.yaml#writeback-recovery":      "configs/suites/recovery/cache-restart.yaml",
	"configs/suites/managed/cache/integration.yaml#fault":                   "configs/suites/cache/fallback.yaml",
	"configs/suites/managed/consistency/consistency.yaml#multi-reader":      "configs/suites/consistency/multi-reader.yaml",
	"configs/suites/managed/consistency/consistency.yaml#close-to-open":     "configs/suites/consistency/close-to-open.yaml",
	"configs/suites/managed/consistency/consistency.yaml#regression":        "configs/suites/consistency/visibility.yaml",
	"configs/suites/managed/consistency/consistency.yaml#cache-smoke":       "configs/suites/consistency/visibility.yaml",
	"configs/suites/managed/consistency/consistency.yaml#cache-consistency": "configs/suites/consistency/visibility.yaml",
	"configs/suites/managed/consistency/consistency.yaml#metadata-cache":    "configs/suites/consistency/metadata.yaml",
	"configs/suites/managed/consistency/consistency.yaml#metadata-single":   "configs/suites/consistency/metadata.yaml",
	"configs/suites/managed/recovery/recovery.yaml#writeback-limited":       "configs/suites/recovery/writeback.yaml",
	"configs/suites/managed/recovery/recovery.yaml#diagnostics":             "configs/suites/recovery/crash-diagnostics.yaml",
	"configs/suites/managed/recovery/recovery.yaml#fault":                   "configs/suites/recovery/client-crash.yaml",
	"configs/suites/managed/management/management.yaml#accounting":          "configs/suites/management/dirstat.yaml",

	"configs/suites/managed/client/consistency.yaml#data-transitions":           "configs/suites/data/concurrent-io.yaml",
	"configs/suites/managed/filesystem/basic-operations.yaml#continuous":        "configs/suites/consistency/concurrent.yaml",
	"configs/suites/managed/filesystem/basic-operations.yaml#tools":             "configs/suites/application/tools.yaml",
	"configs/suites/managed/filesystem/publication.yaml#joint-publication":      "configs/suites/consistency/publication.yaml",
	"configs/suites/managed/distributed-cache/integration.yaml#remote-metadata": "configs/suites/consistency/metadata-isolation.yaml",
}
var topicPaths = map[string]string{
	"configs/suites/recovery/recovery.yaml":                   "configs/suites/recovery/writeback.yaml",
	"configs/suites/recovery/writeback-limited.yaml":          "configs/suites/recovery/writeback.yaml",
	"configs/suites/recovery/writeback-replay.yaml":           "configs/suites/recovery/writeback.yaml",
	"configs/suites/consistency/cache-visibility.yaml":        "configs/suites/consistency/visibility.yaml",
	"configs/suites/consistency/client-visibility.yaml":       "configs/suites/consistency/visibility.yaml",
	"configs/suites/consistency/cache-baseline.yaml":          "configs/suites/consistency/visibility.yaml",
	"configs/suites/consistency/cross-client-visibility.yaml": "configs/suites/consistency/visibility.yaml",
	"configs/suites/consistency/reader-metadata.yaml":         "configs/suites/consistency/metadata.yaml",
	"configs/suites/cache/integration.yaml":                   "configs/suites/cache/fill-policy.yaml",
	"configs/suites/cache/isolated-clients.yaml":              "configs/suites/cache/fill-policy.yaml",
	"configs/suites/cache/node-read.yaml":                     "configs/suites/cache/fill-policy.yaml",
	"configs/suites/cache/cache-read-path.yaml":               "configs/suites/cache/read-path.yaml",
	"configs/suites/cache/cache-refresh.yaml":                 "configs/suites/cache/invalidation.yaml",
	"configs/suites/cache/cache-layered-read.yaml":            "configs/suites/cache/layered.yaml",
	"configs/suites/cache/peer-cache.yaml":                    "configs/suites/cache/isolation.yaml",
	"configs/suites/cache/writeback-recovery.yaml":            "configs/suites/recovery/cache-restart.yaml",
	"configs/suites/cache/session-read.yaml":                  "configs/suites/cache/local-hit.yaml",
	"configs/suites/cache/isolated-paths.yaml":                "configs/suites/cache/member-lifecycle.yaml",
	"configs/suites/consistency/consistency.yaml":             "configs/suites/consistency/namespace.yaml",
	"configs/suites/consistency/three-clients.yaml":           "configs/suites/consistency/convergence.yaml",
	"configs/suites/consistency/continuous.yaml":              "configs/suites/consistency/concurrent.yaml",
	"configs/suites/consistency/joint-publication.yaml":       "configs/suites/consistency/publication.yaml",
	"configs/suites/consistency/session-visibility.yaml":      "configs/suites/consistency/links-and-attributes.yaml",
	"configs/suites/consistency/remote-metadata.yaml":         "configs/suites/consistency/metadata-isolation.yaml",
	"configs/suites/data/client-integrity.yaml":               "configs/suites/data/integrity.yaml",
	"configs/suites/data/file-io.yaml":                        "configs/suites/data/read-write.yaml",
	"configs/suites/data/session-io.yaml":                     "configs/suites/data/overwrite.yaml",
	"configs/suites/data/data-transitions.yaml":               "configs/suites/data/concurrent-io.yaml",
	"configs/suites/recovery/diagnostics.yaml":                "configs/suites/recovery/crash-diagnostics.yaml",

	"configs/suites/attached/filesystem.yaml":                    "configs/suites/filesystem/existing-mounts.yaml",
	"configs/suites/managed/client/cache-read-path.yaml":         "configs/suites/cache/read-path.yaml",
	"configs/suites/managed/client/cache-refresh.yaml":           "configs/suites/cache/invalidation.yaml",
	"configs/suites/managed/client/cache-layered-read.yaml":      "configs/suites/cache/layered.yaml",
	"configs/suites/managed/client/cache-file-io.yaml":           "configs/suites/data/read-write.yaml",
	"configs/suites/managed/client/cross-client-visibility.yaml": "configs/suites/consistency/visibility.yaml",
	"configs/suites/managed/client/consistency.yaml":             "configs/suites/consistency/namespace.yaml",
	"configs/suites/managed/client/recovery.yaml":                "configs/suites/recovery/writeback.yaml",
	"configs/suites/managed/distributed-cache/capacity.yaml":     "configs/suites/cache/capacity.yaml",
	"configs/suites/managed/distributed-cache/integration.yaml":  "configs/suites/cache/fill-policy.yaml",
	"configs/suites/managed/distributed-cache/member.yaml":       "configs/suites/cache/member.yaml",
}

// ResolveSuiteSelection supports old explicit --config invocations. Only redirect
// known checkout-relative paths. Never reinterpret a saved report or run file.
func ResolveSuiteSelection(file, suite string) (string, string) {
	path := filepath.ToSlash(filepath.Clean(file))
	i := strings.LastIndex("/"+path, "/configs/suites/")
	if i < 0 {
		return file, suite
	}
	key := path[i:]
	dest := splitPaths[key+"#"+suite]
	if dest == "" {
		if _, err := os.Lstat(file); !os.IsNotExist(err) {
			return file, suite
		}
		dest = topicPaths[key]
		switch {
		case key == pilotConfig && (suite == "core-matrix" || suite == ""):
			dest = visibilityConfig
			if suite != "" {
				suite = "cross-client-visibility"
			}
		case key == legacyClientCache && cacheSplit[suite] != "":
			suite = cacheSplit[suite]
			dest = cacheFile(suite)
		}
		if rest, ok := strings.CutPrefix(key, managedPrefix); ok && dest == "" && !strings.HasPrefix(rest, ".") {
			dest = "configs/suites/" + rest
		}
	}
	// The former client and distributed-cache files were first split by
	// Suite, then consolidated by topic. Resolve the historical pair first.
	switch key {
	case managedPrefix + "client/consistency.yaml":
		if next := splitPaths[managedPrefix+"consistency/consistency.yaml#"+suite]; next != "" {
			dest = next
		}
	case managedPrefix + "distributed-cache/integration.yaml":
		if next := splitPaths[managedPrefix+"cache/integration.yaml#"+suite]; next != "" {
			dest = next
		}
	case managedPrefix + "client/recovery.yaml":
		if next := splitPaths[managedPrefix+"recovery/recovery.yaml#"+suite]; next != "" {
			dest = next
		}
	}
	if next := topicPaths[dest]; next != "" {
		dest = next
	}
	if next := splitPaths[managedPrefix+strings.TrimPrefix(dest, "configs/suites/")+"#"+suite]; next != "" {
		dest = next
	}
	if dest != "" {
		candidate := filepath.FromSlash(path[:i] + dest)
		if _, err := os.Stat(candidate); err == nil {
			if suite == "" {
				switch key {
				case pilotConfig, managedPrefix + "client/cross-client-visibility.yaml", "configs/suites/consistency/cross-client-visibility.yaml":
					suite = "cross-client-visibility"
				case "configs/suites/consistency/cache-baseline.yaml", "configs/suites/cache/isolated-clients.yaml", "configs/suites/cache/node-read.yaml", "configs/suites/recovery/writeback-limited.yaml":
					suite = strings.TrimSuffix(filepath.Base(key), ".yaml")
				case "configs/suites/consistency/reader-metadata.yaml":
					suite = "diagnostics"
				case "configs/suites/recovery/writeback-replay.yaml":
					suite = "recovery"
				}
			}
			return candidate, suite
		}
	}
	return file, suite
}

func (s source) moveKey() (string, string) {
	file := s.config
	if file == pilotConfig || (file == visibilityConfig || topicPaths[file] == visibilityConfig) && s.suite == "cross-client-visibility" {
		return file, visibilityConfig
	}
	if dest, ok := movedSuites[file]; ok {
		file = dest
	} else if dest, ok := movedMatrixPlans[file]; ok {
		file = dest
	}
	if name := cacheSplit[s.suite]; file == legacyClientCache && name != "" {
		return s.config + "#" + s.suite, cacheFile(name) + "#" + name
	}
	if dest := splitPaths[file+"#"+s.suite]; dest != "" {
		return s.config + "#" + s.suite, dest + "#" + s.suite
	}
	if dest := topicPaths[file]; dest != "" {
		file = dest
	} else if rest, ok := strings.CutPrefix(file, managedPrefix); ok && strings.Contains(rest, "/") {
		file = "configs/suites/" + rest
	}
	if next := topicPaths[file]; next != "" {
		file = next
	}
	for _, dest := range splitPaths {
		if file == dest {
			return s.config + "#" + s.suite, file + "#" + s.suite
		}
	}
	for _, name := range cacheSplit {
		if file == cacheFile(name) && s.suite == name {
			return s.config + "#" + name, file + "#" + name
		}
	}
	return s.config, file
}

var movedSuites = map[string]string{
	pilotConfig:                                  visibilityConfig,
	managedPrefix + "filesystem.yaml":            managedPrefix + "filesystem/basic-operations.yaml",
	managedPrefix + "filesystem/semantics.yaml":  managedPrefix + "filesystem/basic-operations.yaml",
	managedPrefix + "filesystem-management.yaml": managedPrefix + "filesystem/management.yaml",
	managedPrefix + "client-cache.yaml":          legacyClientCache,
	managedPrefix + "consistency.yaml":           managedPrefix + "client/consistency.yaml",
	managedPrefix + "recovery.yaml":              managedPrefix + "client/recovery.yaml",
	managedPrefix + "cache-integration.yaml":     managedPrefix + "distributed-cache/integration.yaml",
	managedPrefix + "cache-member.yaml":          managedPrefix + "distributed-cache/member.yaml",
	managedPrefix + "cache-capacity.yaml":        managedPrefix + "distributed-cache/capacity.yaml",
}

// These moves apply only to saved plans. Keep standalone snapshots distinct
// from the dynamic Run that may have the same basename and selected tasks.
const previousCache = "configs/experiments/cache-coverage/"

var movedMatrixPlans = map[string]string{
	"configs/runs/client-supplement.yaml": "configs/runs/client/supplement.yaml",
	previousCache + "runs/all.yaml":       "configs/runs/cache/all.yaml",
	previousCache + "runs/daily.yaml":     "configs/runs/cache/daily.yaml",
	previousCache + "runs/full.yaml":      "configs/runs/cache/full.yaml",
	previousCache + "runs/pr.yaml":        "configs/runs/cache/pr.yaml",
	previousCache + "runs/release.yaml":   "configs/runs/cache/release.yaml",
	previousCache + "all.yaml":            "configs/matrices/snapshots/all.yaml",
	previousCache + "daily.yaml":          "configs/matrices/snapshots/daily.yaml",
	previousCache + "full-release.yaml":   "configs/matrices/snapshots/full-release.yaml",
	previousCache + "pr.yaml":             "configs/matrices/snapshots/pr.yaml",
}

// Multiple historical paths can refer to the same current file. Pair only
// when each report uses one spelling for that file.
func configMoves(before, after plan) map[string]string {
	paths := func(p plan) map[string]string {
		files := map[string]string{}
		for _, t := range p.tasks {
			for _, s := range t.sources {
				from, current := s.moveKey()
				if prev, ok := files[current]; ok && prev != from {
					files[current] = "" // Ambiguous, keep the original selections distinct.
				} else {
					files[current] = from
				}
			}
		}
		return files
	}
	a, b := paths(before), paths(after)
	moves := map[string]string{}
	for current, from := range a {
		if to := b[current]; from != "" && to != "" && from != to {
			moves[from] = to
		}
	}
	return moves
}

// This move renamed the suite as well as its file. Translate only the known
// source pair and its generated group prefix, preserving the session suffix.
func (s source) moved(moves map[string]string, group string) (source, string) {
	if label, ok := moves[s.config+"#"+s.suite]; ok {
		file, name, _ := strings.Cut(label, "#")
		if suffix, ok := strings.CutPrefix(group, s.suite+"--"); ok {
			group = name + "--" + suffix
		}
		s.config, s.suite = file, name
		return s, group
	}
	dest, ok := moves[s.config]
	if !ok {
		return s, group
	}
	old, newName := "", ""
	switch {
	case s.config == pilotConfig && dest == visibilityConfig:
		old, newName = "core-matrix", "cross-client-visibility"
	case s.config == visibilityConfig && dest == pilotConfig:
		old, newName = "cross-client-visibility", "core-matrix"
	}
	s.config = dest
	if old != "" && s.suite == old {
		s.suite = newName
		if suffix, ok := strings.CutPrefix(group, old+"--"); ok {
			group = newName + "--" + suffix
		}
	}
	return s, group
}
