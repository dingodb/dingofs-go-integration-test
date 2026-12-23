package cases

import (
	"context"
	"dingofs-test/internal/cachegroup"
	"fmt"
	"slices"
)

type memberRecipe struct {
	registration Registration
	actions      []string
}

var memberRecipes = map[string]memberRecipe{
	"cache_node.capacity_ratio_configuration":        {registration: withCacheMembers(cacheRegistration(nil, "cache.member.observe", "cache.member.control"), "member1"), actions: []string{"确认缓存组为空", "启动成员一并确认在线", "核验目录容量比"}},
	"cache_node.free_space_threshold_10pct":          {registration: withCacheMembers(cacheRegistration(nil, "cache.member.observe", "cache.member.control", "cache.disk-fixture"), "member1"), actions: []string{"确认缓存组为空", "启动成员一并确认在线", "核验10%空闲水位"}},
	"cache_node.free_space_threshold_5pct":           {registration: withCacheMembers(cacheRegistration(nil, "cache.member.observe", "cache.member.control", "cache.disk-fixture"), "member1"), actions: []string{"确认缓存组为空", "启动成员一并确认在线", "核验5%空闲水位"}},
	"cache_node.member_delete":                       {registration: withMemberFault(withCacheMembers(cacheRegistration(nil, "cache.member.observe", "cache.member.control"), "member1", "member2"), "member2"), actions: []string{"确认缓存组为空", "启动两个成员并确认在线", "停止成员二并等待离线", "解锁成员二", "删除成员二并核验"}},
	"cache_node.member_leave":                        {registration: withCacheMembers(cacheRegistration(nil, "cache.member.observe", "cache.member.control"), "member1", "member2"), actions: []string{"确认缓存组为空", "启动两个成员并确认在线", "成员二退出并核验剩余成员"}},
	"cache_node.member_list":                         {registration: withCacheMembers(cacheRegistration(nil, "cache.member.observe", "cache.member.control"), "member1", "member2", "member3"), actions: []string{"确认缓存组为空", "启动两个成员并确认在线", "启动第三个成员并确认全部在线"}},
	"cache_node.member_unlock":                       {registration: withMemberFault(withCacheMembers(cacheRegistration(nil, "cache.member.observe", "cache.member.control"), "member1"), "member1"), actions: []string{"确认缓存组为空", "启动成员一并确认在线", "核验成员一已锁定", "停止成员一并等待离线", "解锁成员一", "重新启动成员一并确认在线"}},
	"cache_node.member_weight":                       {registration: withCacheMembers(cacheRegistration(nil, "cache.member.observe", "cache.member.control"), "member1"), actions: []string{"确认缓存组为空", "启动成员一并确认在线", "记录原权重并调整为50", "调整权重为200", "恢复原权重"}},
	"cache_node.multi_cache_dirs_initialization":     {registration: withCacheMembers(cacheRegistration(nil, "cache.member.observe", "cache.member.control"), "member1"), actions: []string{"确认缓存组为空", "启动成员一并确认在线", "核验两个缓存目录"}},
	"cache_node.multi_dir_independent_status":        {registration: withCacheMembers(cacheRegistration(nil, "cache.member.observe", "cache.member.control"), "member1"), actions: []string{"确认缓存组为空", "启动成员一并确认在线", "核验两个目录的独立状态"}},
	"cache_node.multi_dir_size_ratio_initialization": {registration: withCacheMembers(cacheRegistration(nil, "cache.member.observe", "cache.member.control"), "member1"), actions: []string{"确认缓存组为空", "启动成员一并确认在线", "核验目录容量"}},
	"cache_node.sigkill_restart":                     {registration: withMemberFault(withCacheMembers(cacheRegistration(nil, "cache.member.observe", "cache.member.control"), "member1"), "member1"), actions: []string{"确认缓存组为空", "启动成员一并确认在线", "强制停止成员一并核验锁", "等待成员一离线", "解锁成员一", "重新启动成员一并确认在线"}},
	"cache_node.sigterm_restart":                     {registration: withMemberFault(withCacheMembers(cacheRegistration(nil, "cache.member.observe", "cache.member.control"), "member1"), "member1"), actions: []string{"确认缓存组为空", "启动成员一并确认在线", "平滑停止成员一并核验离组", "等待成员一离线", "解锁成员一", "重新启动成员一并确认在线"}},
	"cache_node.start_args":                          {registration: withCacheMembers(cacheRegistration(nil, "cache.member.observe", "cache.member.control"), "member1"), actions: []string{"确认缓存组为空", "启动成员一并确认在线"}},
	"cache_node.start_conf":                          {registration: withCacheMembers(cacheRegistration(nil, "cache.member.observe", "cache.member.control"), "member1"), actions: []string{"确认缓存组为空", "启动成员一并确认在线"}},
	"cache_node.start_mixed":                         {registration: withCacheMembers(cacheRegistration(nil, "cache.member.observe", "cache.member.control"), "member1"), actions: []string{"确认缓存组为空", "启动成员一并确认在线"}},
}
var memberChecks = map[string][]string{
	"确认缓存组为空":        {"initial-empty"},
	"启动成员一并确认在线":     {"initial-online"},
	"核验目录容量比":        {"two-cache-directories", "capacity-ratio-1-to-2"},
	"核验10%空闲水位":      {"fixture-below-threshold", "disk-0-full", "high-usage-stop", "threshold-marker"},
	"核验5%空闲水位":       {"fixture-below-threshold", "disk-0-full", "high-usage-stop", "threshold-marker"},
	"启动两个成员并确认在线":    {"two-online"},
	"停止成员二并等待离线":     {"offline"},
	"解锁成员二":          {"unlocked"},
	"删除成员二并核验":       {"globally-deleted"},
	"成员二退出并核验剩余成员":   {"left-group"},
	"启动第三个成员并确认全部在线": {"three-online"},
	"核验成员一已锁定":       {"initial-locked"},
	"停止成员一并等待离线":     {"offline"},
	"解锁成员一":          {"unlocked"},
	"重新启动成员一并确认在线":   {"restarted-online"},
	"记录原权重并调整为50":    {"weight-50"},
	"调整权重为200":       {"weight-200"},
	"恢复原权重":          {"weight-restored"},
	"核验两个缓存目录":       {"two-cache-directories"},
	"核验两个目录的独立状态":    {"two-cache-directories", "disk-0-ready", "disk-1-ready"},
	"核验目录容量":         {"two-cache-directories", "capacity-10240-20480"},
	"强制停止成员一并核验锁":    {"after-signal"},
	"等待成员一离线":        {"offline"},
	"平滑停止成员一并核验离组":   {"after-signal"},
}

