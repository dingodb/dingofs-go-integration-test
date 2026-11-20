package runner

import (
	"dingofs-test/internal/environment"
	"dingofs-test/internal/report"
	"fmt"
)

func jointBinding(expected string, r environment.Resource) (report.CacheBindingEvidence, error) {
	e := report.CacheBindingEvidence{ExpectedGroup: expected, RenderedGroup: r.CacheGroup, MountID: r.MountID, HostID: r.HostID}
	if expected == "" || expected != r.CacheGroup {
		return e, fmt.Errorf("rendered client cache group differs from owned cache group")
	}
	return e, nil
}
