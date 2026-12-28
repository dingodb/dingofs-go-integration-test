package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/config"
	"dingofs-test/internal/configfile"
	"dingofs-test/internal/envlock"
	"dingofs-test/internal/filesystem"
	"dingofs-test/internal/runner"
	"dingofs-test/internal/testscope"
)

type mountInspection struct {
	runner.AttachedCache
	Role    string `json:"role"`
	Host    string `json:"host"`
	Path    string `json:"path"`
	Source  string `json:"source,omitempty"`
	Root    string `json:"root,omitempty"`
	FSType  string `json:"fs_type,omitempty"`
	MountID uint64 `json:"mount_id,omitempty"`
}

type inspection struct {
	Workers        int               `json:"workers"`
	OnlineMDS      []string          `json:"online_mds,omitempty"`
	MDSNote        string            `json:"mds_note,omitempty"`
	QueryHost      string            `json:"dingo_query_host,omitempty"`
	Groups         []inspectedGroup  `json:"cache_groups,omitempty"`
	DevCacheHost   string            `json:"dev_cache_host,omitempty"`
	DevMDS         string            `json:"dev_mds,omitempty"`
	DevHosts       []string          `json:"dev_hosts,omitempty"`
	IntegrationMDS []string          `json:"integration_mds,omitempty"`
	Environment    string            `json:"environment"`
	Managed        []string          `json:"managed_hosts"`
	Borrowed       int               `json:"borrowed_cache_groups"`
	Pools          int               `json:"isolated_cache_pools"`
	Mounts         []mountInspection `json:"mounts"`
	Lock           string            `json:"lock"`
	Status         string            `json:"mount_status"`
	Topology       string            `json:"topology,omitempty"`
	Reason         string            `json:"reason,omitempty"`
}

