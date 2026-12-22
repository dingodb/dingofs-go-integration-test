package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"text/tabwriter"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/suiteindex"
)

const indexUsage = `       dingofs-test-runner suites list [--topic NAME | --domain NAME] [--root DIR] [--format text|json]
       --topic selects filesystem, data, consistency, cache, recovery, management or application by test goal
       --domain accepts filesystem, client, distributed-cache, attached or a suite filename without .yaml
       dingofs-test-runner suites find (--case ID | --module ID | --domain NAME | --feature ID | --all) [--root DIR] [--format text|json]
       dingofs-test-runner runs list [--root DIR] [--format text|json]
       dingofs-test-runner plan diff --before PLAN.json --after PLAN.json [--format text|json]
`

func indexMain(ctx context.Context, args []string, out, log io.Writer) int {
	if len(args) < 2 {
		fmt.Fprint(log, indexUsage)
		return 2
	}
	if args[1] == "--help" || args[1] == "-h" {
		fmt.Fprint(out, indexUsage)
		return 0
	}
	command := strings.Join(args[:2], " ")
	if command == "suites list" {
		// Keep the existing single-file JSON and --describe behavior.
		for _, a := range args[2:] {
			key, _, _ := strings.Cut(a, "=")
			if key == "--config" || key == "-config" {
				return configurationMain(ctx, args, out, log)
			}
		}
	}
	args = args[2:]
	f := flag.NewFlagSet(command, flag.ContinueOnError)
	f.SetOutput(log)
	f.Usage = func() {
		fmt.Fprint(log, indexUsage)
		if command == "suites list" {
			fmt.Fprintln(log, "       dingofs-test-runner suites list --config FILE [--describe]")
		}
	}
	var root, topic, domain, id, before, after string
	var business businessFlags
	var all bool
	format := f.String("format", "text", "text or json")
	if command != "plan diff" {
		f.StringVar(&root, "root", ".", "repository root")
	}
	switch command {
	case "suites list":
		f.StringVar(&domain, "domain", "", "legacy path or suite filename alias")
		f.StringVar(&topic, "topic", "", "suite test goal (directory under configs/suites)")
	case "suites find":
		f.StringVar(&id, "case", "", "registered case ID")
		business.bind(f)
		f.BoolVar(&all, "all", false, "all formal case and profile combinations")
	case "runs list":
	case "plan diff":
		f.StringVar(&before, "before", "", "original plan JSON")
		f.StringVar(&after, "after", "", "new plan JSON")
	default:
		fmt.Fprint(log, indexUsage)
		return 2
	}
	if err := f.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	empty := false
	f.Visit(func(opt *flag.Flag) {
		if !(command == "suites find" && (opt.Name == "domain" || opt.Name == "module")) && strings.TrimSpace(opt.Value.String()) == "" {
			empty = true
		}
	})
	missing := command == "plan diff" && (before == "" || after == "")
	if command == "suites find" {
		n := 0
		for _, active := range []bool{id != "", business.active(), all} {
			if active {
				n++
			}
		}
		missing = n != 1
	}
	if (topic != "" && domain != "") || empty || missing || f.NArg() != 0 || (*format != "text" && *format != "json") ||
		duplicateOption(args, "topic", "root", "domain", "case", "all", "format", "before", "after") {
		f.Usage()
		return 2
	}
	if id != "" {
		if _, ok := cases.Lookup(id); !ok {
			fmt.Fprintf(log, "unknown case %q (closest: %s)\n", id, nearestCase(id))
			return 2
		}
	}
	ids, err := business.ids()
	if err != nil {
		fmt.Fprintln(log, err)
		return 2
	}
	if all {
		for _, d := range cases.Definitions() {
			ids = append(ids, d.ID)
		}
	} else if id != "" {
		ids = []string{id}
	}
	var result any
	if command == "plan diff" {
		diff, err := suiteindex.CompareFiles(before, after)
		if err != nil {
			fmt.Fprintln(log, err)
			return 2
		}
		result = diff
	} else {
		x, err := suiteindex.Load(ctx, root)
		if err != nil {
			fmt.Fprintln(log, err)
			return 2
		}
		switch command {
		case "runs list":
			matrices, err := suiteindex.LoadMatrixRuns(ctx, root)
			if err != nil {
				fmt.Fprintln(log, err)
				return 2
			}
			result = append(x.Runs, matrices...)
		case "suites find":
			var matches []suiteindex.Match
			for _, key := range ids {
				matches = append(matches, x.Find(key)...)
			}
			if len(matches) == 0 {
				fmt.Fprintf(log, "no formal suite selects %s\n", id)
				return 2
			}
			result = matches
		case "suites list":
			var rows []suiteindex.Suite
			for _, s := range x.Suites {
				if s.MatchesDomain(domain) && (topic == "" || s.Topic == topic) {
					if topic == "" && *format == "text" {
						s.Topic, s.Goal = "", ""
					}
					rows = append(rows, s)
				}
			}
			if len(rows) == 0 && topic != "" {
				fmt.Fprintf(log, "unknown suite topic %q\n", topic)
				return 2
			}
			if len(rows) == 0 {
				fmt.Fprintf(log, "unknown suite domain %q\n", domain)
				return 2
			}
			result = rows
		}
	}
	if *format == "json" {
		err = json.NewEncoder(out).Encode(result)
	} else {
		err = writeIndex(out, result)
	}
	if err != nil {
		fmt.Fprintln(log, err)
		return 2
	}
	return 0
}

