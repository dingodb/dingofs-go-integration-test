package runner

import (
	"dingofs-test/internal/environment"
	"testing"
)

func TestJointBindingRequiresRenderedGroup(t *testing.T) {
	for _, actual := range []string{"", "other", "owned"} {
		e, err := jointBinding("owned", environment.Resource{CacheGroup: actual, MountID: 12, HostID: "host"})
		if (err == nil) != (actual == "owned") {
			t.Fatalf("actual=%q evidence=%+v err=%v", actual, e, err)
		}
	}
}