func inspectDev(ctx context.Context, args []string, out, log io.Writer) int {
	fail := func(err error) int { fmt.Fprintln(log, err); return 2 }
	if len(args) == 0 || args[0] == "" {
		return fail(fmt.Errorf("expected environments inspect NAME"))
	}
	f := flag.NewFlagSet("inspect", flag.ContinueOnError)
	f.SetOutput(log)
	queryHost := f.String("query-host", "", "SSH host alias for read-only dingo queries")
	offline := f.Bool("offline", false, "show declarations only")
	format := f.String("format", "text", "text or json")
	if err := f.Parse(args[1:]); err != nil {
		return 2
	}
	if duplicateOption(args[1:], "offline", "format", "query-host") || f.NArg() != 0 || !oneOf(*format, "text", "json") {
		return fail(fmt.Errorf("expected environments inspect NAME [--query-host HOST] [--offline] [--format text|json]"))
	}
	path, err := publicEnvironment(args[0])
	if err != nil {
		return fail(err)
	}
	m, err := config.ReadDevModesForQuery(path, *queryHost)
	if err != nil {
		return fail(err)
	}
	r := inspection{Workers: m.Workers, QueryHost: m.QueryHost, DevCacheHost: m.DevCacheHost, DevMDS: m.DevMDS, DevHosts: m.DevHosts, IntegrationMDS: m.IntegrationMDS, Environment: m.ID, Managed: m.Managed, Borrowed: m.BorrowedGroups, Pools: m.IsolatedPools, Lock: "unchecked", Status: "declared"}
	for i, c := range m.Mounts {
		h := c.Worker
		if h == "" {
			h = "local"
		}
		r.Mounts = append(r.Mounts, mountInspection{AttachedCache: runner.AttachedCache{RemoteCache: "unknown"}, Role: fmt.Sprintf("client%d", i+1), Host: h, Path: c.Path})
	}
	if len(r.Mounts) == 0 {
		r.Status = "not-configured"
	}
	if !*offline {
		if m.QueryHost != "" && len(m.IntegrationMDS) == 1 {
			online, probeErr := filesystem.QueryOnlineMDS(ctx, m.QueryEndpoint, m.DingoBinary, m.IntegrationMDS[0])
			if probeErr != nil {
				r.MDSNote = "MDS status query failed"
			} else {
				r.OnlineMDS = online
			}
		}
		if err = r.probe(ctx, path, m); err != nil {
			r.Reason, _ = configfile.RedactCommandOutput(err.Error())
			r.Status = "BLOCKED"
		}
	}
	r.inspectGroups(ctx, m, !*offline && err == nil, cachegroup.Query)
	if *format == "json" {
		if e := json.NewEncoder(out).Encode(r); e != nil {
			return fail(e)
		}
	} else {
		fmt.Fprintf(out, "environment=%s lock=%s\n", r.Environment, r.Lock)
		if r.QueryHost != "" {
			fmt.Fprintf(out, "dingo_query_host=%s\n", r.QueryHost)
			if r.MDSNote != "" {
				fmt.Fprintln(out, r.MDSNote)
			} else if len(r.OnlineMDS) > 0 {
				fmt.Fprintf(out, "online_mds=%v\n", r.OnlineMDS)
			}
		}
		if r.DevMDS != "" {
			fmt.Fprintf(out, "dev_hosts=%v dev_mds=%s filesystem=create\n", r.DevHosts, r.DevMDS)
		}
		if r.DevCacheHost != "" {
			fmt.Fprintf(out, "dev_cache=isolated-on-demand host=%s\n", r.DevCacheHost)
		}
		if len(r.IntegrationMDS) > 0 {
			fmt.Fprintf(out, "integration_mds=%v managed_hosts=%v borrowed_cache_groups=%d isolated_cache_pools=%d workers=%d\n", r.IntegrationMDS, r.Managed, r.Borrowed, r.Pools, r.Workers)
		}
		fmt.Fprintf(out, "attached=%d status=%s topology=%s\n", len(r.Mounts), r.Status, r.Topology)
		for _, c := range r.Mounts {
			fmt.Fprintf(out, "%s %s:%s remote_cache=%s", c.Role, c.Host, c.Path, c.RemoteCache)
			if c.MDS != "" {
				fmt.Fprintf(out, " mds=%s", c.MDS)
			}
			if c.CacheGroup != "" {
				fmt.Fprintf(out, " group=%s", c.CacheGroup)
			}
			if c.CacheNote != "" {
				fmt.Fprintf(out, " note=%q", c.CacheNote)
			}
			if c.Source != "" {
				fmt.Fprintf(out, " type=%s source=%s root=%s mount_id=%d", c.FSType, c.Source, c.Root, c.MountID)
			}
			fmt.Fprintln(out)
		}
		for _, g := range r.Groups {
			g.write(out)
		}
		if r.Reason != "" {
			fmt.Fprintln(log, r.Reason)
		}
	}
	if err != nil {
		return 2
	}
	return 0
}

func (r *inspection) probe(ctx context.Context, path string, info config.DevModes) error {
	mounts := info.Mounts
	spec, err := config.EnvironmentAccess(path)
	if err != nil {
		return err
	}
	spec = config.ResolveID(spec)
	state, err := envlock.StatusContext(ctx, spec)
	if err != nil {
		return err
	}
	r.Lock = state.Status
	if len(mounts) == 0 {
		return nil
	}
	if len(mounts) > 2 {
		return fmt.Errorf("inspect supports one or two mounts")
	}
	o := runner.Options{EnvironmentPath: path, RequireSuite: true}
	o.HelperPath, err = os.Executable()
	if err != nil {
		return err
	}
	o.DevTarget, err = config.NewDevMountTarget(path, mounts)
	if err != nil {
		return err
	}
	o.ConfigPath, o.SuiteName = attachedSuite, "smoke"
	if len(mounts) == 2 {
		o.ConfigPath, o.SuiteName = attachedSuite, "quick"
	}
	observed, err := runner.InspectDevMounts(ctx, o, info.CachePorts)
	if err != nil {
		return err
	}
	if len(observed) != len(mounts) {
		return fmt.Errorf("incomplete mount identity")
	}
	r.Topology = "single"
	if len(observed) == 2 {
		r.Topology = "same-host"
		if observed[0].Identity.HostID != observed[1].Identity.HostID {
			r.Topology = "cross-host"
		}
	}
	for i, a := range observed {
		if a.Role != r.Mounts[i].Role || a.Mount != r.Mounts[i].Path {
			return fmt.Errorf("unexpected mount binding for %s", a.Role)
		}
		r.Mounts[i].AttachedCache = a.AttachedCache
		id := a.Identity
		r.Mounts[i].Source, r.Mounts[i].Root, r.Mounts[i].FSType, r.Mounts[i].MountID = id.Source, id.Root, id.FSType, id.MountID
	}
	r.Status = "identity-verified"
	return nil
}

