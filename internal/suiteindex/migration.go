package suiteindex

// The old names remain valid for discovery and comparing saved plans. They
// never redirect execution, change the release digest or rewrite a report.
const managedPrefix = "configs/suites/managed/"

var movedSuites = map[string]string{
	managedPrefix + "filesystem.yaml":            managedPrefix + "filesystem/basic-operations.yaml",
	managedPrefix + "filesystem/semantics.yaml":  managedPrefix + "filesystem/basic-operations.yaml",
	managedPrefix + "filesystem-management.yaml": managedPrefix + "filesystem/management.yaml",
	managedPrefix + "client-cache.yaml":          managedPrefix + "client/cache.yaml",
	managedPrefix + "consistency.yaml":           managedPrefix + "client/consistency.yaml",
	managedPrefix + "recovery.yaml":              managedPrefix + "client/recovery.yaml",
	managedPrefix + "cache-integration.yaml":     managedPrefix + "distributed-cache/integration.yaml",
	managedPrefix + "cache-member.yaml":          managedPrefix + "distributed-cache/member.yaml",
	managedPrefix + "cache-capacity.yaml":        managedPrefix + "distributed-cache/capacity.yaml",
	managedPrefix + "16-tikv.yaml":               managedPrefix + "cluster-specific/16-tikv.yaml",
}

// Multiple historical paths can refer to the same current file. Pair only
// when each report uses one spelling for that file.
func configMoves(before, after plan) map[string]string {
	paths := func(p plan) map[string]string {
		files := map[string]string{}
		for _, t := range p.tasks {
			for _, s := range t.sources {
				current := s.config
				if dest, ok := movedSuites[current]; ok {
					current = dest
				}
				if prev, ok := files[current]; ok && prev != s.config {
					files[current] = "" // Ambiguous, keep the original selections distinct.
				} else {
					files[current] = s.config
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
