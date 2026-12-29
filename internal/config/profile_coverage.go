package config

import (
	"bytes"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/environment"
	"fmt"
	"path/filepath"
	"strings"
)

type profileCoverage struct {
	profiles map[string]profileDocument
	sources  map[string]environment.ProfileSource
	uses     map[string]map[string]bool
	links    map[string]map[string]bool
}

func newProfileCoverage(root string) (*profileCoverage, error) {
	dir, err := filepath.Abs(filepath.Join(root, "configs", "profiles", "clients"))
	if err != nil {
		return nil, err
	}
	files, err := filepath.Glob(filepath.Join(dir, "[^.]*.yaml"))
	if err != nil || len(files) == 0 {
		return nil, err
	}
	library := files[0]
	for i, path := range files {
		files[i] = filepath.Base(path)
	}
	profiles, sources, err := loadProfiles(library, files)
	if err != nil {
		return nil, err
	}
	m := &profileCoverage{profiles: profiles, sources: sources, uses: map[string]map[string]bool{}, links: map[string]map[string]bool{}}
	for id := range profiles {
		m.uses[id] = map[string]bool{}
		m.links[id] = map[string]bool{}
	}
	return m, nil
}

// Use the actual roles bound to each compatible case. A spare client in a
// multi-client group does not give its preset coverage of single-client cases.
func (m *profileCoverage) record(g groupDocument, ids []string, label, suite, anchor string) error {
	if m == nil {
		return nil
	}
	available := coverageKeys(g.Clients)
	for _, id := range ids {
		tc, ok := cases.Lookup(id)
		if !ok {
			return fmt.Errorf("unknown case %s", id)
		}
		if g.SameClientCTO {
			var err error
			tc, err = tc.BindSameMountCTO()
			if err != nil {
				return err
			}
		}
		roles, err := tc.Execution.Clients.BindRoles(available)
		if err != nil {
			return fmt.Errorf("profile coverage %s/%s %s: %w", label, suite, id, err)
		}
		for _, role := range roles {
			profile := g.Clients[role].Profile
			if _, ok := m.profiles[profile]; !ok {
				continue
			}
			m.uses[profile][id] = true
			m.links[profile][fmt.Sprintf("[%s/%s](#%s)", strings.TrimSuffix(label, ".yaml"), suite, anchor)] = true
		}
	}
	return nil
}

func flagText(v *bool) string {
	if v == nil {
		return "默认"
	}
	if *v {
		return "开"
	}
	return "关"
}

type remoteSlot struct {
	store, group           string
	local, fill, writeback bool
}

func (m *profileCoverage) remoteSlots(ids []string) map[remoteSlot][]string {
	slots := map[remoteSlot][]string{}
	for _, id := range ids {
		file := m.sources[id].Path
		if file != "remote-shared.yaml" && file != "remote-isolated.yaml" {
			continue
		}
		p := m.profiles[id]
		if p.CacheGroupRef == nil || p.EnableCache == nil || p.EnableStage == nil || !*p.EnableStage ||
			p.FillGroupCache == nil || p.VFSDataWriteback == nil {
			continue
		}
		key := remoteSlot{p.CacheStore, *p.CacheGroupRef, *p.EnableCache, *p.FillGroupCache, *p.VFSDataWriteback}
		cell := fmt.Sprintf("[`%s`](#preset-%s)（%d）", id, id, len(m.uses[id]))
		slots[key] = append(slots[key], cell)
	}
	return slots
}