type compatibility struct {
	Profile  string `json:"profile,omitempty"`
	Selected bool   `json:"selected,omitempty"`
	Module   string `json:"module"`
	Case     string `json:"case"`
	Status   string `json:"status"`
	Reason   string `json:"reason,omitempty"`
}

type compatibilityList struct {
	Environment string          `json:"environment"`
	Mode        string          `json:"mode"`
	Offline     bool            `json:"offline"`
	Ready       int             `json:"ready"`
	Blocked     int             `json:"blocked"`
	Cases       []compatibility `json:"cases"`
}

func compatibleCases(ctx context.Context, args []string, out, log io.Writer) int {
	fail := func(err error) int { fmt.Fprintln(log, err); return 2 }
	if len(args) > 0 && args[0] == "list" {
		args = args[1:]
	}
	f := flag.NewFlagSet("cases", flag.ContinueOnError)
	f.SetOutput(log)
	var b businessFlags
	var d devOptions
	o := runner.Options{DryRun: true, RequireSuite: true}
	b.bind(f)
	tag := f.String("tag", "", "feature test characteristic")
	d.bindMounts(f)
	f.StringVar(&o.EnvironmentPath, "environment", "", "inventory")
	f.BoolVar(&d.attached, "attached", false, "configured pair")
	managed := f.Bool("managed", false, "managed clients")
	format := f.String("format", "text", "text or json")
	if err := f.Parse(args); err != nil {
		return 2
	}
	invalid := false
	f.Visit(func(v *flag.Flag) {
		if oneOf(v.Name, "target", "environment") && v.Value.String() == "" {
			invalid = true
		}
	})
	if duplicateOption(args, "target", "environment", "managed", "attached", "format") || invalid || f.NArg() != 0 || !oneOf(*format, "text", "json") || d.worker != "" && d.mount == "" || d.mount != "" && d.attached || *managed && (d.attached || d.mount != "") {
		return fail(fmt.Errorf("invalid cases options or conflicting client modes"))
	}
	if !d.attached && d.mount == "" {
		if err := resolveDevMode(&d, &o.EnvironmentPath, *managed); err != nil {
			return fail(err)
		}
	}
	r := compatibilityList{Offline: true, Mode: "managed"}
	var path string
	var count int
	var err error
	if d.mount != "" || d.attached {
		path, count, err = resolveBorrowed(d, &o)
		if err != nil {
			return fail(err)
		}
		r.Mode, r.Environment = "attached", o.DevTarget.ID
	} else {
		m, e := config.ReadDevModes(o.EnvironmentPath)
		if e != nil {
			return fail(e)
		}
		r.Environment = m.ID
		if err = (developmentFlags{}).resolve(&o); err != nil {
			return fail(err)
		}
	}
	c, err := testscope.Load()
	if err != nil {
		return fail(err)
	}
	modules, err := c.Select(b.domains, b.modules)
	if err != nil {
		return fail(err)
	}
	if len(b.features) > 0 {
		routes := c.Selections
		if count > 0 {
			fast := "smoke"
			if count == 2 {
				fast = "quick"
			}
			routes, err = attachedRoutes(path, "integration", fast, count, false)
			if err != nil {
				return fail(err)
			}
		}
		owner := map[string]string{}
		for _, m := range modules {
			for _, id := range m.Cases {
				owner[id] = m.ID
			}
		}
		b.checkRoute = offlineRouteCheck(ctx, o)
		b.inspectAll = true
		choices, e := b.featureChoices(c, routes, owner, *tag, count > 0)
		if e != nil {
			return fail(e)
		}
		for _, x := range choices {
			if ctx.Err() != nil {
				return 130
			}
			row := compatibility{Module: owner[x.route.Case], Case: x.route.Case, Profile: x.route.Profile, Status: "READY", Selected: x.selected, Reason: x.reason}
			if x.blocked != "" || x.route.Config == "" {
				row.Status = "BLOCKED"
				r.Blocked++
			} else {
				r.Ready++
			}
			r.Cases = append(r.Cases, row)
		}
	} else {
		if *tag != "" {
			return fail(fmt.Errorf("--tag requires --feature for environment queries"))
		}
		for _, m := range modules {
			for _, id := range m.Cases {
				if ctx.Err() != nil {
					return 130
				}
				row := compatibility{Module: m.ID, Case: id, Status: "READY"}
				if e := checkCompatibility(ctx, o, id, path, count); e != nil {
					row.Status = "BLOCKED"
					row.Reason, _ = configfile.RedactCommandOutput(e.Error())
					r.Blocked++
				} else {
					r.Ready++
				}
				r.Cases = append(r.Cases, row)
			}
		}
	}
	if *format == "json" {
		if e := json.NewEncoder(out).Encode(r); e != nil {
			return fail(e)
		}
	} else {
		fmt.Fprintf(out, "environment=%s mode=%s offline=true READY=%d BLOCKED=%d\n", r.Environment, r.Mode, r.Ready, r.Blocked)
		for _, row := range r.Cases {
			if len(b.features) > 0 {
				fmt.Fprintf(out, "%s\t%s\t%s\t%s\tquick=%t\t%s\n", row.Status, row.Module, row.Case, row.Profile, row.Selected, row.Reason)
				continue
			}
			fmt.Fprintf(out, "%s\t%s\t%s\t%s\n", row.Status, row.Module, row.Case, row.Reason)
		}
	}
	return 0
}

