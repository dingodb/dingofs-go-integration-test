package report

import (
	"strings"
	"testing"
)

func TestMountPairHTML(t *testing.T) {
	p := &MountPair{Writer: MountEndpoint{Host: "node40", Mount: "/mnt/<test>"}, Reader: MountEndpoint{Host: "node41", Mount: "/mnt/dingofs"}}
	html, err := RenderHTML(Report{MountPair: p})
	if err != nil || !strings.Contains(string(html), "跨机双客户端 · 写端 node40 /mnt/&lt;test&gt; → 读端 node41 /mnt/dingofs") {
		t.Fatal("missing escaped mount pair", err)
	}
	p.Reader.Host = "node40"
	if !strings.Contains(p.Summary(), "单机双客户端") {
		t.Fatal(p.Summary())
	}
}
