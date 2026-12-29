package cases

import (
	"context"
	"fmt"
	"strings"
	"syscall"

	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/check"
)

type hotMutation string

var hotOperations = map[hotMutation]string{
	"overwrite": "等长覆盖热文件", "append": "追加热文件", "truncate": "截短热文件",
	"unlink_recreate": "删除热文件并同名重建", "rename_recreate": "改名热文件并重建原名",
}

func IsLocalHotCase(id string) bool {
	suffix, ok := strings.CutPrefix(id, "cache.local_hot_")
	return ok && hotOperations[hotMutation(suffix)] != ""
}

func init() {
	for mutation, operation := range hotOperations {
		changes := []string{"changed"}
		cleanup := []string{"deleted"}
		if mutation == "unlink_recreate" || mutation == "rename_recreate" {
			changes = []string{"old-absent", "changed"}
		}
		if mutation == "rename_recreate" {
			changes = []string{"old-absent", "moved-content", "moved-path", "changed"}
			cleanup = append(cleanup, "moved-deleted")
		}
		steps := []workflowStep{
			{"写入原版本", []string{"written"}},
			{"冷读并填充本地缓存", []string{"cold-content", "cold-path"}},
			{"复读确认本地命中", []string{"warm-content", "warm-path"}},
			{operation, changes},
			{"立即直读变更后的原路径", []string{"updated-content", "updated-path", "updated-size"}},
			{"复读确认内容稳定", []string{"repeat-content", "repeat-path"}},
		}
		if mutation == "rename_recreate" {
			steps = append(steps, workflowStep{"复核改名后的文件", []string{"retained-content", "retained-path"}})
		}
		steps = append(steps, workflowStep{"删除缓存用例文件", cleanup})
		registerConsistencyCase("cache.local_hot_"+string(mutation), func(ctx context.Context, c *CaseContext, begin workflowBegin) error {
			return mutation.run(ctx, c, begin, operation)
		}, func(h Handler, _ ...string) Registration { return cacheReadRegistration(h, "local-read-cto") },
			[]string{"single-client", "local-cache", "cache-refresh", "path-evidence"}, steps)
	}
}

func validateHotParameters(d CaseDefinition) error {
	if err := validateParameterKeys(d, "filename", "version_size", "updated_size"); err != nil {
		return err
	}
	if err := validateParameterName(d.Parameters["filename"]); err != nil {
		return err
	}
	old, e1 := parseParameterSize(d.Parameters["version_size"])
	next, e2 := parseParameterSize(d.Parameters["updated_size"])
	if e1 != nil || e2 != nil || old <= 0 || next <= 0 || old > 16<<20 || next > 16<<20 || old%4096 != 0 || next%4096 != 0 {
		return fmt.Errorf("hot cache sizes must be positive multiples of 4KiB up to 16MiB")
	}
	switch d.ID {
	case "cache.local_hot_overwrite":
		if next != old {
			return fmt.Errorf("overwrite requires equal sizes")
		}
	case "cache.local_hot_append":
		if next <= old {
			return fmt.Errorf("append must grow the file")
		}
	default:
		if next >= old {
			return fmt.Errorf("truncation or recreation requires a shorter file")
		}
	}
	return nil
}

// A single helper owns every operation, including the reads on both names.
type hotClient interface {
	Client
	CacheClient
	MetadataClient
	AppendClient
	MutationClient
}

