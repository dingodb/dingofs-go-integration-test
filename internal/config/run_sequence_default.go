package config

import "os"

// SequenceHasDefault distinguishes portable v2 runs from pinned batch lists.
func SequenceHasDefault(path string) (bool, error) {
	file, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer file.Close()
	var doc runSequenceDocument
	if _, err := decodeDocument(file, &doc); err != nil {
		return false, err
	}
	return doc.DefaultEnvironment != "", nil
}
