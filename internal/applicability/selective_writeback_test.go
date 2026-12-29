package applicability

import (
	"testing"

	"dingofs-test/internal/environment"
)

func TestSuffixWritebackProfilesDoNotAlias(t *testing.T) {
	off, empty, selected, other := false, "", ".txt:.yaml", ".txt"
	for _, test := range []struct {
		suffix *string
		global bool
		want   string
	}{
		{nil, false, "local-read-cto"},
		{&empty, true, "local-read-writeback"},
		{&selected, false, "local-selective-writeback"},
		{&selected, true, ""},
		{&other, false, ""},
	} {
		p := environment.ProfileSpec{CacheStore: "disk", EnableCache: true, EnableStage: true, FillGroupCache: &off, Writeback: test.global, WritebackSuffix: test.suffix}
		for _, path := range []string{"local-read-cto", "local-selective-writeback", "local-read-writeback"} {
			if cacheReadMatches(path, p, environment.ClientSpec{}) != (path == test.want) {
				t.Errorf("profile %+v, path %s, expected match %s", p, path, test.want)
			}
		}
	}
}
