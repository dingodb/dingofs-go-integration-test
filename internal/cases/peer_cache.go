package cases

import (
	"context"
	"fmt"
	"path"
	"time"

	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
)

// All reads use the observing mount's own counters. The same client may
// publish one generation and observe the next.
type peerCacheStep struct {
	key, dir string
	peer     bool                 // client2
	phase    cachepath.JointPhase // empty for publication
}

// A quiet sample immediately after a remote hit can precede asynchronous
// disk fill. Poll counters only and issue exactly one measured warm read.
// The fill counter is a readiness hint, not the verdict. If it stays flat,
// the warm read must still prove a local hit or fail its path assertion.
func waitPeerDiskFill(ctx context.Context, c *CaseContext, first cachepath.JointSnapshot, size uint64) error {
	deadline := time.Now().Add(15 * time.Second)
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		current, e := jointSnapshot(ctx, c)
		if e != nil {
			return e
		}
		if current.Read.Epoch != first.Read.Epoch || current.Write.Version != first.Write.Version || current.Write.CacheBytes < first.Write.CacheBytes {
			return &InconclusiveError{Reason: "client changed or cache counter reset before local reread"}
		}
		remaining := time.Until(deadline)
		if current.Write.CacheBytes-first.Write.CacheBytes >= size || remaining <= 0 {
			return nil
		}
		if e = jointPause(ctx, min(remaining, 100*time.Millisecond)); e != nil {
			return e
		}
	}
}

func registerPeerCache(id, profile string, sequence []peerCacheStep) {
	var steps []workflowStep
	for _, s := range sequence {
		checks := []string{s.key + "/written"}
		if s.phase != "" {
			checks = []string{s.key + "/content", s.key + "/path"}
		}
		steps = append(steps, workflowStep{Operation: s.key, Checks: checks})
	}
	p := invalidationPlan{profile: profile}
	register := p.registration
	if id == "cache.layered_peer_handoff" || id == "cache.remote_peer_handoff" {
		register = func(h Handler, _ ...string) Registration {
			return withCrossClientAccess(p.registration(h), CrossClientWrite)
		}
	}
	run := func(_ context.Context, c *CaseContext, begin workflowBegin) error {
		if c.JointPhases == nil {
			return fmt.Errorf("missing cache path recorder")
		}
		mode := cachepath.JointFillCTO
		switch profile {
		case "layered-fill-cto":
			mode = cachepath.JointLayeredCTO
		}
		contents := map[string][]byte{}
		size := c.paramSize("version_size", 65536)
		for i, s := range sequence {
			ctx, e := begin(s.key)
			if e != nil {
				return e
			}
			name := path.Join(s.dir, c.paramString("filename", "payload"))
			data := contents[name]
			if s.phase != "" {
				observer := c.Cache
				if !s.peer {
					observer, _ = c.Client.(CacheClient)
				}
				if observer == nil || data == nil {
					return fmt.Errorf("%s missing observer or baseline for %s", s.key, name)
				}
				view := &CaseContext{Cache: observer, CacheQuietPeriod: c.CacheQuietPeriod, JointPhases: c.JointPhases, Checks: c.Checks}
				// A previous remote read may still be filling the local disk.
				if s.phase.IsLayeredRemote() && i > 0 && sequence[i-1].phase.IsLayeredRemote() {
					if _, err := waitRefreshQuiet(ctx, view); err != nil {
						return err
					}
				}
				if id == "cache.layered_peer_handoff" && (s.phase == cachepath.JointLocalRead || s.phase == cachepath.JointPatchedRead) {
					phases := *c.JointPhases
					if len(phases) == 0 || !phases[len(phases)-1].Phase.IsLayeredRemote() {
						return fmt.Errorf("missing preceding remote read for %s", s.key)
					}
					size := uint64(len(data))
					if s.phase == cachepath.JointPatchedRead {
						size = 4096
					}
					if e = waitPeerDiskFill(ctx, view, phases[len(phases)-1].Before, size); e != nil {
						return e
					}
				}
				e = p.measure(ctx, view, s.key+"/path", name, mode, s.phase, data, func() error { return checkDirectPayload(ctx, view, name, data, s.key+"/content") })
				if e != nil {
					return e
				}
				continue
			}
			if data == nil && s.dir != "" {
				mkdir, ok := c.Client.(interface {
					Mkdir(context.Context, string) (executor.OpResult, error)
				})
				if !ok {
					return fmt.Errorf("missing directory creator")
				}
				op, err := mkdir.Mkdir(ctx, s.dir)
				if err = operation("mkdir "+s.dir, op, err); err != nil {
					return err
				}
			}
			length := size
			if s.peer {
				length = 4096
			}
			payload, e := check.Payload(c.Seed, name, uint64(i+1), 0, length)
			if e != nil {
				return e
			}
			var op executor.OpResult
			if s.peer {
				w, ok := c.Reader.(sharedPositionedWriter)
				if !ok || len(data) < length {
					return fmt.Errorf("missing shared writer or prior version")
				}
				op, e = w.WriteSharedAtSync(ctx, name, 0, payload)
				copy(data, payload)
			} else {
				op, e = c.Client.WriteFile(ctx, name, payload)
				contents[name] = payload
			}
			if e = operation("publish "+name, op, e); e != nil {
				return e
			}
			if e = c.Checks.Length(s.key+"/written", int64(length), op.Bytes); e != nil {
				return e
			}
			if e = finalConsistencyBarrier(ctx, c, s.key); e != nil {
				return e
			}
		}
		return nil
	}
	registerConsistencyCase(id, run, register, []string{"multi-client", "cache-refresh", "path-evidence", "remote-cache"}, steps)
}

