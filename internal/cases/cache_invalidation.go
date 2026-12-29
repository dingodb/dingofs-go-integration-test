package cases

import (
	"context"
	"errors"
	"fmt"
	"time"

	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/check"
)

type invalidationPlan struct {
	profile   string
	mutations []string
}

func (p invalidationPlan) registration(h Handler, _ ...string) Registration {
	r := pairRegistration(h, "cache.observe")
	if p.profile == "remote-fill-cto" || p.profile == "layered-fill-cto" {
		return sharedRemoteRegistration(r, p.profile)
	}
	return withRoleCache(withRoleCache(r, "client1", p.profile), "client2", p.profile)
}

// The previous cold read may still be filling the local disk. Only poll
// counters before a repeat read. Never replay the measured operation.
func waitRefreshQuiet(ctx context.Context, c *CaseContext) (cachepath.JointSnapshot, error) {
	a, e := jointSnapshot(ctx, c)
	if e != nil {
		return a, e
	}
	return settleJoint(ctx, c, a)
}

func settleJoint(ctx context.Context, c *CaseContext, a cachepath.JointSnapshot) (cachepath.JointSnapshot, error) {
	d := c.CacheQuietPeriod
	if d <= 0 {
		d = time.Second
	}
	for i := 0; ; i++ {
		if e := jointPause(ctx, d); e != nil {
			return a, e
		}
		b, e := jointSnapshot(ctx, c)
		if e != nil {
			return b, e
		}
		// The evaluator checks identity, version and all counters before attributing any path.
		diff := cachepath.EvaluateJointPhase(cachepath.JointLocalCTO, cachepath.JointLocalRead, a, b)
		if diff.Status == cachepath.Inconclusive {
			return b, &InconclusiveError{Reason: diff.Reason}
		}
		if a.Read.Meter == b.Read.Meter && a.Read.Counters == b.Read.Counters && a.Write == b.Write && a.Object == b.Object {
			return b, nil
		}
		if i == 9 {
			return b, &InconclusiveError{Reason: "cache fill did not settle: " + jointCounterChanges(a, b)}
		}
		a = b
	}
}

func (p invalidationPlan) measure(ctx context.Context, c *CaseContext, key, name string, mode cachepath.JointMode, phase cachepath.JointPhase, data []byte, action func() error) error {
	quiet := jointQuiet
	if phase == cachepath.JointPatchedRead || phase == cachepath.JointLocalRead {
		quiet = waitRefreshQuiet
	}
	before, e := quiet(ctx, c)
	if e != nil {
		return e
	}
	if e = action(); e != nil {
		return e
	}
	after, e := jointSnapshot(ctx, c)
	if e != nil {
		return e
	}
	if phase.IsLayeredRemote() {
		after, e = settleJoint(ctx, c, after)
		if e != nil {
			return e
		}
	}
	if mode == cachepath.JointFillCTO && phase == cachepath.JointWrite {
		after, e = waitJointFill(ctx, c, before, after)
		if e != nil {
			return e
		}
		if after.Write.RemoteCacheBytes < before.Write.RemoteCacheBytes || after.Write.RemoteCacheBytes-before.Write.RemoteCacheBytes < uint64(len(data)) || after.Object.PutBytes < before.Object.PutBytes || after.Object.PutBytes-before.Object.PutBytes < uint64(len(data)) {
			return fmt.Errorf("%s: incomplete object write or remote fill", key)
		}
	}
	if e = jointRecord(ctx, c, key, name, mode, phase, before, after, uint64(len(data))); e != nil {
		return e
	}
	return c.Checks.Bool(key, true, true)
}

func (p invalidationPlan) run(_ context.Context, c *CaseContext, begin workflowBegin) error {
	if c.Client == nil || c.Reader == nil || c.Cache == nil || c.JointPhases == nil {
		return errors.New("two mounts and cache path evidence required")
	}
	name := c.paramString("filename", "payload")
	fullSize := c.paramSize("version_size", 65536)
	for generation := 1; generation <= 1+len(p.mutations); generation++ {
		prefix := fmt.Sprintf("v%d", generation)
		ctx, e := begin("发布" + prefix)
		if e != nil {
			return e
		}
		dest := name
		// A short generation does not change the size of later full rewrites.
		size := fullSize
		if generation > 1 {
			mutation := p.mutations[generation-2]
			switch mutation {
			case "recreate":
				op, e := c.Client.Remove(ctx, name)
				if e = operation("unlink "+name, op, e); e != nil {
					return e
				}
			case "replace":
				dest = "replacement"
				if dest == name {
					dest = "replacement-alt"
				}
			case "shorten":
				size /= 2
			case "overwrite":
			default:
				return fmt.Errorf("unknown mutation %s", mutation)
			}
		}
		data, e := check.Payload(c.Seed, name, uint64(generation), 0, size)
		if e != nil {
			return e
		}
		write := func() error {
			op, e := c.Client.WriteFile(ctx, dest, data)
			if e = operation("write "+dest, op, e); e != nil {
				return e
			}
			return c.Checks.Length(prefix+"/written", int64(len(data)), op.Bytes)
		}
		if p.profile == "local-read-writeback" {
			writer, ok := c.Client.(CacheClient)
			if !ok {
				return errors.New("missing writer counters")
			}
			observer := &CaseContext{Cache: writer, CacheQuietPeriod: c.CacheQuietPeriod, JointPhases: c.JointPhases, Checks: c.Checks}
			if e = p.measure(ctx, observer, prefix+"/stage", name, cachepath.JointLocalWriteback, cachepath.JointWrite, data, write); e != nil {
				return e
			}
		} else if e = write(); e != nil {
			return e
		}
		if dest != name {
			if c.WriterRenameReplace == nil {
				return errors.New("missing atomic replacement")
			}
			op, e := c.WriterRenameReplace.RenameReplace(ctx, dest, name)
			if e = operation("rename replacement", op, e); e != nil {
				return e
			}
		}
		if e = finalConsistencyBarrier(ctx, c, prefix); e != nil {
			return e
		}
		for _, read := range []string{"first", "repeat"} {
			key := prefix + "/" + read
			ctx, e = begin("直接读取" + key)
			if e != nil {
				return e
			}
			mode, phase := cachepath.JointLocalCTO, cachepath.JointOriginRead
			switch p.profile {
			case "remote-fill-cto":
				mode, phase = cachepath.JointFillCTO, cachepath.JointHitRead
			case "layered-fill-cto":
				mode, phase = cachepath.JointLayeredCTO, cachepath.JointLayeredRead
			case "local-read-writeback":
				mode = cachepath.JointLocalWriteback
			}
			if read == "repeat" && p.profile != "remote-fill-cto" {
				phase = cachepath.JointLocalRead
			}
			if e = p.measure(ctx, c, key+"/path", name, mode, phase, data, func() error { return checkDirectPayload(ctx, c, name, data, key+"/content") }); e != nil {
				return e
			}
		}
	}
	return nil
}