func presetOverrides(p profileDocument) string {
	var values []string
	if p.WritebackSuffix != nil {
		values = append(values, fmt.Sprintf("写回后缀 `%q`", *p.WritebackSuffix))
	}
	if p.WriteBandwidthMB != nil {
		values = append(values, fmt.Sprintf("写带宽 %d MB/s", *p.WriteBandwidthMB))
	}
	if p.CacheShards != nil {
		values = append(values, fmt.Sprintf("分片 %d", *p.CacheShards))
	}
	if p.UploadStageInflights != nil {
		values = append(values, fmt.Sprintf("上传并发 %d", *p.UploadStageInflights))
	}
	for _, v := range []struct {
		name string
		ttl  *int
	}{
		{"VFS 目录项", p.DentryCacheTTLS}, {"VFS inode", p.InodeAttrTTLS}, {"VFS Chunk", p.ChunkFreshTimeS},
		{"FUSE 属性", p.AttrCacheTimeoutS}, {"FUSE 目录项", p.EntryCacheTimeoutS},
	} {
		if v.ttl != nil {
			values = append(values, fmt.Sprintf("%s %d 秒", v.name, *v.ttl))
		}
	}
	if p.DirectIO != nil {
		values = append(values, "FUSE 直接 I/O "+flagText(p.DirectIO))
	}
	if p.KeepCache != nil {
		values = append(values, "FUSE 保留页缓存 "+flagText(p.KeepCache))
	}
	if p.WarmupSmallFile != nil {
		values = append(values, "小文件预热 "+flagText(p.WarmupSmallFile))
	}
	if p.PrefetchBlocks != nil {
		values = append(values, fmt.Sprintf("预取块数 %d", *p.PrefetchBlocks))
	}
	if p.ReaddirCache != nil {
		values = append(values, "FUSE readdir "+flagText(p.ReaddirCache))
	}
	if len(values) == 0 {
		return "—"
	}
	return strings.Join(values, "<br>")
}

func (m *profileCoverage) render(out *bytes.Buffer) {
	if m == nil {
		return
	}
	out.WriteString("\n## 客户端预设与 Case 覆盖矩阵\n\n")
	fmt.Fprintf(out, "从客户端参数库读取 %d 个预设。按参考环境筛选后的 Suite 任务和 Case 实际绑定的角色统计，同一预设下的 Case 按 ID 去重。这里只展示计划覆盖，执行结果和命中路径需查本次报告。\n\n", len(m.profiles))
	out.WriteString("### 远程缓存组合\n\n只统计两份远程参数库中开启暂存的基础组合。括号内为关联的 Case 数，空格表示尚未定义该预设。见[空缺组合评估](../../configs/profiles/clients/README.md#空缺组合评估)。\n\n")
	out.WriteString("| 本地模式 | 写时填充 | 写回 | 共享组 | 独立组 |\n| --- | --- | --- | --- | --- |\n")
	ids := coverageKeys(m.profiles)
	slots := m.remoteSlots(ids)
	for _, mode := range []struct {
		title, store string
		local        bool
	}{{"分层缓存", "disk", true}, {"仅本地暂存", "disk", false}, {"仅远程组", "none", false}} {
		for _, fill := range []bool{true, false} {
			for _, wb := range []bool{false, true} {
				fmt.Fprintf(out, "| %s | %s | %s |", mode.title, flagText(&fill), flagText(&wb))
				for _, ref := range []string{"shared", "subject"} {
					cells := slots[remoteSlot{mode.store, ref, mode.local, fill, wb}]
					if len(cells) == 0 {
						cells = []string{"—"}
					}
					fmt.Fprintf(out, " %s |", strings.Join(cells, "<br>"))
				}
				out.WriteByte('\n')
			}
		}
	}
	out.WriteString("\n### 各预设适用的 Case\n\n“默认”表示 YAML 未指定。选择 Suite 链接可查各批次的角色和用例。\n\n")
	out.WriteString("| 客户端预设 | 存储 / 本地读 / 暂存 | 缓存组 / 填充 / 写回 | 其他显式设置 | Suite | Case 数 | Case ID |\n| --- | --- | --- | --- | --- | ---: | --- |\n")
	for _, id := range ids {
		p := m.profiles[id]
		group := "—"
		if p.CacheGroupRef != nil {
			group = *p.CacheGroupRef
		}
		links, list := coverageKeys(m.links[id]), coverageKeys(m.uses[id])
		count := len(list)
		for i, v := range list {
			list[i] = "`" + v + "`"
		}
		if count == 0 {
			links = []string{"—"}
			list = []string{"未选择"}
		}
		fmt.Fprintf(out, "| <a id=\"preset-%s\"></a>[`%s`](../../configs/profiles/clients/%s) | %s / %s / %s | %s / %s / %s | %s | %s | %d | %s |\n", id, id, m.sources[id].Path, p.CacheStore, flagText(p.EnableCache), flagText(p.EnableStage), group, flagText(p.FillGroupCache), flagText(p.VFSDataWriteback), presetOverrides(p), strings.Join(links, "<br>"), count, strings.Join(list, "<br>"))
	}
}
