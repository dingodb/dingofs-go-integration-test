package environment

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

func Signature(g GroupSpec, version string) string {
	// Explicit groups are never merged; this signature records configuration identity.
	g.ID = ""
	g.RunID = ""
	g.SessionID = ""
	g.OutputDir = ""
	g.Cases = nil
	b, _ := json.Marshal(struct {
		Group   GroupSpec
		Version string
	}{g, version})
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
