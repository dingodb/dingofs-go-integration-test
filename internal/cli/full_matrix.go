package cli

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"dingofs-test/internal/regression"
	"dingofs-test/internal/report"
)

// A queue may execute many planned batches. The retained ledger, not the
// concatenation of controller snapshots, decides which phase owns each item.
func importFull(dir string) error {
	dir = filepath.Clean(dir)
	if (!strings.HasPrefix(dir, "results/") && !strings.HasPrefix(dir, "output/full-matrix/")) || !archivedPathAllowed(dir) || !targetName.MatchString(filepath.Base(dir)) {
		return fmt.Errorf("请指定 output/full-matrix 或历史 results 下的全量回归目录")
	}
	var plan regression.Plan
	if err := readRecord(filepath.Join(dir, "all.json"), &plan); err != nil {
		return err
	}
	if _, err := hex.DecodeString(plan.MatrixSHA256); err != nil || !targetName.MatchString(plan.EnvironmentID) || plan.Tasks < 1 || len(plan.MatrixSHA256) != 64 {
		return fmt.Errorf("全量计划无效")
	}
	readTime := func(name string) (time.Time, error) {
		p := filepath.Join(dir, name)
		if !archivedPathAllowed(p) {
			return time.Time{}, fmt.Errorf("缺少 %s", p)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return time.Time{}, err
		}
		return time.Parse(time.RFC3339, strings.TrimSpace(string(data)))
	}
	start, err := readTime("full.start")
	if err != nil {
		return err
	}
	end, err := readTime("full.end")
	if err != nil {
		return err
	}
	if !end.After(start) {
		return fmt.Errorf("全量执行时间无效")
	}
	file := filepath.Join(dir, "comparison.csv")
	if !archivedPathAllowed(file) {
		return fmt.Errorf("缺少全量结果清单")
	}
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return err
	}
	if len(rows) != plan.Tasks+1 || strings.TrimPrefix(strings.Join(rows[0], ","), "\ufeff") != "batch,source,suite,group,profile,case,scenario_id,phase,status,executed,reason" || len(rows[0]) != 11 {
		return fmt.Errorf("全量结果列或行数不匹配")
	}
	phases := map[string]bool{}
	matrix := report.FullMatrix{Start: start, End: end, Environment: plan.EnvironmentID, Matrix: plan.MatrixSHA256}
	if policy, err := os.ReadFile("configs/runs/release.yaml"); err == nil {
		matrix.ScopeVerified = plan.CheckReleaseScope(policy) == nil
	}
	// Old rounds may only be checked against a matching reviewed manifest.
	// Never substitute the current selection, or trust dispositions on their own.
	if !matrix.ScopeVerified && plan.MatchesHistoricalRelease() {
		matrix.ScopeVerified, matrix.ArchivedScope = true, true
	}
	for i, b := range plan.Batches {
		// Match the producer's path relative to configs, including suite subdirectories.
		source := b.Config
		if matrix.ArchivedScope && rows[1][1] == filepath.Base(plan.Batches[0].Config) {
			// Historical ledgers from before the suite split used basenames.
			source = filepath.Base(source)
		} else if filepath.IsAbs(source) {
			var err error
			source, err = filepath.Rel(filepath.Dir(filepath.Dir(plan.RunFile)), source)
			if err != nil || !filepath.IsLocal(source) {
				return fmt.Errorf("第 %d 批的配置路径无效", i+1)
			}
		}
		for _, t := range b.Tasks {
			n := len(matrix.Items) + 1
			key := []string{strconv.Itoa(i + 1), filepath.ToSlash(source), b.Suite, t.Group, t.Profile, t.Case, t.ScenarioID}
			if n >= len(rows) || !slices.Equal(rows[n][:7], key) || t.ScenarioID == "" {
				return fmt.Errorf("第 %d 项与全量计划不匹配", n)
			}
			row := rows[n]
			if !targetName.MatchString(row[7]) || !oneOf(row[8], "PASS", "FAIL", "OBSERVED", "INCONCLUSIVE", "BLOCKED") || !oneOf(row[9], "True", "False") || row[9] == "False" && row[8] != "BLOCKED" {
				return fmt.Errorf("第 %d 项结果无效", n)
			}
			phases[row[7]] = true
			started := row[9] == "True"
			matrix.Items = append(matrix.Items, report.MatrixItem{Definition: t.Definition, Contract: t.Contract, Disposition: t.Disposition, LedgerExecuted: &started, Batch: i + 1, Source: row[1], Suite: b.Suite, Group: t.Group, Profile: t.Profile, ID: t.Case, ScenarioID: t.ScenarioID, Phase: row[7], Status: report.Status(row[8]), Detail: diagnosticText(row[10])})
		}
	}
	if len(matrix.Items) != plan.Tasks {
		return fmt.Errorf("全量计划项数不一致")
	}
	files, err := filepath.Glob(filepath.Join(dir, "output/executions/*/*/execution.json"))
	if err != nil {
		return err
	}
	x := executionRecord{}
	var runs []string
	var later []executionRecord
	var quarantine string
	var quarantineAt time.Time
	builds := map[string]string{}
	seen := map[string]bool{}
	for _, file := range files {
		var phase executionRecord
		if !archivedPathAllowed(file) {
			return fmt.Errorf("无效阶段路径 %s", file)
		}
		if err := readRecord(file, &phase); err != nil {
			return err
		}
		if !phases[phase.Name] {
			if phase.Started.After(end) && phase.Finished.After(phase.Started) && slices.Equal(phase.Targets, []string{plan.EnvironmentID}) {
				later = append(later, phase)
			}
			continue
		}
		if seen[phase.Name] || !slices.Equal(phase.Targets, []string{plan.EnvironmentID}) || phase.Started.Before(start) || phase.Finished.IsZero() || phase.Finished.After(end.Add(time.Second)) {
			return fmt.Errorf("阶段 %s 与本轮不符", phase.Name)
		}
		seen[phase.Name] = true
		if quarantine != "" && matrix.RecoveredAt == nil {
			matrix.RecoveredAt = verifiedRecovery(dir, phase.Name, quarantine, plan.EnvironmentID, quarantineAt, phase.Started)
		}
		for _, b := range phase.Batches {
			if !clientRunID.MatchString(b.ID) || slices.Contains(runs, b.ID) {
				return fmt.Errorf("阶段批次编号无效或重复")
			}
			if report.WorkerSnapshot(filepath.Base(b.Source)) && clientRunID.MatchString(phase.ID) {
				b.Source = filepath.Join(dir, "output/regressions", phase.ID, filepath.Base(b.Source))
			} else {
				b.Source = filepath.Join(dir, "output/runs", b.ID, "report.json")
			}
			if !archivedPathAllowed(b.Source) {
				return fmt.Errorf("缺少批次 %s 的报告", b.ID)
			}
			var raw report.Report
			if err := readRecord(b.Source, &raw); err != nil {
				return err
			}
			if raw.RunID != b.ID || raw.ExecutionID != phase.ID || len(raw.Cases) != len(b.Cases) {
				return fmt.Errorf("批次 %s 与原始报告不符", b.ID)
			}
			if b.Resources == "QUARANTINED" {
				quarantine, quarantineAt = b.ID, raw.FinishedAt
				matrix.RecoveredAt = nil
			}
			builds[b.ID] = raw.RunnerSHA256
			matrix.AddRun(raw)
			b.Attempt = phase.Name
			for j, c := range b.Cases {
				if c.Status == report.Skip {
					continue
				}
				matched := false
				for k := range matrix.Items {
					t := &matrix.Items[k]
					if t.Phase != phase.Name || t.ID != c.ID || t.Profile != c.Profile || !(c.Group == t.Group || strings.HasSuffix(c.Group, "-"+t.Group)) {
						continue
					}
					original := raw.Cases[j]
					if matched || t.Run != "" || c.Status != t.Status || original.ID != c.ID || original.Status != c.Status || original.ScenarioID != t.ScenarioID || original.GroupID != c.Group || original.EnvironmentProfile != c.Profile {
						return fmt.Errorf("批次 %s 用例 %s 的结果重复或冲突", b.ID, c.ID)
					}
					if !*t.LedgerExecuted && original.Executed() {
						return fmt.Errorf("%s 的步骤已启动，清单却标记为未启动", t.ID)
					}
					t.Run, t.Number = b.ID, j+1
					matched = true
				}
				if !matched {
					return fmt.Errorf("批次 %s 含清单外用例 %s", b.ID, c.ID)
				}
			}
			x.Batches = append(x.Batches, b)
			runs = append(runs, b.ID)
		}
	}
	if len(seen) != len(phases) || len(runs) == 0 {
		return fmt.Errorf("全量阶段证据不完整")
	}
	for _, t := range matrix.Items {
		if t.Run == "" && (t.Status != report.Blocked || *t.LedgerExecuted) {
			return fmt.Errorf("缺少 %s 的执行证据", t.ID)
		}
		item := taskRecord{ScenarioID: t.ScenarioID, Executed: t.LedgerExecuted != nil && *t.LedgerExecuted, ID: t.ID, Group: t.Group, Profile: t.Profile, Status: t.Status, Reason: t.Detail}
		for _, b := range x.Batches {
			if b.ID == t.Run {
				c := b.Cases[t.Number-1]
				item.Step, item.Actor, item.Check, item.Expected, item.Actual = c.Step, c.Actor, c.Check, c.Expected, c.Actual
				if c.Reason != "" {
					item.Reason = c.Reason
				}
				break
			}
		}
		x.Final = append(x.Final, item)
	}
	hash := sha256.Sum256([]byte("full-matrix/" + strings.Join(runs, "/")))
	matrix.ID = fmt.Sprintf("%x", hash[:16])
	matrix.Label = filepath.Base(dir)
	x.executionSummary = freshSummary(matrix.ID, "full-matrix", start)
	x.Runs = runs
	x.Name = "全量回归 · " + matrix.Label
	x.Imported = true
	x.Planned = len(plan.Batches)
	x.target(plan.EnvironmentID)
	x.Finished = end
	x.conclude(0)
	x.Gate = matrix.Gate()
	x.RecoveredAt = matrix.RecoveredAt
	matrix.Resources = x.Resources
	for _, phase := range later {
		for _, b := range phase.Batches {
			x.linkFollowup(dir, phase.ID, b.ID, builds, &matrix)
		}
	}
	// A merged ledger has no single controller exit code. Preserve resource
	// incidents separately from the test verdict, including after a resume.
	x.Code = -1
	matrix.Verdict, matrix.TestVerdict = x.Verdict, x.Test
	if x.Resources == "QUARANTINED" {
		if x.RecoveredAt != nil {
			x.problem("阶段曾隔离，" + x.RecoveredAt.In(chinaTime).Format("2006-01-02 15:04:05") + " 核验锁已恢复，保留原始异常。")
		} else {
			x.problem("阶段曾隔离，未关联恢复凭证。")
		}
	}
	return withCatalogLock(func() error {
		if err := x.write(); err != nil {
			return err
		}
		if err := saveRecord(x.Dir(), "full-matrix.json", matrix); err != nil {
			return err
		}
		return writeExecutionIndex()
	})
}

