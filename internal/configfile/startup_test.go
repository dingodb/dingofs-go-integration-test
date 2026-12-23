package configfile

import (
	"slices"
	"strings"
	"testing"
)

func TestStartupCommand(t *testing.T) {
	cli := Startup{Launcher: "dingo", CLI: "/opt/dingo"}
	tail := []string{"mds://host:123/fs", "/path with spaces"}
	flags := map[string]string{"enable_cache": "false", "log_v": "0", "cache_group": "", "daemonize": "false", "cache_dir": "/a b=c,d"}
	for _, test := range []struct {
		mode string
		want []string
	}{
		{"conf", []string{"--conf", "/a b.conf", "--daemonize=false"}},
		{"mixed", []string{"--conf", "/a b.conf", "--daemonize=false", "--log_v=2"}},
		{"args", []string{"--cache_dir=/a b=c,d", "--cache_group=", "--daemonize=false", "--enable_cache=false", "--log_v=0"}},
	} {
		s, err := cli.Resolve(Startup{Mode: test.mode})
		if err != nil {
			t.Fatal(err)
		}
		client, e := s.Command(true, "/a b.conf", flags, tail)
		if e != nil || !slices.Equal(client, append([]string{"fs", "mount", tail[0], tail[1]}, test.want...)) {
			t.Fatalf("%q %v", client, e)
		}
		cache, e := s.Command(false, "/a b.conf", flags, nil)
		if e != nil || !slices.Equal(cache, append([]string{"cache", "start"}, test.want...)) {
			t.Fatalf("%q %v", cache, e)
		}
		s.Launcher = "binary"
		direct, e := s.Command(true, "/a b.conf", flags, tail)
		if e != nil || !slices.Equal(direct, append(test.want, tail...)) {
			t.Fatalf("%q %v", direct, e)
		}
	}
}

func TestStartupRejectsUnsafeInputs(t *testing.T) {
	for _, s := range []Startup{{Launcher: "dingo"}, {Launcher: "dingo", CLI: "../dingo"}, {Launcher: "other"}, {Mode: "typo"}, {Daemonize: true}} {
		if _, err := s.Resolve(Startup{}); err == nil {
			t.Fatal(s)
		}
	}
	s := Startup{Mode: "args"}
	for _, k := range []string{"secret_key", "flagfile", "conf", "password", "unknown", "tryfromenv"} {
		_, err := s.Command(false, "", map[string]string{"daemonize": "false", k: "sensitive"}, nil)
		if err == nil || strings.Contains(err.Error(), "sensitive") {
			t.Fatal(k, err)
		}
	}
	if _, err := s.Resolve(Startup{CLI: "/bad"}); err == nil {
		t.Fatal("suite supplied executable")
	}
}
