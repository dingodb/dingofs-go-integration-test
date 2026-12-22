// Package acceptance reconciles saved cluster reports with the current case catalog.
package acceptance

import (
	"crypto/sha256"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/config"
	"dingofs-test/internal/evidence"
	results "dingofs-test/internal/report"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

type CoverageStatus string

const (
	StatusPass         CoverageStatus = "PASS"
	StatusFail         CoverageStatus = "FAIL"
	StatusInconclusive CoverageStatus = "INCONCLUSIVE"
	StatusUnexecuted   CoverageStatus = "UNEXECUTED"
)

type GapReason string

const (
	GapNone           GapReason = ""
	GapOldVersionOnly GapReason = "OLD_VERSION_ONLY"
	GapNeverExecuted  GapReason = "NEVER_EXECUTED"
)

type Definition struct {
	ID             string `json:"id"`
	Name           string `json:"name,omitempty"`
	Version        int    `json:"version"`
	SHA256         string `json:"sha256"`
	ContractSHA256 string `json:"contract_sha256,omitempty"`
}

type Evidence struct {
	Status         string `json:"status"`
	Version        int    `json:"case_definition_version,omitempty"`
	SHA256         string `json:"case_definition_sha256,omitempty"`
	ContractSHA256 string `json:"case_contract_sha256,omitempty"`
	ReportPath     string `json:"report_path"`
	GroupID        string `json:"group_id,omitempty"`
	RunID          string `json:"run_id,omitempty"`
}

type ScanIssue struct {
	Path  string `json:"path"`
	Error string `json:"error"`
}

type FormalGroup struct {
	ID     string   `json:"id"`
	Source string   `json:"source"`
	Cases  []string `json:"cases"`
	Order  int      `json:"-"`
}

type CaseRow struct {
	Definition   Definition     `json:"definition"`
	Status       CoverageStatus `json:"status"`
	GapReason    GapReason      `json:"gap_reason,omitempty"`
	Risk         []string       `json:"risk,omitempty"`
	FormalGroups []FormalGroup  `json:"formal_groups,omitempty"`
	Evidence     []Evidence     `json:"evidence,omitempty"`
}

type Summary struct {
	Total          int `json:"total"`
	Pass           int `json:"pass"`
	Fail           int `json:"fail"`
	Inconclusive   int `json:"inconclusive"`
	Unexecuted     int `json:"unexecuted"`
	OldVersionOnly int `json:"old_version_only"`
	NeverExecuted  int `json:"never_executed"`
}

type Ledger struct {
	GeneratedAt string      `json:"generated_at"`
	Summary     Summary     `json:"summary"`
	Cases       []CaseRow   `json:"cases"`
	ScanIssues  []ScanIssue `json:"scan_issues,omitempty"`
}

type Provenance struct {
	CatalogSHA256    string `json:"catalog_sha256"`
	ReportSetSHA256  string `json:"report_set_sha256"`
	SourceTreeSHA256 string `json:"source_tree_sha256"`
	ProgramSHA256    string `json:"program_sha256,omitempty"`
	BatchSHA256      string `json:"batch_sha256"`
	BatchSource      string `json:"batch_source"`
	EnvironmentPath  string `json:"environment_path"`
	BatchGroupCount  int    `json:"batch_group_count"`
}
type rankedGroup struct {
	g     FormalGroup
	score int
	risk  bool
}

func Build(root string) (Ledger, error) {
	evidence, issues, err := scanReports(root)
	if err != nil {
		return Ledger{}, err
	}
	groups, err := loadFormalGroups(root)
	if err != nil {
		return Ledger{}, err
	}
	byCase := map[string][]FormalGroup{}
	for _, group := range groups {
		for _, id := range group.Cases {
			byCase[id] = append(byCase[id], group)
		}
	}
	catalog := cases.Catalog()
	ledger := Ledger{GeneratedAt: time.Now().UTC().Format(time.RFC3339), ScanIssues: issues, Cases: make([]CaseRow, 0, len(catalog))}
	for _, testCase := range catalog {
		if !isAcceptanceCase(testCase) {
			continue
		}
		definition := Definition{ID: testCase.ID, Name: testCase.Definition.Name, Version: testCase.Definition.Version, SHA256: testCase.DefinitionDigest, ContractSHA256: testCase.ContractDigest}
		status, reason := classify(definition, evidence[testCase.ID])
		row := CaseRow{Definition: definition, Status: status, GapReason: reason, Risk: riskReasons(testCase.ID, cases.QueryTags(testCase.Definition)), FormalGroups: byCase[testCase.ID], Evidence: evidence[testCase.ID]}
		sort.Slice(row.FormalGroups, func(i, j int) bool {
			if row.FormalGroups[i].Source != row.FormalGroups[j].Source {
				return row.FormalGroups[i].Source < row.FormalGroups[j].Source
			}
			return row.FormalGroups[i].ID < row.FormalGroups[j].ID
		})
		ledger.Cases = append(ledger.Cases, row)
		switch status {
		case StatusPass:
			ledger.Summary.Pass++
		case StatusFail:
			ledger.Summary.Fail++
		case StatusInconclusive:
			ledger.Summary.Inconclusive++
		case StatusUnexecuted:
			ledger.Summary.Unexecuted++
		}
		if reason == GapOldVersionOnly {
			ledger.Summary.OldVersionOnly++
		}
		if reason == GapNeverExecuted {
			ledger.Summary.NeverExecuted++
		}
	}
	ledger.Summary.Total = len(ledger.Cases)
	if err := invalidAccounting(ledger.Summary.Total, ledger.Summary.Pass, ledger.Summary.Fail, ledger.Summary.Inconclusive, ledger.Summary.Unexecuted); err != nil {
		return Ledger{}, err
	}
	return ledger, nil
}

func isAcceptanceCase(testCase cases.Case) bool {
	for _, tag := range cases.QueryTags(testCase.Definition) {
		if tag == "diagnostic" {
			return false
		}
	}
	return true
}

func loadFormalGroups(root string) ([]FormalGroup, error) {
	paths, err := config.FormalSuiteFiles(root)
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)
	out := []FormalGroup{}
	for _, path := range paths {
		doc, err := readSuiteTree(path, filepath.Join(root, config.FormalSuiteEnvironment(path)))
		if err != nil {
			return nil, err
		}
		var formal struct {
			Groups yaml.Node `yaml:"groups"`
		}
		if err := doc.Decode(&formal); err != nil {
			return nil, err
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		for i := 0; i+1 < len(formal.Groups.Content); i += 2 {
			name := formal.Groups.Content[i].Value
			var view struct {
				Cases []string `yaml:"cases"`
			}
			node := formal.Groups.Content[i+1]
			if err = node.Decode(&view); err != nil {
				return nil, err
			}
			out = append(out, FormalGroup{ID: name, Source: rel, Cases: view.Cases, Order: i / 2})
		}
	}
	return out, nil
}

func riskReasons(id string, tags []string) []string {
	text := strings.ToLower(id + " " + strings.Join(tags, " "))
	rules := []struct{ needle, label string }{{"remount", "remount"}, {"crash", "fault"}, {"fault", "fault"}, {"cache", "cache-lifecycle"}, {"cleanup", "cleanup"}, {"delete", "cleanup"}, {"unlink", "cleanup"}}
	out := []string{}
	seen := map[string]bool{}
	for _, r := range rules {
		if strings.Contains(text, r.needle) && !seen[r.label] {
			seen[r.label] = true
			out = append(out, r.label)
		}
	}
	return out
}

func casePriority(row CaseRow) int {
	switch {
	case row.GapReason == GapNeverExecuted:
		return 0
	case row.GapReason == GapOldVersionOnly:
		return 1
	case row.Status == StatusFail:
		return 2
	case row.Status == StatusInconclusive:
		return 3
	default:
		return 4
	}
}

func selectBatch(ledger Ledger, limit int) (string, []string, error) {
	if limit < 10 {
		limit = 10
	}
	if limit > 20 {
		limit = 20
	}
	rows := map[string]CaseRow{}
	for _, r := range ledger.Cases {
		rows[r.Definition.ID] = r
	}
	groupsBySource := map[string][]FormalGroup{}
	for _, r := range ledger.Cases {
		for _, g := range r.FormalGroups {
			groupsBySource[g.Source] = append(groupsBySource[g.Source], g)
		}
	}
	bestSource := ""
	best := []rankedGroup{}
	for source, groups := range groupsBySource {
		uniq := map[string]FormalGroup{}
		for _, g := range groups {
			uniq[g.ID] = g
		}
		list := []rankedGroup{}
		for _, g := range uniq {
			s := 4
			risk := false
			for _, id := range g.Cases {
				row := rows[id]
				if casePriority(row) < s {
					s = casePriority(row)
				}
				risk = risk || len(row.Risk) > 0
			}
			if s < 4 {
				list = append(list, rankedGroup{g, s, risk})
			}
		}
		sort.Slice(list, func(i, j int) bool {
			if list[i].score != list[j].score {
				return list[i].score < list[j].score
			}
			if list[i].risk != list[j].risk {
				return list[i].risk
			}
			return list[i].g.ID < list[j].g.ID
		})
		if len(list) < 10 {
			continue
		}
		if len(list) > limit {
			list = list[:limit]
		}
		if bestSource == "" || rankedLess(list, best) || (!rankedLess(best, list) && source < bestSource) {
			bestSource, best = source, list
		}
	}
	if bestSource == "" {
		return "", nil, fmt.Errorf("no formal suite source has at least 10 gap groups")
	}
	ids := make([]string, len(best))
	sort.Slice(best, func(i, j int) bool { return best[i].g.Order < best[j].g.Order })
	for i, r := range best {
		ids[i] = r.g.ID
	}
	return bestSource, ids, nil
}

func rankedLess(a, b []rankedGroup) bool {
	for i := 0; i < len(a) && i < len(b); i++ {
		if a[i].score != b[i].score {
			return a[i].score < b[i].score
		}
		if a[i].risk != b[i].risk {
			return a[i].risk
		}
	}
	return len(a) > len(b)
}

func WriteArtifacts(root, out string, ledger Ledger, limit int) error {
	return writeArtifacts(root, out, ledger, limit, "")
}

func WriteArtifactsWithProgram(root, out string, ledger Ledger, limit int, program string) error {
	return writeArtifacts(root, out, ledger, limit, program)
}

func writeArtifacts(root, out string, ledger Ledger, limit int, program string) error {
	var err error
	root, err = filepath.Abs(root)
	if err != nil {
		return err
	}
	out, err = filepath.Abs(out)
	if err != nil {
		return err
	}
	source, groups, err := selectBatch(ledger, limit)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(out, 0755); err != nil {
		return err
	}
	batch, err := renderBatch(root, source, groups)
	if err != nil {
		return err
	}
	ledgerJSON, err := json.MarshalIndent(ledger, "", "  ")
	if err != nil {
		return err
	}
	ledgerJSON = append(ledgerJSON, '\n')
	reference := config.FormalSuiteEnvironment(filepath.Join(root, filepath.FromSlash(source)))
	markdown := renderMarkdown(ledger, source, reference, groups)
	catalogHash := sha256.Sum256(catalogBytes(ledger))
	reportHash, err := reportSetHash(root, ledger)
	if err != nil {
		return err
	}
	treeHash, err := sourceTreeHash(root)
	if err != nil {
		return err
	}
	batchHash := sha256.Sum256(batch)
	p := Provenance{CatalogSHA256: fmt.Sprintf("%x", catalogHash), ReportSetSHA256: reportHash, SourceTreeSHA256: treeHash, BatchSHA256: fmt.Sprintf("%x", batchHash), BatchSource: source, EnvironmentPath: reference, BatchGroupCount: len(groups)}
	if program != "" {
		raw, e := os.ReadFile(program)
		if e != nil {
			return e
		}
		sum := sha256.Sum256(raw)
		p.ProgramSHA256 = fmt.Sprintf("%x", sum)
	}
	provenance, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	provenance = append(provenance, '\n')
	for name, data := range map[string][]byte{"ledger.json": ledgerJSON, "ledger.md": []byte(markdown), "batch-01.yaml": batch, "provenance.json": provenance} {
		if err = atomicWrite(filepath.Join(out, name), data); err != nil {
			return err
		}
	}
	return nil
}

func readSuiteTree(path, environment string) (*yaml.Node, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var node yaml.Node
	if err := yaml.Unmarshal(raw, &node); err != nil {
		return nil, err
	}
	if len(node.Content) != 1 {
		return nil, fmt.Errorf("empty suite %s", path)
	}
	root := node.Content[0]
	var header struct {
		Version int `yaml:"version"`
	}
	if err := root.Decode(&header); err != nil {
		return nil, err
	}
	if _, err := config.ExpandSuiteRuns(root, path); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if header.Version == 4 {
		resolved, err := config.ValidateFile(path, environment)
		if err != nil {
			return nil, err
		}
		for i := 0; i < len(root.Content); i += 2 {
			if root.Content[i].Value != "groups" {
				continue
			}
			groups := root.Content[i+1]
			for j := 0; j < len(groups.Content); j += 2 {
				g := groups.Content[j+1]
				for k := 0; k < len(g.Content); k += 2 {
					if g.Content[k].Value == "cases" {
						if err := g.Content[k+1].Encode(resolved.Required[groups.Content[j].Value]); err != nil {
							return nil, err
						}
					}
				}
			}
		}
	}
	return root, nil
}

// Embed the validated source mappings so an exported batch can move outside the repository.
func inlineSharedProfiles(path string, doc *yaml.Node) error {
	var inline *yaml.Node
	refIndex := -1
	for i := 0; i < len(doc.Content); i += 2 {
		switch doc.Content[i].Value {
		case "profiles":
			inline = doc.Content[i+1]
		case "profile_files":
			refIndex = i
		}
	}
	if refIndex < 0 {
		return nil
	}
	var refs []string
	if err := doc.Content[refIndex+1].Decode(&refs); err != nil {
		return err
	}
	if inline == nil {
		inline = &yaml.Node{Kind: yaml.MappingNode}
		doc.Content[refIndex].Value = "profiles"
		doc.Content[refIndex+1] = inline
	} else {
		doc.Content = append(doc.Content[:refIndex], doc.Content[refIndex+2:]...)
	}
	seen := map[string]bool{}
	for i := 0; i < len(inline.Content); i += 2 {
		seen[inline.Content[i].Value] = true
	}
	for _, ref := range refs {
		raw, err := config.ReadProfileFile(path, ref)
		if err != nil {
			return err
		}
		var shared struct {
			Profiles yaml.Node `yaml:"profiles"`
		}
		if err := yaml.Unmarshal(raw, &shared); err != nil {
			return err
		}
		for i := 0; i < len(shared.Profiles.Content); i += 2 {
			name := shared.Profiles.Content[i].Value
			if seen[name] {
				return fmt.Errorf("duplicate profile %q in %s", name, path)
			}
			seen[name] = true
		}
		inline.Content = append(inline.Content, shared.Profiles.Content...)
	}
	return nil
}

func renderMarkdown(l Ledger, source, reference string, groups []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 40 集群 %d 用例验收账本\n\n当前定义覆盖：**%d = %d PASS + %d FAIL + %d INCONCLUSIVE + %d 未执行**。其中仅旧版本证据 %d，从未执行/无有效证据 %d。\n\n", l.Summary.Total, l.Summary.Total, l.Summary.Pass, l.Summary.Fail, l.Summary.Inconclusive, l.Summary.Unexecuted, l.Summary.OldVersionOnly, l.Summary.NeverExecuted)
	b.WriteString("> 当前证据须匹配用例 ID 和定义版本。有执行契约摘要的用例按契约 SHA-256 匹配，其他用例按定义 SHA-256 匹配。两者均须提供原始定义摘要。缺少契约摘要的迁移前报告，仅当原始定义摘要和当前执行契约均命中冻结迁移记录时可复用。报告没有可靠执行时间，因此多个当前结果按 FAIL > INCONCLUSIVE > PASS 保守聚合。历史报告未记录统一程序哈希，当前 PASS 不能单独证明完整当前源码基线。\n\n")
	fmt.Fprintf(&b, "## 第一批补验\n\n来源：`%s`；Group 数：%d；执行环境：`%s`。执行前必须构建并记录程序 SHA-256，持有所选环境的环境锁；任一失败后停止该批并完成资源清理审计。\n\n", source, len(groups), reference)
	for _, g := range groups {
		fmt.Fprintf(&b, "- `%s`\n", g)
	}
	b.WriteString("\n## 覆盖明细\n\n| Case | 当前定义 | 当前状态 | 缺口 | 风险 | 正式 Group | 历史证据路径 |\n| --- | --- | --- | --- | --- | --- | --- |\n")
	for _, r := range l.Cases {
		refs := []string{}
		for _, g := range r.FormalGroups {
			refs = append(refs, g.Source+"/"+g.ID)
		}
		paths := []string{}
		seen := map[string]bool{}
		for _, evidence := range r.Evidence {
			if !seen[evidence.ReportPath] {
				seen[evidence.ReportPath] = true
				paths = append(paths, "`"+evidence.ReportPath+"`")
			}
		}
		fingerprints := fmt.Sprintf("v%d `%s`", r.Definition.Version, r.Definition.SHA256)
		if r.Definition.ContractSHA256 != "" {
			fingerprints += "<br>契约 `" + r.Definition.ContractSHA256 + "`"
		}
		fmt.Fprintf(&b, "| `%s` | %s | %s | %s | %s | %s | %s |\n", r.Definition.ID, fingerprints, r.Status, r.GapReason, strings.Join(r.Risk, ", "), strings.Join(refs, "<br>"), strings.Join(paths, "<br>"))
	}
	if len(l.ScanIssues) > 0 {
		b.WriteString("\n## 扫描问题\n\n")
		for _, i := range l.ScanIssues {
			fmt.Fprintf(&b, "- `%s`: %s\n", i.Path, i.Error)
		}
	}
	return b.String()
}

func catalogBytes(l Ledger) []byte {
	var b strings.Builder
	for _, r := range l.Cases {
		fmt.Fprintf(&b, "%s\t%d\t%s", r.Definition.ID, r.Definition.Version, r.Definition.SHA256)
		if r.Definition.ContractSHA256 != "" {
			fmt.Fprintf(&b, "\t%s", r.Definition.ContractSHA256)
		}
		b.WriteByte('\n')
	}
	return []byte(b.String())
}
func reportSetHash(root string, l Ledger) (string, error) {
	paths := map[string]bool{}
	for _, r := range l.Cases {
		for _, e := range r.Evidence {
			paths[e.ReportPath] = true
		}
	}
	for _, i := range l.ScanIssues {
		paths[i.Path] = true
	}
	names := make([]string, 0, len(paths))
	for p := range paths {
		names = append(names, p)
	}
	sort.Strings(names)
	h := sha256.New()
	for _, p := range names {
		raw, e := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
		if e != nil {
			return "", e
		}
		sum := sha256.Sum256(raw)
		fmt.Fprintf(h, "%s\t%x\n", p, sum)
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
func sourceTreeHash(root string) (string, error) {
	h := sha256.New()
	paths := []string{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			if d.Name() == ".git" || d.Name() == ".superpowers" || d.Name() == "output" || d.Name() == ".archive" {
				return filepath.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		slash := filepath.ToSlash(rel)
		embeddedReport := strings.HasPrefix(slash, "internal/report/") && strings.HasSuffix(slash, ".tmpl")
		embeddedTemplates := strings.HasPrefix(slash, "configs/environments/templates/") && strings.HasSuffix(slash, ".conf")
		if embeddedReport || embeddedTemplates || strings.HasSuffix(slash, ".go") || slash == "go.mod" || slash == "go.sum" || strings.HasPrefix(slash, "internal/cases/definitions/") || strings.HasPrefix(slash, "configs/suites/") || strings.HasPrefix(slash, "configs/profiles/") {
			paths = append(paths, path)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	sort.Strings(paths)
	for _, p := range paths {
		raw, e := os.ReadFile(p)
		if e != nil {
			return "", e
		}
		rel, _ := filepath.Rel(root, p)
		sum := sha256.Sum256(raw)
		fmt.Fprintf(h, "%s\t%x\n", filepath.ToSlash(rel), sum)
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
func atomicWrite(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func classify(current Definition, evidence []Evidence) (CoverageStatus, GapReason) {
	matching := make([]Evidence, 0, len(evidence))
	for _, item := range evidence {
		if current.matches(item) {
			matching = append(matching, item)
		}
	}
	if len(matching) == 0 {
		if len(evidence) > 0 {
			return StatusUnexecuted, GapOldVersionOnly
		}
		return StatusUnexecuted, GapNeverExecuted
	}
	status := StatusPass
	for _, item := range matching {
		switch item.Status {
		case "FAIL":
			return StatusFail, GapNone
		case "PASS":
		default:
			status = StatusInconclusive
		}
	}
	return status, GapNone
}

func (d Definition) matches(e Evidence) bool {
	if e.Version != d.Version || e.SHA256 == "" {
		return false
	}
	if d.ContractSHA256 != "" {
		if e.ContractSHA256 != "" {
			return e.ContractSHA256 == d.ContractSHA256
		}
		prior, ok := preExpectDefinitions[d.ID]
		return ok && e.SHA256 == prior.source && d.ContractSHA256 == prior.contract
	}
	return e.SHA256 == d.SHA256
}

type rawReport struct {
	SchemaVersion     int    `json:"SchemaVersion"`
	RunID             string `json:"RunID"`
	EnvironmentSource struct {
		Path string `json:"path"`
	} `json:"environment_source"`
	Environment map[string]string `json:"Environment"`
	Cases       []struct {
		ID             string `json:"ID"`
		Status         string `json:"Status"`
		Version        int    `json:"case_definition_version"`
		SHA256         string `json:"case_definition_sha256"`
		ContractSHA256 string `json:"case_contract_sha256"`
		GroupID        string `json:"GroupID"`
	} `json:"Cases"`
}

func scanReports(root string) (map[string][]Evidence, []ScanIssue, error) {
	paths := []string{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() && (entry.Name() == ".git" || entry.Name() == ".superpowers") {
			return filepath.SkipDir
		}
		if !entry.IsDir() && entry.Name() == "report.json" {
			paths = append(paths, path)
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	sort.Strings(paths)
	out := map[string][]Evidence{}
	issues := []ScanIssue{}
	for _, path := range paths {
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return nil, nil, err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, nil, err
		}
		var report rawReport
		if err = json.Unmarshal(raw, &report); err != nil {
			if malformedReportLooksCluster40(filepath.ToSlash(rel), raw) {
				issues = append(issues, ScanIssue{Path: filepath.ToSlash(rel), Error: err.Error()})
			}
			continue
		}
		if !reportLooksCluster40(filepath.ToSlash(rel), report, raw) {
			continue
		}
		if report.SchemaVersion >= 3 {
			// Current archives contain the full step ledger and ownership records.
			// Keep older reports under their existing migration rules.
			var r results.Report
			if err := json.Unmarshal(raw, &r); err != nil || len(r.Cases) != len(report.Cases) {
				issues = append(issues, ScanIssue{Path: filepath.ToSlash(rel), Error: "invalid structured execution evidence"})
				continue
			}
			if r.Environment["draft_case"] != "" {
				continue
			}
			released := evidence.Released(r, r.RunEnvironment)
			for i, c := range r.Cases {
				if c.Status != results.Pass {
					continue
				}
				tc, ok := cases.Lookup(c.ID)
				if !ok || c.CaseContractSHA256 != tc.ContractDigest {
					continue
				}
				problem := evidence.Verdict(r, c)
				if problem == nil && (!released || r.FinishedAt.IsZero() || r.Cancelled) {
					problem = fmt.Errorf("incomplete run or unverified release")
				}
				if problem != nil {
					report.Cases[i].Status = string(results.Inconclusive)
					issues = append(issues, ScanIssue{Path: filepath.ToSlash(rel), Error: fmt.Sprintf("%s/%s: %v", c.GroupID, c.ID, problem)})
				}
			}
		}
		for _, item := range report.Cases {
			if strings.TrimSpace(item.ID) == "" {
				issues = append(issues, ScanIssue{Path: filepath.ToSlash(rel), Error: "case result has empty ID"})
				continue
			}
			out[item.ID] = append(out[item.ID], Evidence{Status: item.Status, Version: item.Version, SHA256: item.SHA256, ContractSHA256: item.ContractSHA256, ReportPath: filepath.ToSlash(rel), GroupID: item.GroupID, RunID: report.RunID})
		}
	}
	return out, issues, nil
}

func malformedReportLooksCluster40(path string, raw []byte) bool {
	var header struct {
		EnvironmentSource struct {
			Path string `json:"path"`
		} `json:"environment_source"`
	}
	if json.Unmarshal(raw, &header) == nil && header.EnvironmentSource.Path != "" {
		value := strings.ToLower(header.EnvironmentSource.Path)
		if strings.Contains(value, "16-tikv") || strings.Contains(value, "cluster16") {
			return false
		}
		if strings.Contains(value, "40-dingo") || strings.Contains(value, "cluster40") {
			return true
		}
	}
	text := string(raw)
	return pathLooksCluster40(path) || strings.Contains(text, "10.220.32.42:26900") || strings.Contains(text, "10.220.32.40:5") || strings.Contains(text, "10.220.32.41:5") || strings.Contains(text, "10.220.32.42:5")
}

func pathLooksCluster40(path string) bool {
	for _, part := range strings.Split(path, "/") {
		if strings.HasPrefix(part, "40-") || strings.Contains(part, "cluster40") || strings.Contains(part, "node-40-") {
			return true
		}
	}
	return false
}

func reportLooksCluster40(path string, report rawReport, raw []byte) bool {
	environmentPath := strings.ToLower(report.EnvironmentSource.Path)
	if environmentPath != "" {
		if strings.Contains(environmentPath, "16-tikv") || strings.Contains(environmentPath, "cluster16") {
			return false
		}
		if strings.Contains(environmentPath, "40-dingo") || strings.Contains(environmentPath, "cluster40") {
			return true
		}
	}
	if pathLooksCluster40(path) {
		return true
	}
	// Older reports sometimes omitted environment_source but retained the cluster-40 MDS or node endpoints.
	text := string(raw)
	return strings.Contains(text, "10.220.32.42:26900") || strings.Contains(text, "10.220.32.40:5") || strings.Contains(text, "10.220.32.41:5") || strings.Contains(text, "10.220.32.42:5")
}

func invalidAccounting(total, pass, fail, inconclusive, unexecuted int) error {
	if total != pass+fail+inconclusive+unexecuted {
		return fmt.Errorf("coverage accounting mismatch: %d != %d + %d + %d + %d", total, pass, fail, inconclusive, unexecuted)
	}
	return nil
}
