package dingofs

import (
	"dingofs-test/internal/configfile"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"slices"
	"testing"
)

func TestDingoArgsAfterMerge(t *testing.T) {
	g := environment.GroupSpec{ClientBinary: "/bin/client", Filesystem: "fs", MDS: []string{"127.0.0.1:1234"}, ClientBaseConfig: "templates/client.conf", Profiles: map[string]environment.ProfileSpec{"none": {CacheStore: "none"}}}
	c := environment.ClientSpec{Profile: "none", Startup: configfile.Startup{Launcher: "dingo", CLI: "/bin/dingo", Mode: "args"}, OverrideFlags: map[string]string{"log_v": "0"}, DummyServerPort: 12500}
	r, err := RenderWithBase(t.Context(), "", executor.RemoteEndpoint{}, g, c, RuntimePaths{"/mount", "/cache", "/log", "/client.conf"}, "v")
	if err != nil {
		t.Fatal(err)
	}
	for _, arg := range []string{"--log_v=0", "--cache_store=none", "--cache_expire_s=259200", "--vfs_dummy_server_port=12500", "--cache_group="} {
		if !slices.Contains(r.Args, arg) {
			t.Fatalf("missing %s from %q", arg, r.Args)
		}
	}
	if r.Binary != "/bin/dingo" || slices.Contains(r.Args, "--conf") {
		t.Fatal(r)
	}
}
