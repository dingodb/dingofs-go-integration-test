package configfile

import (
	"strings"
	"testing"
)

func TestCommandOutputPolicy(t *testing.T) {
	for _, input := range []string{"-----BEGIN PRIVATE KEY-----\nsecretbody", "abc\x00xyz"} {
		summary, body := RedactCommandOutput(input)
		if body != "" || strings.Contains(summary, input) {
			t.Fatal("unsafe attachment")
		}
	}
	summary, body := RedactCommandOutput(strings.Repeat("log\n", 18000) + "password=secretbody")
	if len(body) > 64<<10 || !strings.Contains(summary, "截断") || strings.Contains(body, "secretbody") {
		t.Fatal("bad output bound")
	}
	summary, body = RedactCommandOutput("password=secretbody\nmessage")
	if body != "" || strings.Contains(summary, "secretbody") || !strings.Contains(summary, "message") {
		t.Fatal("bad summary")
	}
}
