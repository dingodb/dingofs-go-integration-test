package control

import "testing"

func TestNativeDirStatRejectsIncompleteOrMismatchedOutput(t *testing.T) {
	for _, raw := range []string{
		`{"error":{"code":0},"result":{}}`,
		`{"error":{"code":0},"result":{"path":"/other","type":"directory","files":"1","dirs":"2","length":"3"}}`,
		`{"error":{"code":0},"result":{"path":"/scope","type":"directory","files":"-1","dirs":"2","length":"3"}}`,
		`{"error":{"code":0},"result":{"path":"/scope","type":"directory","files":"9223372036854775807","dirs":"2","length":"3"}}`,
	} {
		if _, err := parseDirStat([]byte(raw), "fs", "scope", "/scope"); err == nil {
			t.Fatalf("accepted %s", raw)
		}
	}
}
