package report

import (
	"fmt"
	"strconv"
	"strings"
)

// Diagnosis is a read-only projection. It never changes an assertion or a known-issue match.
type Diagnosis struct {
	Step      string   `json:"step,omitempty"`
	Expected  string   `json:"expected,omitempty"`
	Actual    string   `json:"actual,omitempty"`
	Phase     string   `json:"phase,omitempty"`
	Paths     []string `json:"paths,omitempty"`
	Directory string   `json:"directory,omitempty"`
	Gap       string   `json:"gap,omitempty"`
}

func (c CaseResult) Diagnosis() *Diagnosis {
	if !c.NeedsDiagnosis() {
		return nil
	}
	i := c.Issue()
	d := &Diagnosis{Step: i.Step, Expected: i.Expected, Actual: i.Actual}
	if d.Actual == "" {
		d.Actual = i.Reason
	}
	if len(c.Observations) == 0 {
		return d
	}
	o := c.Observations[len(c.Observations)-1]
	d.Phase = o.Phase
	if o.Attempt > 0 {
		d.Phase += fmt.Sprintf(" · 第 %d 轮", o.Attempt)
	}
	if o.Elapsed > 0 {
		d.Phase += " · " + o.Elapsed.String()
	}
	d.Paths = o.PathMismatches
	if o.Exists != nil {
		d.Phase += fmt.Sprintf(" · 存在=%t · errno=%d", *o.Exists, o.Errno)
	}
	if o.OldExists != nil {
		d.Phase += fmt.Sprintf(" · 旧路径存在=%t", *o.OldExists)
	}
	if o.Errno != 0 && o.Exists == nil {
		d.Phase += fmt.Sprintf(" · errno=%d", o.Errno)
	}
	if c.Status == Fail && i.Step == "verify-rename" && c.ID == "meta.rename_recreate_old_visibility" && o.Phase == "rename/old" && o.Exists != nil && *o.Exists {
		d.Expected = "改名后旧路径应消失"
		d.Actual = "旧路径仍存在"
	}
	if c.ID == "meta.directory_tree_rename_visibility" && c.Status == Fail && i.Step == "verify-rename" && o.Phase == "rename" && len(d.Paths) > 0 {
		d.Expected = "旧目录树消失，新目录树与原清单一致"
		d.Actual = fmt.Sprintf("%d 项差异，首项 %s", len(d.Paths), d.Paths[0])
	}
	if c.ID != "meta.batch_namespace_visibility" || o.Phase != "mutate" || c.Status != Fail || (i.Step != "" && i.Step != "verify-mutate") {
		return d
	}
	if o.NamespaceOmitted > 0 {
		d.Gap = fmt.Sprintf("本轮有 %d 次调用超过明细记录上限，路径差异仍独立记录。", o.NamespaceOmitted)
	} else if len(o.Namespace) == 0 {
		d.Gap = "未记录逐次调用时间和 inode，无法判断旧路径指向的对象。"
	}
	if c.DefinitionSnapshot == nil {
		return d
	}
	params := c.DefinitionSnapshot.Parameters
	n, e1 := strconv.Atoi(params["rename_count"])
	total, e2 := strconv.Atoi(params["file_count"])
	if e1 != nil || e2 != nil || n <= 0 || total <= n {
		return d
	}
	renamed, deleted := 0, 0
	for _, m := range o.PathMismatches {
		s, kind, ok := strings.Cut(m, ":")
		if !ok || kind != "still-present" || !strings.HasPrefix(s, "original-") {
			continue
		}
		index, err := strconv.Atoi(strings.TrimPrefix(s, "original-"))
		if err != nil || index < 0 || index >= total {
			continue
		}
		if index < n {
			renamed++
		} else {
			deleted++
		}
	}
	if renamed+deleted > 0 {
		d.Expected = "改名及删除后，旧路径 Stat 应返回 ENOENT"
		d.Actual = fmt.Sprintf("旧路径 Stat 成功 · 改名组 %d/%d，删除组 %d/%d", renamed, n, deleted, total-n)
	}
	// An early content failure may have occurred before ReadDir.
	listed := o.Names != nil
	for _, op := range o.Namespace {
		if op.Op == "readdir" && op.Errno == 0 {
			listed = true
		}
	}
	if listed {
		seen := map[int]bool{}
		extra := 0
		for _, name := range o.Names {
			k, err := strconv.Atoi(strings.TrimPrefix(name, "new-"))
			if err != nil || k < 0 || k >= n || seen[k] || name != fmt.Sprintf("new-%02d", k) {
				extra++
				continue
			}
			seen[k] = true
		}
		d.Directory = fmt.Sprintf("随后 ReadDir 匹配新名 %d/%d，缺少 %d，多出或重复 %d", len(seen), n, n-len(seen), extra)
		if renamed+deleted == 0 && (extra > 0 || len(seen) != n) {
			d.Expected = fmt.Sprintf("ReadDir 仅列出 %d 个新名，每个一次", n)
			d.Actual = d.Directory
			d.Directory = ""
		}
	}
	return d
}
