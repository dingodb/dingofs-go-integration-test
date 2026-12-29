package cachegroup

import (
	"testing"
	"time"

	"dingofs-test/internal/cachepath"
)

func TestExpiryRequiresMatchingLeasedMember(t *testing.T) {
	for _, kind := range []string{"valid", "wrong-case", "extra-member", "stopped", "changed-process", "wrong-port", "missing-evidence"} {
		t.Run(kind, func(t *testing.T) {
			r := NodeResource{SessionID: "session", MemberID: "member", GroupName: "group", Role: "member1", Running: true, StartToken: "token", Node: Node{ListenPort: 12345}}
			n := &observationNode{resource: r}
			n.resource.Expiry = &cachepath.CacheClearEvidence{Port: 12345}
			s := &Session{options: SessionOptions{Timeout: time.Second, CaseID: "cache.joint_remote_expire_refill"}, evidence: SessionEvidence{Resources: []NodeResource{r}}, nodes: map[string]nodeConnection{"member1": n}}
			switch kind {
			case "wrong-case":
				s.options.CaseID = "cache.joint_remote_fill_write_read"
			case "extra-member":
				s.evidence.Resources = append(s.evidence.Resources, NodeResource{Role: "member2"})
			case "stopped":
				s.evidence.Resources[0].Running = false
			case "changed-process":
				n.resource.StartToken = "new"
			case "wrong-port":
				n.resource.Expiry.Port++
			case "missing-evidence":
				n.resource.Expiry = nil
			}
			if _, err := s.ExpireCache(t.Context()); (err == nil) != (kind == "valid") {
				t.Fatalf("err=%v", err)
			}
		})
	}
}
