package runner

import (
	"context"
	"fmt"
	"strconv"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/report"
)

const attachedDirect = "attached-direct"

type flagRequirement struct{ name, value string }

var directRequirements = []flagRequirement{
	{"fuse_enable_direct_io", "true"}, {"fuse_enable_keep_cache", "false"},
	{"fuse_attr_cache_timeout_s", "0"}, {"fuse_entry_cache_timeout_s", "0"},
	{cases.InodeTTLFlag, "0"}, {cases.DentryTTLFlag, "0"}, {cases.ChunkTTLFlag, "0"},
	{"vfs_meta_warmup_small_file_enable", "false"},
}

func rangeRequirements(id, role string) []flagRequirement {
	flags := append([]flagRequirement(nil), directRequirements...)
	if posix.IsMappedIO(id) || id == posix.DirectBuffered && role == "client2" {
		for i, f := range flags {
			if f.name == "fuse_enable_direct_io" {
				flags[i].value = "false"
			}
		}
	}
	return append(flags, []flagRequirement{
		{"cache_store", "none"}, {"enable_cache", "false"}, {"enable_stage", "false"},
		{"vfs_data_writeback", "false"}, {"fill_group_cache", "false"}, {"cache_group", ""},
		{"fuse_enable_readdir_cache", "false"}, {"vfs_prefetch_blocks", "0"},
	}...)
}

// A successful immediate read alone does not establish the direct baseline.
// Check both endpoints, including the writer and the single-mount case.
func checkConsistencyConditions(ctx context.Context, o Options, test cases.Case, g environment.GroupSpec, resources map[string]environment.Resource) error {
	if g.AllowNonDingoFS && !o.RequireDirectCTO {
		return nil
	}
	pub := test.Definition.Publication
	if o.RequireDirectCTO && pub != nil && (len(g.Clients) != 2 || g.Mode != "attached") {
		return fmt.Errorf("无缓存 CTO 需要两个独立的已有挂载")
	}
	for _, c := range g.Clients {
		direct := pub != nil && (o.RequireDirectCTO || g.Mode == "managed" && c.Profile == "cto-direct")
		var names []string
		var requirements []flagRequirement
		if posix.IsRangeIO(test.ID) {
			requirements = rangeRequirements(test.ID, c.Role)
		} else if direct {
			requirements = directRequirements
		}
		if len(requirements) > 0 {
			for _, f := range requirements {
				names = append(names, f.name)
			}
		} else {
			names = cases.ObserverFlags(test.ID, c.Role)
		}
		if len(names) == 0 {
			continue
		}
		r := resources[c.Role]
		if g.Mode == "attached" && c.CacheMetricsPort == 0 {
			return fmt.Errorf("%s 缺少 cache_metrics_port，无法核验 %s", c.Role, names[0])
		}
		flags, err := attachedReaderFlags(ctx, names, c, r, g)
		if err != nil {
			return fmt.Errorf("%s 无法核验挂载及运行参数: %w", c.Role, err)
		}
		for i, name := range names {
			v, source := readerTTL(name, g, c, r, flags)
			_, observed := flags[name]
			if source != "launch" && (source != "runtime" || !observed) || v == "" && name != "cache_group" {
				return fmt.Errorf("%s 缺少有效启动或运行参数 %s", c.Role, name)
			}
			if test.ID == "meta.rename_overwrite_strict" && v != "0" {
				return fmt.Errorf("%s %s=%q，严格改名要求读端元数据缓存时间为 0", c.Role, name, v)
			}
			if len(requirements) > 0 {
				want := requirements[i].value
				if v != want {
					return fmt.Errorf("%s %s=%q，严格无缓存基线要求 %s", c.Role, name, v, want)
				}
			} else if n, err := strconv.Atoi(v); err != nil || n < 0 || n > 3600 {
				return fmt.Errorf("%s %s=%q 超出 0..3600 秒", c.Role, name, v)
			}
		}
	}
	return nil
}

func (o Options) canSkipCondition() bool {
	return o.AllowConditionSkip && !o.StrictCoverage && o.FailedFrom == "" && o.CaseName == "" && o.ResumeTasks == nil
}

func conditionResult(o Options, g environment.GroupSpec, id string, err error) report.CaseResult {
	r := pendingFor(g.Draft, id, g.ID, err.Error())
	r.Status = report.Blocked
	if o.canSkipCondition() {
		r.Status = report.Skip
		r.Errors = nil
		// MissingCapabilities is reserved for statically inapplicable
		// combinations. This was a selected task and remains a coverage gap.
		r.SkipReason = err.Error()
	}
	return r
}