func checkCompatibility(ctx context.Context, o runner.Options, id, path string, count int) error {
	b := businessFlags{standalone: true, caseIDs: []string{id}}
	var steps []sequenceStep
	var err error
	if count > 0 {
		steps, err = attachedSequence(b, false, "", path, "", o.EnvironmentPath, count, io.Discard)
	} else {
		steps, err = businessSequence(b, false, "", o.EnvironmentPath, io.Discard)
	}
	if err != nil {
		return err
	}
	if len(steps) == 0 {
		return fmt.Errorf("no compatible suite")
	}
	for _, s := range steps {
		p, e := runner.Plan(ctx, s.options(o))
		if e != nil {
			return e
		}
		if e = s.verify(p); e != nil {
			return e
		}
		if e = sequenceRequirement(o, p); e != nil {
			return e
		}
	}
	return nil
}

// Use the same dry-run checks as run admission. Never probe a host during selection.
func offlineRouteCheck(ctx context.Context, o runner.Options) func(testscope.Route) string {
	o.DryRun = true
	o.Tag = ""
	return func(r testscope.Route) string {
		var s sequenceStep
		s.Config, s.Suite, s.Environment = r.Config, r.Suite, o.EnvironmentPath
		s.ctoMode, s.profile, s.ids = r.CTOMode, r.Profile, []string{r.Case}
		plan, err := runner.Plan(ctx, s.options(o))
		if err == nil {
			err = s.verify(plan)
		}
		if err == nil {
			err = sequenceRequirement(o, plan)
		}
		if err != nil {
			reason, _ := configfile.RedactCommandOutput(err.Error())
			return reason
		}
		return ""
	}
}
