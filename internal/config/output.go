package config

// DefaultOutputDir is relative to the working directory. Explicit paths are
// already RunID parents, including CI workspace paths, and must stay unchanged.
const DefaultOutputDir = "output/runs"

func outputDir(path string) string {
	if path == "" {
		return DefaultOutputDir
	}
	return path
}
