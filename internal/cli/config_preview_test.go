package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestConfigPreviewCommands(t *testing.T) {
	t.Chdir("../..")
	for _, tc := range []struct{ args, want string }{
		{"show --target 40-dingofs-DingoStore --profile no-cache --host node41", "profile.no-cache"},
		{"diff --left 16-tikv --right 40-dingofs-DingoStore --component client", "cache_size_mb"},
		{"show --target 40-dingofs-DingoStore --component remote-cache --pool members --node slot1", "51231"},
	} {
		var out, log bytes.Buffer
		if code := configPreview(strings.Fields(tc.args), &out, &log); code != 0 || !strings.Contains(out.String(), tc.want) || strings.Contains(out.String(), "password") {
			t.Fatalf("%s: %d %s", tc.args, code, log.String())
		}
	}
}