func init() {
	const hit = cachepath.JointHitRead
	registerLazyPeer("cache.remote_lazy_reuse", false)
	registerLazyPeer("cache.remote_node_reuse", true)
	registerLazyPeer("cache.remote_group_isolation", true)
	registerPeerCache("cache.layered_peer_handoff", "layered-fill-cto", []peerCacheStep{
		{key: "a-initial"}, {key: "b-before", peer: true, phase: cachepath.JointLayeredRead}, {key: "b-before-warm", peer: true, phase: cachepath.JointLocalRead},
		{key: "b-patch", peer: true}, {key: "a-after", phase: cachepath.JointLayeredPatchRead}, {key: "a-after-warm", phase: cachepath.JointPatchedRead},
		{key: "a-rewrite"}, {key: "b-final", peer: true, phase: cachepath.JointLayeredRead}, {key: "b-final-warm", peer: true, phase: cachepath.JointLocalRead},
	})
	registerPeerCache("cache.remote_peer_handoff", "remote-fill-cto", []peerCacheStep{
		{key: "a-initial"}, {key: "b-before", peer: true, phase: hit}, {key: "b-patch", peer: true}, {key: "a-after", phase: hit}, {key: "a-rewrite"}, {key: "b-final", peer: true, phase: hit},
	})
	for _, p := range []struct {
		id, profile string
		cold, warm  cachepath.JointPhase
	}{
		{"cache.remote_path_isolation", "remote-fill-cto", hit, hit},
		{"cache.layered_path_isolation", "layered-fill-cto", cachepath.JointLayeredRead, cachepath.JointLocalRead},
	} {
		registerPeerCache(p.id, p.profile, []peerCacheStep{
			{key: "left-create", dir: "left"}, {key: "right-create", dir: "right"},
			{"left-first", "left", true, p.cold}, {"right-first", "right", true, p.cold},
			{key: "left-rewrite", dir: "left"},
			{"right-unchanged", "right", true, p.warm}, {"left-updated", "left", true, p.cold}, {"left-repeat", "left", true, p.warm},
		})
	}
}

// A successful remote Get counts as a hit at the client even when the
// member fetched the block from the backend. Only an owned member can
// establish the cold-to-warm transition independently of client counters.
func registerLazyPeer(id string, node bool) {
	steps := []workflowStep{
		{Operation: "写入并验证未主动填充", Checks: []string{"written", "write-path"}},
		{Operation: "核验冷读未命中和节点回源", Checks: []string{"cold-content", "cold-path", "cold-node"}},
		{Operation: "核验热读命中和节点零回源", Checks: []string{"warm-content", "warm-path", "warm-node"}},
	}
	split := id == "cache.remote_group_isolation"
	mode := cachepath.JointLazyCTO
	if split {
		mode = cachepath.JointFillCTO
		steps[0] = workflowStep{Operation: "验证共享组填充和预读", Checks: []string{"written", "write-path", "a-content", "a-path"}}
	}
	if !node {
		steps[1] = workflowStep{Operation: "B 首次远端读取", Checks: []string{"cold-content", "cold-path"}}
		steps[2] = workflowStep{Operation: "A 跨端远端读取", Checks: []string{"warm-content", "warm-path"}}
	}
	register := func(h Handler, _ ...string) Registration {
		r := pairRegistration(h, "cache.observe")
		if node {
			r = withCacheMembers(pairRegistration(h, "cache.observe", "cache.member.observe", "cache.member.control"), "member1")
		}
		if split {
			return withRoleCache(withRoleCache(r, "client1", "remote-fill-cto"), "client2", "remote-no-fill-cto")
		}
		return sharedRemoteRegistration(r, "remote-no-fill-cto")
	}
	run := func(_ context.Context, c *CaseContext, begin workflowBegin) error {
		a, ok := c.Client.(CacheClient)
		if !ok || c.Cache == nil || c.JointPhases == nil {
			return fmt.Errorf("two cache observers required")
		}
		writer := &CaseContext{Cache: a, CacheQuietPeriod: c.CacheQuietPeriod, JointPhases: c.JointPhases, Checks: c.Checks}
		ctx, e := begin(steps[0].Operation)
		if e != nil {
			return e
		}
		name := c.paramString("filename", "payload")
		data, e := check.Payload(c.Seed, name, 1, 0, c.paramSize("version_size", 65536))
		if e != nil {
			return e
		}
		p := invalidationPlan{}
		e = p.measure(ctx, writer, "write-path", name, mode, cachepath.JointWrite, data, func() error {
			op, e := c.Client.WriteFile(ctx, name, data)
			if e = operation("write "+name, op, e); e != nil {
				return e
			}
			return c.Checks.Length("written", int64(len(data)), op.Bytes)
		})
		if e != nil {
			return e
		}
		if e = finalConsistencyBarrier(ctx, c, "lazy-publish"); e != nil {
			return e
		}
		read := func(ctx context.Context, phase string, _ bool) error {
			observer := c
			readMode := cachepath.JointLazyCTO
			if phase == "a" || (phase == "warm" && !split) {
				readMode = mode
				observer = writer
			}
			return p.measure(ctx, observer, phase+"-path", name, readMode, cachepath.JointHitRead, data, func() error {
				return checkDirectPayload(ctx, observer, name, data, phase+"-content")
			})
		}
		if node {
			if split {
				if e = read(ctx, "a", false); e != nil {
					return e
				}
			}
			return measureNodeReads(c, begin, read, uint64(len(data)))
		}
		for i, phase := range []string{"cold", "warm"} {
			ctx, e = begin(steps[i+1].Operation)
			if e != nil {
				return e
			}
			if e = read(ctx, phase, false); e != nil {
				return e
			}
		}
		return nil
	}
	registerConsistencyCase(id, run, register, []string{"multi-client", "cache-refresh", "path-evidence", "remote-cache"}, steps)
}