// Only accept a recorded ready transition for the exact quarantined owner.
// This is historical evidence, not a live assessment of the cluster.
func verifiedRecovery(dir, phase, owner, env string, after, before time.Time) *time.Time {
	var lock struct {
		Environment string `json:"environment_id"`
		Owner       struct {
			Run string `json:"run_id"`
		}
		Status  string
		Held    *bool
		Updated time.Time
	}
	if after.IsZero() || readRecord(filepath.Join(dir, phase+".pre"), &lock) != nil || lock.Held == nil || *lock.Held || lock.Status != "ready" || lock.Owner.Run != owner || lock.Environment != env || !lock.Updated.After(after) || lock.Updated.After(before) {
		return nil
	}
	return &lock.Updated
}

// Link a later, narrower check in this round's private output directory only
// if every case uniquely identifies a source item on the same runner build.
// These links never participate in the original counts or controller verdict.
func (x *executionRecord) linkFollowup(dir, execID, id string, builds map[string]string, m *report.FullMatrix) {
	if !clientRunID.MatchString(id) || !clientRunID.MatchString(execID) || slices.Contains(x.Runs, id) || x.FollowupSources[id] != "" {
		return
	}
	file := filepath.Join(dir, "output/runs", id, "report.json")
	var r report.Report
	if !archivedPathAllowed(file) || readRecord(file, &r) != nil || r.RunID != id || r.ExecutionID != execID || r.RunEnvironment != m.Environment || r.RunnerSHA256 == "" || !r.StartedAt.After(m.End) || !r.FinishedAt.After(r.StartedAt) || len(r.Cases) == 0 || len(r.Cases) >= len(m.Items) {
		return
	}
	indices := make([]int, 0, len(r.Cases))
	for _, c := range r.Cases {
		if !c.Executed() {
			return
		}
		match := -1
		for j, t := range m.Items {
			if t.ScenarioID != c.ScenarioID || t.ID != c.ID || t.Profile != c.EnvironmentProfile || builds[t.Run] != r.RunnerSHA256 {
				continue
			}
			if match != -1 {
				return
			}
			match = j
		}
		if match < 0 {
			return
		}
		indices = append(indices, match)
	}
	if x.FollowupSources == nil {
		x.FollowupSources = map[string]string{}
	}
	x.FollowupSources[id] = file
	for n, i := range indices {
		item := &m.Items[i]
		item.Followups = append(item.Followups, report.MatrixFollowup{Run: id, Number: n + 1, Status: r.Cases[n].Status, At: r.StartedAt})
	}
}
