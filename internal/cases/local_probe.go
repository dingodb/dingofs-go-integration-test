package cases

import (
	"bytes"
	"context"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/steptrace"
	"fmt"
)

type localProbe struct {
	profile string
	keys    []string
}

func init() {
	mutations := []string{"append", "overwrite", "truncate", "recreate", "rename"}
	for id, p := range map[string]localProbe{
		"cache.writeback_hot_mutation": {"local-read-writeback", mutations},
		"cache.writeback_suffix":       {"local-selective-writeback", []string{"dat", "txt", "yaml"}},
	} {
		var steps []workflowStep
		for _, key := range p.keys {
			checks := []string{key + "/written", key + "/placement", key + "/first/content", key + "/first/path", key + "/repeat/content", key + "/repeat/path"}
			if p.profile != "local-selective-writeback" {
				checks = append(checks, key+"/mutation")
			}
			steps = append(steps, workflowStep{Operation: "核验" + key, Checks: checks})
		}
		registerConsistencyCase(id, p.run, func(h Handler, _ ...string) Registration { return cacheReadRegistration(h, p.profile) }, []string{"single-client", "local-cache", "path-evidence"}, steps)
	}
}

func (p localProbe) run(ctx context.Context, c *CaseContext, begin workflowBegin) error {
	if c == nil || c.Client == nil || c.Cache == nil || c.Checks == nil || c.JointPhases == nil {
		return fmt.Errorf("local probe requires a managed cache observer")
	}
	for _, key := range p.keys {
		step, err := begin("核验" + key)
		if err != nil {
			return err
		}
		name := c.paramString("filename", "payload") + "." + key
		data, err := check.Payload(c.Seed, name, 1, 0, c.paramSize("version_size", 65536))
		if err != nil {
			return err
		}
		mode := cachepath.JointLocalCTO
		if p.profile == "local-read-writeback" || p.profile == "local-selective-writeback" && key != "dat" {
			mode = cachepath.JointLocalWriteback
		}
		if err = warmLocalFile(step, c, key, name, data, mode); err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
		if p.profile != "local-selective-writeback" {
			if err = mutateLocalFile(step, c, key, name, data); err != nil {
				return fmt.Errorf("%s: %w", key, err)
			}
		}
	}
	return nil
}

// Use a separate quiet window for every operation, including both suffix
// hits. An upload after a staged write can itself load the cached block.
func warmLocalFile(ctx context.Context, c *CaseContext, key, name string, data []byte, mode cachepath.JointMode) error {
	for _, part := range []string{"placement", "first", "repeat"} {
		before, e := waitRefreshQuiet(ctx, c)
		if e != nil {
			return e
		}
		id := key + "/" + part
		phase := cachepath.JointWrite
		if part == "placement" {
			op, err := c.Client.WriteFile(ctx, name, data)
			if err = operation("write "+name, op, err); err != nil {
				return err
			}
			if err = c.Checks.Length(key+"/written", int64(len(data)), op.Bytes); err != nil {
				return err
			}
		} else {
			phase = cachepath.JointLocalRead
			if part == "first" && mode == cachepath.JointLocalCTO {
				phase = cachepath.JointOriginRead
			}
			if e = checkDirectPayload(ctx, c, name, data, id+"/content"); e != nil {
				return e
			}
			id += "/path"
		}
		after, e := jointSnapshot(ctx, c)
		if e != nil {
			return e
		}
		if phase == cachepath.JointOriginRead {
			// Allow the one asynchronous fill to finish without reopening.
			after, e = settleJoint(ctx, c, after)
			if e != nil {
				return e
			}
		}
		if phases := *c.JointPhases; len(phases) > 0 && (before.Read.Epoch != phases[0].Before.Read.Epoch || before.Read.Version != phases[0].Before.Read.Version) {
			return &InconclusiveError{Reason: "local probe mount or client version changed"}
		}
		evidence := cachepath.EvaluateJointPhase(mode, phase, before, after)
		evidence.StepID, evidence.CheckID, evidence.Path, evidence.PayloadBytes = steptrace.StepID(ctx), id, name, uint64(len(data))
		cachepath.CheckLocalTransfer(&evidence)
		*c.JointPhases = append(*c.JointPhases, evidence)
		if evidence.Status == cachepath.Inconclusive {
			return &InconclusiveError{Reason: evidence.Reason}
		}
		if e = c.Checks.Bool(id, true, evidence.Status == cachepath.Pass); e != nil {
			return fmt.Errorf("%s: %w", evidence.Reason, e)
		}
	}
	return nil
}

type localMutator interface {
	MetadataClient
	AppendClient
	BoundaryClient
}

func mutateLocalFile(ctx context.Context, c *CaseContext, key, name string, old []byte) error {
	m, ok := c.Client.(localMutator)
	if !ok {
		return fmt.Errorf("missing local file operations")
	}
	inode, err := publishedInode(ctx, c.Client, name)
	if err != nil {
		return err
	}
	fresh, err := check.Payload(c.Seed, name, 2, 0, len(old))
	if err != nil {
		return err
	}
	want := bytes.Clone(old)
	var op executor.OpResult
	var written int
	saved := name + "-saved"
	switch key {
	case "append":
		written = 4096
		op, err = m.AppendFile(ctx, name, fresh[:written])
		want = append(want, fresh[:written]...)
	case "overwrite":
		written = 4096
		op, err = m.WriteAtSync(ctx, name, 4096, fresh[:written])
		copy(want[4096:], fresh[:written])
	case "truncate":
		want = want[:len(old)/2]
		op, err = m.TruncateSync(ctx, name, int64(len(want)))
	case "recreate", "rename":
		if key == "rename" {
			op, err = m.Rename(ctx, name, saved)
		} else {
			op, err = c.Client.Remove(ctx, name)
		}
		if err = operation(key, op, err); err != nil {
			return err
		}
		want = fresh
		written = len(want)
		op, err = c.Client.WriteFile(ctx, name, want)
	default:
		return fmt.Errorf("unknown mutation %q", key)
	}
	if err = operation(key, op, err); err != nil {
		return err
	}
	id := key + "/mutation"
	if written > 0 && op.Bytes != int64(written) {
		return c.Checks.Length(id, int64(written), op.Bytes)
	}
	verify := func(path string, b []byte, expected uint64) (uint64, error) {
		actual, r, e := c.Cache.ReadFileDirect(ctx, path)
		if e = operation("reread "+path, r, e); e != nil {
			return 0, e
		}
		if !bytes.Equal(actual, b) {
			return 0, c.Checks.Content(id, b, actual)
		}
		meta, rstat, e := m.Stat(ctx, path)
		if e = operation("stat "+path, rstat, e); e != nil {
			return 0, e
		}
		if r.Bytes != int64(len(b)) || meta.Size != int64(len(b)) || meta.IsDir || meta.IsSymlink || meta.Inode == 0 || expected != 0 && meta.Inode != expected {
			return 0, fmt.Errorf("%s bytes=%d size=%d inode=%d want=%d: %w", path, r.Bytes, meta.Size, meta.Inode, expected, c.Checks.Bool(id, true, false))
		}
		return meta.Inode, nil
	}
	current := inode
	if key == "recreate" || key == "rename" {
		current = 0
	}
	for round := 0; round < 2; round++ {
		if key == "rename" {
			if _, err = verify(saved, old, inode); err != nil {
				return err
			}
		}
		current, err = verify(name, want, current)
		if err != nil {
			return err
		}
		if (key == "recreate" || key == "rename") && current == inode {
			return c.Checks.Bool(id, true, false)
		}
	}
	return c.Checks.Bool(id, true, true)
}
