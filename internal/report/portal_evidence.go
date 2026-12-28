package report

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Only the listed fields are safe to project from effective_groups. In particular
// a raw client definition can contain a credential path or an adapter command.
type portalClient struct {
	Role, Profile string
	Policy        *portalPolicy `json:",omitempty"`
}

type portalPolicy struct {
	CacheStore, CacheGroup                              string
	EnableCache, EnableStage, Writeback, FillGroupCache *bool
}

func (g *portalGroup) configuration(raw json.RawMessage) {
	var config struct {
		ConsistencyWindow time.Duration
		Clients           []struct{ Role, Profile string }
		Profiles          map[string]*portalPolicy
	}
	if len(raw) == 0 || json.Unmarshal(raw, &config) != nil {
		return
	}
	g.Window = config.ConsistencyWindow.Milliseconds()
	for _, client := range config.Clients {
		g.Clients = append(g.Clients, portalClient{client.Role, client.Profile, config.Profiles[client.Profile]})
	}
}

// Elapsed is relative to the start of the observation phase. An observed
// mismatch does not establish the cause or the duration of an outage.
type portalObservation struct {
	StartMillis       float64              `json:",omitempty"`
	Length            int                  `json:",omitempty"`
	Digest            string               `json:",omitempty"`
	Namespace         []NamespaceOperation `json:",omitempty"`
	Diagnosis         *Diagnosis           `json:",omitempty"`
	Phase             string
	Millis            float64
	Attempt, Errno    int
	Exists, OldExists *bool
	Mismatches        []string
	Total             int
}

type portalMount struct {
	BeforeWriter, AfterWriter, BeforeReader, AfterReader ClientLifecycleIdentity
	Policy, Directory                                    string
	StageBefore, StageAfter                              *uint64
}

type portalPath struct {
	Layer, Status, Measurement, Reason string
}

func (t *portalTask) addEvidence(c CaseResult) {
	t.PublicationMillis = c.PublicationWindow.Milliseconds()
	t.CTOPolicy = c.CTOPolicy
	t.CTOExpiryControls = c.CTOExpiryControls
	t.CacheBoundaries = c.CacheBoundaries
	if c.RenameBoundary != nil {
		t.RenameWindowMillis = int64(c.RenameBoundary.WindowS) * 1000
	}
	if c.DefinitionSnapshot != nil {
		t.Description = c.DefinitionSnapshot.Description
	}
	if m := c.Remount; m != nil {
		directory := ""
		if m.CacheBefore != "" && m.CacheAfter != "" {
			directory = "目录路径已更换"
			if m.CacheBefore == m.CacheAfter {
				directory = "沿用原目录路径"
			}
		}
		t.Mount = &portalMount{m.BeforeWriter, m.AfterWriter, m.BeforeReader, m.AfterReader, m.CacheMode, directory, m.StageBefore, m.StageAfter}
	}
	for _, o := range c.Observations {
		t.Observations = append(t.Observations, portalObservation{
			StartMillis: millis(o.RoundStartedElapsed), Length: o.Length, Digest: o.Digest, Namespace: o.Namespace, Phase: o.Phase, Millis: millis(o.Elapsed), Attempt: o.Attempt, Errno: o.Errno,
			Exists: o.Exists, OldExists: o.OldExists, Mismatches: o.PathMismatches[:min(8, len(o.PathMismatches))], Total: len(o.PathMismatches),
		})
	}
	if n := len(t.Observations); n > 0 {
		t.Observations[n-1].Diagnosis = c.Diagnosis()
	}
	if t.Issue != nil {
		i := t.Issue
		t.Finding = i.Reason
		// A boolean check may omit the specific attribute or offset recorded
		// by its step. Preserve both the step detail and the raw assertion.
		for _, step := range c.StepExecutions {
			if step.ID == i.Step && step.Detail != "" && step.Status != "PASS" && step.Status != "NOT_RUN" {
				t.Finding = step.Detail
				break
			}
		}
	}
	add := func(layer, status, measure, reason string) {
		t.Paths = append(t.Paths, portalPath{layer, status, measure, reason})
	}
	if v := c.CachePath; v != nil {
		layer := "远程缓存"
		if v.Status == "PASS" && strings.HasPrefix(v.Reason, "no client cache path observed") && v.Hits == 0 && v.Misses == 0 && v.RemoteBytes == 0 && v.LocalBytes == 0 {
			layer = "已绕过客户端缓存"
		}
		add(layer, string(v.Status), fmt.Sprintf("命中 %d · 未命中 %d · 远程 %d B · 本地 %d B", v.Hits, v.Misses, v.RemoteBytes, v.LocalBytes), v.Reason)
	}
	if v := c.LocalCachePath; v != nil {
		add("本地读取", string(v.Status), fmt.Sprintf("加载 %d B · 远程 %d B", v.LoadBytes, v.RemoteBytes), v.Reason)
	}
	if v := c.WritePlacementPath; v != nil {
		add("写入落点", string(v.Status), fmt.Sprintf("暂存 %d B", v.StageBytes), v.Reason)
	}
	if v := c.LocalWritePath; v != nil {
		add("本地写回", string(v.Status), fmt.Sprintf("暂存 %d B · 远程写入 %d B", v.StageBytes, v.RemotePutBytes), v.Reason)
	}
	if v := c.ObjectReadPath; v != nil {
		add("对象读取", string(v.Status), fmt.Sprintf("GET %d B", v.GetBytes), v.Reason)
	}
	if v := c.ObjectWritePath; v != nil {
		add("对象写入", string(v.Status), fmt.Sprintf("PUT %d B", v.PutBytes), v.Reason)
	}
}

// Imported reports are untrusted. Allow only the runner's read-only replay
// grammar, as arguments, never a command supplied by the report.
var planValue = regexp.MustCompile(`^[\pL\pN./_:@=+,][\pL\pN./_:@=+, -]*$`)

func previewArgs(args []string) []string {
	if len(args) < 6 || len(args)%2 != 0 || args[0] != "plan" || args[1] != "--dry-run" || args[2] != "--failed-from" {
		return nil
	}
	seen := map[string]bool{}
	for i := 2; i < len(args); i += 2 {
		k, v := args[i], args[i+1]
		switch k {
		case "--failed-from", "--run-file", "--config", "--suite", "--mount", "--tag", "--environment-profile", "--client-profile", "--environment", "--case", "--output", "--seed", "--fsync-execution", "--timeout":
		default:
			return nil
		}
		if seen[k] && k != "--client-profile" || !planValue.MatchString(v) || strings.Contains(v, "/view/") {
			return nil
		}
		seen[k] = true
	}
	if !seen["--run-file"] && !seen["--config"] && !seen["--mount"] {
		return nil
	}
	return args
}

func mountSummary(role string, before, after ClientLifecycleIdentity) string {
	if before.MountID == 0 || after.MountID == 0 {
		return role + "挂载编号未完整记录"
	}
	s := fmt.Sprintf("%s挂载 %d → %d", role, before.MountID, after.MountID)
	if before.PID != 0 && after.PID != 0 && (before.PID != after.PID || before.StartToken != after.StartToken) {
		s += fmt.Sprintf("（PID %d → %d）", before.PID, after.PID)
	}
	return s
}