func (m hotMutation) run(ctx context.Context, c *CaseContext, begin workflowBegin, operationName string) error {
	client, ok := c.Client.(hotClient)
	if !ok || c.JointPhases == nil || c.Checks == nil {
		return fmt.Errorf("local hot cache requires one managed client and path evidence")
	}
	c.Cache = client
	name := c.paramString("filename", "payload")
	moved := "renamed"
	if moved == name {
		moved = "renamed-alt"
	}
	old, err := versionPayload(c, name, 1)
	if err != nil {
		return err
	}
	size := c.paramSize("updated_size", len(old))
	var next []byte
	switch m {
	case "truncate":
		next = old[:size]
	case "append":
		var tail []byte
		tail, err = check.Payload(c.Seed, name, 2, uint64(len(old)), size-len(old))
		next = append(old, tail...)
	default:
		next, err = check.Payload(c.Seed, name, 2, 0, size)
	}
	if err != nil {
		return err
	}
	ctx, err = begin("写入原版本")
	if err != nil {
		return err
	}
	op, err := client.WriteFile(ctx, name, old)
	if err = operation("write v1", op, err); err != nil {
		return err
	}
	if err = c.Checks.Length("written", int64(len(old)), op.Bytes); err != nil {
		return err
	}
	ctx, err = begin("冷读并填充本地缓存")
	if err != nil {
		return err
	}
	if err = hotRead(ctx, c, "cold", name, old, cachepath.JointLocalFillRead); err != nil {
		return err
	}
	ctx, err = begin("复读确认本地命中")
	if err != nil {
		return err
	}
	if err = hotRead(ctx, c, "warm", name, old, cachepath.JointLocalRead); err != nil {
		return err
	}

	ctx, err = begin(operationName)
	if err != nil {
		return err
	}
	if m == "unlink_recreate" || m == "rename_recreate" {
		if m == "unlink_recreate" {
			op, err = client.Remove(ctx, name)
		} else {
			op, err = client.Rename(ctx, name, moved)
		}
		if err = operation(operationName, op, err); err != nil {
			return err
		}
		_, op, err = client.Stat(ctx, name)
		if err != nil {
			return err
		}
		if err = c.Checks.Errno("old-absent", int(syscall.ENOENT), op.Errno); err != nil {
			return err
		}
		if m == "rename_recreate" {
			if err = hotRead(ctx, c, "moved", moved, old, cachepath.JointLocalRefreshRead); err != nil {
				return err
			}
		}
	}
	wantWritten := len(next)
	switch m {
	case "append":
		wantWritten -= len(old)
		op, err = client.AppendFile(ctx, name, next[len(old):])
	case "truncate":
		op, err = client.Truncate(ctx, name, int64(size))
	default:
		op, err = client.WriteFile(ctx, name, next)
	}
	if err = operation(operationName, op, err); err != nil {
		return err
	}
	if m == "truncate" {
		err = c.Checks.Errno("changed", 0, op.Errno)
	} else {
		err = c.Checks.Length("changed", int64(wantWritten), op.Bytes)
	}
	if err != nil {
		return err
	}
	ctx, err = begin("立即直读变更后的原路径")
	if err != nil {
		return err
	}
	if err = hotRead(ctx, c, "updated", name, next, cachepath.JointLocalRefreshRead); err != nil {
		return err
	}
	meta, op, err := client.Stat(ctx, name)
	if err = operation("stat updated", op, err); err != nil {
		return err
	}
	if err = c.Checks.Length("updated-size", int64(size), meta.Size); err != nil {
		return err
	}
	ctx, err = begin("复读确认内容稳定")
	if err != nil {
		return err
	}
	if err = hotRead(ctx, c, "repeat", name, next, cachepath.JointLocalRefreshRead); err != nil {
		return err
	}
	if m == "rename_recreate" {
		ctx, err = begin("复核改名后的文件")
		if err != nil {
			return err
		}
		if err = hotRead(ctx, c, "retained", moved, old, cachepath.JointLocalRefreshRead); err != nil {
			return err
		}
	}
	ctx, err = begin("删除缓存用例文件")
	if err != nil {
		return err
	}
	if err = remove(ctx, c); err != nil {
		return err
	}
	if m == "rename_recreate" {
		op, err = client.Remove(ctx, moved)
		if err = operation("remove renamed", op, err); err != nil {
			return err
		}
		exists, op, err := client.Exists(ctx, moved)
		if err = operation("check renamed", op, err); err != nil {
			return err
		}
		return c.Checks.Bool("moved-deleted", false, exists)
	}
	return nil
}

func hotRead(ctx context.Context, c *CaseContext, key, name string, data []byte, phase cachepath.JointPhase) error {
	// Never wait for a quiet period between a mutation and its first direct read.
	snapshot := jointSnapshot
	if phase == cachepath.JointLocalFillRead || phase == cachepath.JointLocalRead {
		snapshot = waitRefreshQuiet
	}
	before, err := snapshot(ctx, c)
	if err != nil {
		return err
	}
	if phases := *c.JointPhases; len(phases) > 0 && before.Read.Epoch != phases[0].Before.Read.Epoch {
		return &InconclusiveError{Reason: "local cache mount changed between reads"}
	}
	if err = checkDirectPayload(ctx, c, name, data, key+"-content"); err != nil {
		return err
	}
	after, err := jointSnapshot(ctx, c)
	if err != nil {
		return err
	}
	if phase == cachepath.JointLocalFillRead {
		after, err = settleJoint(ctx, c, after)
		if err != nil {
			return err
		}
	}
	if err = jointRecord(ctx, c, key+"-path", name, cachepath.JointLocalCTO, phase, before, after, uint64(len(data))); err != nil {
		return err
	}
	return c.Checks.Bool(key+"-path", true, true)
}
