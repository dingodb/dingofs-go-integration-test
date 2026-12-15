package cli

import (
	"dingofs-test/internal/cases"
	"dingofs-test/internal/runner"
	"encoding/json"
	"flag"
	"fmt"
	"io"

	"sort"
	"strings"

	"go.yaml.in/yaml/v3"
)

func casesMain(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "cases requires list, show, validate, or audit")
		return 2
	}
	switch args[0] {
	case "list":
		return casesList(args[1:], stdout, stderr)
	case "show":
		return casesShow(args[1:], stdout, stderr)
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
	case "validate":
		if len(args) != 1 {
			fmt.Fprintln(stderr, "cases validate accepts no arguments")
			return 2
		}
		fmt.Fprintf(stdout, "%d case definitions valid\n", len(cases.Definitions()))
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
	definitions := cases.Definitions()
	filtered := definitions[:0]
	for _, definition := range definitions {
		if tag != "" && !hasValue(cases.QueryTags(definition), tag) || category != "" && definition.Category != category || level != "" && definition.RunLevel != level {
			continue
		}
		filtered = append(filtered, definition)
	}
	return encodeDefinitions(stdout, format, filtered)
}

func casesShow(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") || duplicateOption(args, "format") {
		fmt.Fprintln(stderr, "cases show requires one case id")
		return 2
	}
	id := args[0]
	f := flag.NewFlagSet("cases show", flag.ContinueOnError)
	f.SetOutput(stderr)
	format := "text"
	f.StringVar(&format, "format", "text", "text, json, or yaml")
	if err := f.Parse(args[1:]); err != nil || f.NArg() != 0 || !oneOf(format, "text", "json", "yaml") {
		if err == nil {
			fmt.Fprintln(stderr, "invalid cases show arguments")
		}
		return 2
	}
	testCase, ok := cases.Lookup(id)
	if !ok {
		fmt.Fprintf(stderr, "unknown case %q", id)
		if nearest := nearestCase(id); nearest != "" {
			fmt.Fprintf(stderr, "; did you mean %q?", nearest)
		}
		fmt.Fprintln(stderr)
		return 2
	}
	definition := testCase.Definition
	switch format {
	case "json":
		if err := json.NewEncoder(stdout).Encode(definitionView(definition)); err != nil {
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
		writeDefinitionText(stdout, definition)
	}
	return 0
}

func encodeDefinitions(w io.Writer, format string, definitions []cases.CaseDefinition) int {
	switch format {
	case "json":
		if err := json.NewEncoder(w).Encode(definitionViews(definitions)); err != nil {
			return 2
		}
	case "yaml":
		data, err := yaml.Marshal(definitions)
		if err != nil {
			return 2
		}
		fmt.Fprint(w, string(data))
	default:
		fmt.Fprintln(w, "ID  NAME  CATEGORY  RUN LEVEL  ROLES")
		for _, definition := range definitions {
			execution, _ := cases.ExecutionFor(definition.ID)
			roles := execution.RequiredRoles()
			if execution.Clients.Mode == cases.WriterReaders {
				roles = append(roles, fmt.Sprintf("all configured readers (minimum %d)", execution.Clients.MinReaders))
			}
			fmt.Fprintf(w, "%s  %s  %s  %s  %s\n", definition.ID, definition.Name, definition.Category, definition.RunLevel, strings.Join(roles, ","))
		}
	}
	return 0
}

func writeDefinitionText(w io.Writer, d cases.CaseDefinition) {
	fmt.Fprintf(w, "%s — %s\n\n%s\n\n", d.ID, d.Name, strings.TrimSpace(d.Description))
	fmt.Fprintf(w, "Category: %s\nRun level: %s\n", d.Category, d.RunLevel)
	if len(d.Tags) > 0 {
		fmt.Fprintf(w, "Tags: %s\n", strings.Join(d.Tags, ", "))
	}
	fmt.Fprintln(w, "\nRoles:")
	execution, _ := cases.ExecutionFor(d.ID)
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
		if len(step.Expectations) == 0 {
			fmt.Fprintf(w, "   Required checks: %s\n", strings.Join(step.Checks, ", "))
			continue
		}
		fmt.Fprintln(w, "   通过条件")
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

func definitionView(d cases.CaseDefinition) caseDefinitionView {
	e, _ := cases.ExecutionFor(d.ID)
	d.Tags = cases.QueryTags(d)
	return caseDefinitionView{d, e}
}
func definitionViews(ds []cases.CaseDefinition) []caseDefinitionView {
	out := make([]caseDefinitionView, len(ds))
	for i, d := range ds {
		out[i] = definitionView(d)
	}
	return out
}
