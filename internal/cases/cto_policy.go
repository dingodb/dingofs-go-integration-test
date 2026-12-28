package cases

import (
	"context"
	"fmt"
	"slices"
	"time"
)

// Checkpoint names are part of the handler contract. In particular a draft
// cannot defer the initial read or silently drop a version from the matrix.
func validateCTOPublication(d CaseDefinition) error {
	p := d.Publication
	if CaseContract(d.ID) != CloseToOpen && publicationKind(d) == "" {
		if p != nil {
			return fmt.Errorf("publication is limited to close-to-open cases")
		}
		return nil
	}
	if p == nil {
		return fmt.Errorf("missing publication declaration")
	}
	var phases []string
	switch d.ID {
	case "data.close_to_open_visibility":
	case "data.overwrite_reopen_visibility":
		phases = []string{"held-rewrite"}
	default:
		phases = []string{"v2", "v3"}
	}
	if !slices.Equal(p.Updates, phases) {
		return fmt.Errorf("publication.updates must be %v", phases)
	}
	if (len(p.CacheLayers) == 0) != (len(phases) == 0) {
		return fmt.Errorf("publication.cache_layers required for updates only")
	}
	for i, layer := range p.CacheLayers {
		if PublicationFlag(layer) == "" || slices.Contains(p.CacheLayers[:i], layer) {
			return fmt.Errorf("invalid or repeated publication layer %q", layer)
		}
	}
	return nil
}

func PublicationFlag(layer string) string {
	switch layer {
	case "inode":
		return InodeTTLFlag
	case "dentry":
		return DentryTTLFlag
	case "chunk":
		return ChunkTTLFlag
	}
	return ""
}

// Schedule the single open separately from validation. The original boolean
// content assertion must never turn into a duration check or retry loop.
func (c *CaseContext) waitForUpdate(ctx context.Context, phase string, published time.Time) error {
	p := c.CTOPolicy
	if p == nil || p.WindowS == 0 || !slices.Contains(p.Updates, phase) {
		return nil
	}
	return waitFinalBoundary(ctx, published, time.Duration(p.WindowS)*time.Second)
}