func (m memberRecipe) validate(d CaseDefinition) error {
	if err := validateParameterKeys(d); err != nil {
		return err
	}
	if len(d.Steps) != len(m.actions) {
		return fmt.Errorf("invalid cache lifecycle step count")
	}
	for i, s := range d.Steps {
		if s.Operation != m.actions[i] || !slices.Equal(s.Checks, memberChecks[s.Operation]) || s.Generation != 0 || (s.Actor != "" && s.Actor != "cache") {
			return fmt.Errorf("invalid cache step %s", s.ID)
		}
	}
	return nil
}

type memberState struct{ original float64 }

func (ms *memberState) execute(ctx context.Context, c *CaseContext, s StepDefinition) error {
	key := s.Checks[0]
	online := func(start, all []string) error {
		if err := cacheStart(ctx, c, start...); err != nil {
			return err
		}
		return cacheOnline(ctx, c, key, all...)
	}
	one := []string{"member1"}
	two := []string{"member1", "member2"}
	wait := func(role string, exp cachegroup.MemberExpectation) error {
		return cacheWait(ctx, c, key, cachegroup.Expectation{Members: map[string]cachegroup.MemberExpectation{role: exp}})
	}
	switch s.Operation {
	case "确认缓存组为空":
		return cacheInitial(ctx, c)
	case "启动成员一并确认在线", "重新启动成员一并确认在线":
		return online(one, one)
	case "启动两个成员并确认在线":
		return online(two, two)
	case "启动第三个成员并确认全部在线":
		return online([]string{"member3"}, []string{"member1", "member2", "member3"})
	case "核验两个缓存目录":
		return observeDiskTopology(ctx, c, topologyPlain)
	case "核验目录容量":
		return observeDiskTopology(ctx, c, topologySized)
	case "核验两个目录的独立状态":
		return observeDiskTopology(ctx, c, topologyIndependent)
	case "核验目录容量比":
		return observeDiskTopology(ctx, c, topologyRatio)
	case "核验5%空闲水位":
		return observeDiskThreshold(ctx, c, .05, "90.00")
	case "核验10%空闲水位":
		return observeDiskThreshold(ctx, c, .10, "90.00")
	case "成员二退出并核验剩余成员":
		if err := c.CacheControl.Leave(ctx, "member2"); err != nil {
			return err
		}
		return cacheWait(ctx, c, "left-group", cachegroup.Expectation{Count: cacheValue(1), OnlineCount: cacheValue(1), Members: map[string]cachegroup.MemberExpectation{"member2": {InGroup: cacheValue(false)}, "member1": {InGroup: cacheValue(true), State: cacheValue(1)}}})
	case "删除成员二并核验":
		if err := c.CacheControl.Delete(ctx, "member2"); err != nil {
			return err
		}
		return cacheWait(ctx, c, "globally-deleted", cachegroup.Expectation{Count: cacheValue(1), Members: map[string]cachegroup.MemberExpectation{"member2": {Exists: cacheValue(false)}, "member1": {InGroup: cacheValue(true), State: cacheValue(1)}}})
	case "核验成员一已锁定", "强制停止成员一并核验锁":
		if s.Operation == "强制停止成员一并核验锁" {
			if err := c.CacheControl.Kill(ctx, "member1"); err != nil {
				return err
			}
		}
		return wait("member1", cachegroup.MemberExpectation{Locked: cacheValue(true)})
	case "平滑停止成员一并核验离组":
		if err := c.CacheControl.Stop(ctx, "member1"); err != nil {
			return err
		}
		return cacheWait(ctx, c, key, cachegroup.Expectation{Count: cacheValue(0), Members: map[string]cachegroup.MemberExpectation{"member1": {InGroup: cacheValue(false)}}})
	case "停止成员二并等待离线", "停止成员一并等待离线", "等待成员一离线":
		role := "member1"
		if s.Operation == "停止成员二并等待离线" {
			role = "member2"
		}
		if s.Operation != "等待成员一离线" {
			if err := c.CacheControl.Kill(ctx, role); err != nil {
				return err
			}
		}
		return wait(role, cachegroup.MemberExpectation{Exists: cacheValue(true), State: cacheValue(3)})
	case "解锁成员一", "解锁成员二":
		role := "member1"
		if s.Operation == "解锁成员二" {
			role = "member2"
		}
		if err := c.CacheControl.Unlock(ctx, role); err != nil {
			return err
		}
		return wait(role, cachegroup.MemberExpectation{Exists: cacheValue(true), Locked: cacheValue(false)})
	case "记录原权重并调整为50", "调整权重为200", "恢复原权重":
		weight := ms.original
		if s.Operation == "记录原权重并调整为50" {
			s, err := c.CacheControl.Observe(ctx, true)
			if err != nil {
				return err
			}
			id := ""
			for _, r := range c.CacheControl.Evidence().Resources {
				if r.Role == "member1" {
					id = r.MemberID
				}
			}
			var original *float64
			for _, m := range s.Members {
				if m.ID == id {
					original = cacheValue(m.Weight)
				}
			}
			if original == nil {
				return fmt.Errorf("member1 original weight missing")
			}

			ms.original = *original
			weight = 50
		} else if s.Operation == "调整权重为200" {
			weight = 200
		}
		if err := c.CacheControl.SetWeight(ctx, "member1", weight); err != nil {
			return err
		}
		return wait("member1", cachegroup.MemberExpectation{InGroup: cacheValue(true), State: cacheValue(1), Weight: cacheValue(weight)})
	}
	return fmt.Errorf("unknown member operation %q", s.Operation)
}
