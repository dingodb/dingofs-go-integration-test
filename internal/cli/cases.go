package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/runner"
	"dingofs-test/internal/testscope"
	"go.yaml.in/yaml/v3"
)

const casesUsage = `       dingofs-test-runner cases list [--category fault] | cases audit
       dingofs-test-runner cases profiles ID [--target NAME] [--format text|json]
       dingofs-test-runner cases validate [--file PATH]
       dingofs-test-runner cases show ID [--format text|yaml|json]
       dingofs-test-runner cases show --file PATH [--format text|yaml|json]
       dingofs-test-runner cases check ID | cases check --file PATH  [--root DIR]
       dingofs-test-runner cases plan --file PATH --profile NAME --environment FILE [--summary | --describe]
       dingofs-test-runner cases run --file PATH --profile NAME --environment FILE [--timeout DURATION]
       validate/show/plan are offline. Only cases run executes a draft.
`

func casesMain(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, casesUsage)
		return 2
	}
	switch args[0] {
	case "-h", "--help":
		fmt.Fprint(stdout, casesUsage)
		return 0
	case "profiles":
		return caseProfiles(ctx, args[1:], stdout, stderr)
	case "list":
		return casesList(args[1:], stdout, stderr)
	case "show", "validate":
		return caseDefinitionCommand(args[0], args[1:], stdout, stderr)
	case "audit":
		if len(args) != 1 {
			fmt.Fprintln(stderr, "cases audit accepts no arguments")
			return 2
		}
		result := runner.CatalogAudit()
		if err := json.NewEncoder(stdout).Encode(result); err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		if result.Invalid > 0 {
			return 2
		}
		return 0
	default:
		fmt.Fprintln(stderr, "unknown cases command")
		return 2
	}
}

func casesList(args []string, stdout, stderr io.Writer) int {
	if duplicateOption(args, "tag", "category", "run-level", "format") {
		fmt.Fprintln(stderr, "duplicate cases option")
		return 2
	}
	f := flag.NewFlagSet("cases list", flag.ContinueOnError)
	f.SetOutput(stderr)
	var business businessFlags
	business.bind(f)
	var tag, category, level, format string
	f.StringVar(&tag, "tag", "", "filter by tag")
	f.StringVar(&category, "category", "", "filter by category")
	f.StringVar(&level, "run-level", "", "filter by run level")
	f.StringVar(&format, "format", "table", "table, json, or yaml")
	if err := f.Parse(args); err != nil || f.NArg() != 0 || !oneOf(format, "table", "json", "yaml") {
		if err == nil {
			fmt.Fprintln(stderr, "invalid cases list arguments")
		}
		return 2
	}
	ids, err := business.ids()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	catalog := append(cases.Catalog(), cases.FaultCatalog()...)
	sort.Slice(catalog, func(i, j int) bool { return catalog[i].ID < catalog[j].ID })
	filtered := catalog[:0]
	for _, item := range catalog {
		definition := item.Definition
		if len(ids) > 0 && !hasValue(ids, definition.ID) {
			continue
		}
		if tag != "" && !hasValue(cases.QueryTags(definition), tag) || category != "" && definition.Category != category || level != "" && definition.RunLevel != level {
			continue
		}
		filtered = append(filtered, item)
	}
	if len(business.features) > 0 && format == "table" {
		c, err := testscope.Load()
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		fmt.Fprintln(stdout, "ID  MODULE  常规/全量场景  FEATURES  NAME")
		for _, item := range filtered {
			d := item.Definition
			_, module := testscope.Ownership(d.ID)
			n := countsForCase(c, d.ID)
			fmt.Fprintf(stdout, "%s  %s  %d/%d  %s  %s\n", d.ID, module, n.ordinary, n.total, strings.Join(d.Features, ","), d.Name)
		}
		return 0
	}
	return encodeDefinitions(stdout, format, filtered)
}

func caseDefinitionCommand(action string, args []string, stdout, stderr io.Writer) int {
	if action == "validate" && len(args) == 0 {
		ordinary, faults := len(cases.Definitions()), len(cases.FaultCatalog())
		fmt.Fprintf(stdout, "%d case definitions valid (%d ordinary, %d faults)\n", ordinary+faults, ordinary, faults)
		return 0
	}
	if duplicateOption(args, "file", "format") {
		fmt.Fprintln(stderr, "duplicate cases option")
		return 2
	}
	f := flag.NewFlagSet("cases "+action, flag.ContinueOnError)
	f.SetOutput(stderr)
	f.Usage = func() { fmt.Fprint(stderr, casesUsage) }
	var id, path string
	format := "text"
	if action == "show" {
		f.StringVar(&format, "format", "text", "text, json, or yaml")
		if len(args) > 0 && args[0] != "" && !strings.HasPrefix(args[0], "-") {
			id, args = args[0], args[1:]
		}
	}
	if id == "" {
		f.StringVar(&path, "file", "", "YAML draft to expand offline")
	}
	if err := f.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if f.NArg() != 0 || (id == "" && strings.TrimSpace(path) == "") || !oneOf(format, "text", "json", "yaml") {
		fmt.Fprint(stderr, casesUsage)
		return 2
	}
	testCase, err := loadCaseDefinition(id, path)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	definition := testCase.Definition
	if action == "validate" {
		fmt.Fprintf(stdout, "%s valid (%d steps, %d checks)", definition.ID, len(definition.Steps), len(definition.RequiredChecks()))
		if testCase.Reusable() {
			calls := 0
			for _, s := range definition.Steps {
				if s.OperationCheck() != "" {
					calls++
				}
			}
			if calls > 0 {
				fmt.Fprintf(stdout, " · 另含 %d 项操作成功检查", calls)
			}
		}
		fmt.Fprintln(stdout)
		return 0
	}
	switch format {
	case "json":
		if err := json.NewEncoder(stdout).Encode(definitionView(definition, testCase.Execution)); err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
	case "yaml":
		data, err := yaml.Marshal(definition)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		fmt.Fprint(stdout, string(data))
	default:
		writeDefinitionText(stdout, testCase)
	}
	return 0
}