func joined(v []string) string {
	if len(v) == 0 {
		return "-"
	}
	return strings.Join(v, ",")
}

func environmentLabel(paths []string) string {
	var labels []string
	for _, path := range paths {
		labels = append(labels, strings.TrimSuffix(strings.TrimPrefix(path, "configs/environments/"), ".yaml"))
	}
	return joined(labels)
}

func writeIndex(out io.Writer, result any) error {
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	switch rows := result.(type) {
	case []suiteindex.Suite:
		if len(rows) > 0 && rows[0].Topic != "" {
			fmt.Fprint(w, "TOPIC\tGOAL\t")
		}
		fmt.Fprintln(w, "DOMAIN\tCONFIG#SUITE\tREFERENCE\tGROUPS\tTASKS\tOBS\tUNSUPPORTED\tCLIENTS\tRESOURCES\tPERMISSIONS\tRUNS")
		for _, s := range rows {
			if s.Topic != "" {
				fmt.Fprintf(w, "%s\t%s\t", s.Topic, s.Goal)
			}
			fmt.Fprintf(w, "%s\t%s#%s\t%s\t%d\t%d\t%d\t%d\t%d\t%s\t%s\t%s\n", s.Domain, s.Config, s.Name, environmentLabel([]string{s.Environment}),
				s.Groups, s.Tasks, s.Observations, s.Unsupported, s.Clients, joined(s.Resources), joined(s.Permissions), joined(s.Runs))
		}
	case []suiteindex.Match:
		fmt.Fprintln(w, "CASE\tCONFIG#SUITE\tPROFILE\tRUNS")
		for _, m := range rows {
			fmt.Fprintf(w, "%s\t%s#%s\t%s\t%s\n", m.Case, m.Config, m.Suite, m.Profile, joined(m.Runs))
		}
	case []suiteindex.Run:
		fmt.Fprintln(w, "RUN\tVERSION\tREFERENCE\tCASES\tSCENARIOS\tTASKS\tBATCHES\tMOUNTS\tOBS\tUNSUPPORTED\tCLIENTS\tRESOURCES\tPERMISSIONS")
		for _, r := range rows {
			fmt.Fprintf(w, "%s\t%d\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%s\t%s\n", r.File, r.Version, environmentLabel(r.Environments),
				r.Cases, r.Scenarios, r.Tasks, r.Batches, r.Mounts, r.Observations, r.Unsupported, r.Clients, joined(r.Resources), joined(r.Permissions))
		}
	case suiteindex.Diff:
		fmt.Fprintln(w, "PLAN\tCASES\tSCENARIOS\tTASKS\tBATCHES\tMOUNTS\tOBS\tUNSUPPORTED\tINAPPLICABLE")
		for i, c := range []suiteindex.Counts{rows.Before, rows.After} {
			excluded := "-"
			if c.Excluded != nil {
				excluded = fmt.Sprint(*c.Excluded)
			}
			fmt.Fprintf(w, "%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%s\n", []string{"before", "after"}[i], c.Cases, c.Scenarios, c.Tasks, c.Batches, c.Mounts, c.Observations, c.Unsupported, excluded)
		}
		fmt.Fprintf(w, "added=%d removed=%d reordered=%t schedule_changed=%t exclusions_changed=%t\n", len(rows.Added), len(rows.Removed), rows.Reordered, rows.ScheduleChanged, rows.ExclusionsChanged)
		for _, from := range slices.Sorted(maps.Keys(rows.MovedConfigs)) {
			fmt.Fprintf(w, "moved %s -> %s\n", from, rows.MovedConfigs[from])
		}
		for i, changes := range [][]suiteindex.TaskChange{rows.Removed, rows.Added} {
			for _, c := range changes {
				fmt.Fprintf(w, "%s %s %s %s %s %s %s %s", []string{"-", "+"}[i], c.Case, c.Sources, c.Group, c.Route, c.Disposition, c.Concurrency, c.Scenario)
				if c.Contract != "" || c.Definition != "" {
					fmt.Fprintf(w, " contract=%.12s definition=%.12s", c.Contract, c.Definition)
				}
				fmt.Fprintln(w)
			}
		}
	}
	return w.Flush()
}