func loadCaseDefinition(id, path string) (cases.Case, error) {
	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return cases.Case{}, err
		}
		return cases.CompileDefinition(path, data)
	}
	if c, ok := cases.Lookup(id); ok {
		return c, nil
	}
	for _, c := range cases.FaultCatalog() {
		if c.ID == id {
			return c, nil
		}
	}
	if nearest := nearestCase(id); nearest != "" {
		return cases.Case{}, fmt.Errorf("unknown case %q; did you mean %q?", id, nearest)
	}
	return cases.Case{}, fmt.Errorf("unknown case %q", id)
}

func encodeDefinitions(w io.Writer, format string, catalog []cases.Case) int {
	switch format {
	case "json":
		views := make([]caseDefinitionView, len(catalog))
		for i, c := range catalog {
			views[i] = definitionView(c.Definition, c.Execution)
		}
		if err := json.NewEncoder(w).Encode(views); err != nil {
			return 2
		}
	case "yaml":
		definitions := make([]cases.CaseDefinition, len(catalog))
		for i, c := range catalog {
			definitions[i] = c.Definition
		}
		data, err := yaml.Marshal(definitions)
		if err != nil {
			return 2
		}
		fmt.Fprint(w, string(data))
	default:
		fmt.Fprintln(w, "ID  NAME  CATEGORY  RUN LEVEL  ROLES")
		for _, c := range catalog {
			definition, execution := c.Definition, c.Execution
			roles := execution.RequiredRoles()
			if execution.Clients.Mode == cases.WriterReaders {
				roles = append(roles, fmt.Sprintf("all configured readers (minimum %d)", execution.Clients.MinReaders))
			}
			fmt.Fprintf(w, "%s  %s  %s  %s  %s\n", definition.ID, definition.Name, definition.Category, definition.RunLevel, strings.Join(roles, ","))
		}
	}
	return 0
}

func writeDefinitionText(w io.Writer, c cases.Case) {
	d, execution := c.Definition, c.Execution
	fmt.Fprintf(w, "%s — %s\n\n%s\n\n", d.ID, d.Name, strings.TrimSpace(d.Description))
	fmt.Fprintf(w, "Category: %s\nRun level: %s\n", d.Category, d.RunLevel)
	if len(d.Features) > 0 {
		fmt.Fprintf(w, "Features: %s\n", strings.Join(d.Features, ", "))
	}
	if len(d.Tags) > 0 {
		fmt.Fprintf(w, "Tags: %s\n", strings.Join(d.Tags, ", "))
	}
	fmt.Fprintln(w, "\nRoles:")
	fmt.Fprintf(w, "- client mode: %s\n", execution.Clients.Mode)
	for _, role := range execution.RequiredRoles() {
		fmt.Fprintf(w, "- %s: required=true\n", role)
	}
	fmt.Fprintf(w, "- independent mounts: %t\n", execution.Clients.IndependentMounts)
	if execution.Clients.Mode == cases.WriterReaders {
		fmt.Fprintf(w, "- minimum readers: %d; scope: all configured readers\n", execution.Clients.MinReaders)
	}
	fmt.Fprintln(w, "\nRequirements:")
	if len(execution.Capabilities) > 0 {
		fmt.Fprintf(w, "- capabilities: %s\n", strings.Join(execution.Capabilities, ", "))
	}
	fmt.Fprintf(w, "- same filesystem: %t\n", execution.Clients.SameFilesystem)
	if execution.Clients.SameNamespaceRoot {
		fmt.Fprintln(w, "- same namespace root: true")
	}
	if execution.CacheReadProfile != "" {
		fmt.Fprintf(w, "- client1 cache path: %s\n", execution.CacheReadProfile)
	}
	for _, req := range execution.RoleCaches {
		fmt.Fprintf(w, "- %s cache path: %s\n", req.Role, req.Path)
	}
	if execution.SharedCacheGroup {
		fmt.Fprintln(w, "- shared cache group: true")
	}
	if execution.ProcessFault() {
		fmt.Fprintln(w, "- process fault: true")
	}
	if execution.CacheMemberFault != "" {
		fmt.Fprintf(w, "- fault target: %s\n", execution.CacheMemberFault)
	}
	if len(execution.CacheMembers) > 0 {
		fmt.Fprintf(w, "- cache members: %s\n", strings.Join(execution.CacheMembers, ", "))
	}
	if len(execution.ConsistencyContracts) > 0 {
		fmt.Fprintf(w, "- consistency contracts: %s\n", strings.Join(execution.ConsistencyContracts, ", "))
	}
	fmt.Fprintln(w, "\nParameters:")
	if len(d.Parameters) == 0 {
		fmt.Fprintln(w, "无可调参数")
	} else {
		fmt.Fprintln(w, "(execution inputs; expected data are derived from parameters)")
	}
	parameters := make([]string, 0, len(d.Parameters))
	for parameter := range d.Parameters {
		parameters = append(parameters, parameter)
	}
	sort.Strings(parameters)
	for _, parameter := range parameters {
		fmt.Fprintf(w, "- %s: %s\n", parameter, d.Parameters[parameter])
	}
	if len(d.Design) > 0 {
		fmt.Fprintln(w, "\nFixed design (descriptive):")
		keys := make([]string, 0, len(d.Design))
		for key := range d.Design {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			fmt.Fprintf(w, "- %s: %s\n", key, d.Design[key])
		}
	}
	fmt.Fprintln(w, "\nSteps:")
	reusable := c.Reusable()
	for i, step := range d.Steps {
		actor := ""
		if step.Actor != "" {
			actor = " [" + step.Actor + "]"
		}
		fmt.Fprintf(w, "%d. %s%s %s\n", i+1, step.ID, actor, step.Description)
		if step.Operation != "" {
			fmt.Fprintf(w, "   操作 %s", step.Operation)
			if step.Generation > 0 {
				fmt.Fprintf(w, "  数据版本 v%d", step.Generation)
			}
			if step.Source != "" {
				fmt.Fprintf(w, "  来源 %s", step.Source)
			}
			fmt.Fprintln(w)
		}
		// Helper evidence is separate from the ordered ledger checks.
		var operationCheck string
		if reusable {
			operationCheck = step.OperationCheck()
		}
		if operationCheck == "" && len(step.Expectations) == 0 {
			if len(step.Checks) != 0 {
				fmt.Fprintf(w, "   Required checks: %s\n", strings.Join(step.Checks, ", "))
			}
			continue
		}
		fmt.Fprintln(w, "   通过条件")
		if operationCheck != "" {
			if step.Operation == "删除文件" {
				fmt.Fprintf(w, "   - %s（Helper 的 remove 记录须匹配本步角色和路径，且 errno 为 0）\n", operationCheck)
			} else {
				fmt.Fprintf(w, "   - %s（本步 Helper 对应操作的 errno 须为 0）\n", operationCheck)
			}
		}
		for _, id := range step.Checks {
			if expect, ok := step.Expectations[id]; ok {
				fmt.Fprintf(w, "   - %s [%s]\n", strings.TrimSpace(expect), id)
			} else {
				fmt.Fprintf(w, "   - %s\n", id)
			}
		}
	}
	if len(d.Limitations) > 0 {
		fmt.Fprintln(w, "\nLimitations:")
		for _, limitation := range d.Limitations {
			fmt.Fprintf(w, "- %s\n", limitation)
		}
	}
}

func duplicateOption(args []string, names ...string) bool {
	for _, name := range names {
		count := 0
		for _, arg := range args {
			if arg == "--"+name || strings.HasPrefix(arg, "--"+name+"=") || arg == "-"+name || strings.HasPrefix(arg, "-"+name+"=") {
				count++
			}
		}
		if count > 1 {
			return true
		}
	}
	return false
}

func nearestCase(input string) string {
	best, distance := "", int(^uint(0)>>1)
	for _, definition := range cases.Definitions() {
		if candidate := editDistance(input, definition.ID); candidate < distance {
			best, distance = definition.ID, candidate
		}
	}
	return best
}

func editDistance(a, b string) int {
	previous := make([]int, len(b)+1)
	for j := range previous {
		previous[j] = j
	}
	for i := 1; i <= len(a); i++ {
		current := make([]int, len(b)+1)
		current[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 0
			if a[i-1] != b[j-1] {
				cost = 1
			}
			current[j] = min(current[j-1]+1, previous[j]+1, previous[j-1]+cost)
		}
		previous = current
	}
	return previous[len(b)]
}

func oneOf(value string, values ...string) bool { return hasValue(values, value) }
func hasValue(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}

type caseDefinitionView struct {
	cases.CaseDefinition
	Execution cases.ExecutionRequirements `json:"execution"`
}

func definitionView(d cases.CaseDefinition, e cases.ExecutionRequirements) caseDefinitionView {
	d.Tags = cases.QueryTags(d)
	return caseDefinitionView{d, e}
}
