package cli

import (
	"context"
	"fmt"
	"io"
	"maps"
	"path/filepath"
	"slices"
	"time"

	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/config"
)

type inspectedGroup struct {
	Name     string            `json:"name"`
	MDS      string            `json:"mds,omitempty"`
	Clients  []string          `json:"clients,omitempty"`
	Expected []string          `json:"expected_members,omitempty"`
	Status   string            `json:"status"`
	Members  []inspectedMember `json:"members,omitempty"`
	Missing  []string          `json:"missing_members,omitempty"`
	Note     string            `json:"note,omitempty"`
}
type inspectedMember struct {
	Endpoint   string  `json:"endpoint"`
	State      int     `json:"state"`
	Status     string  `json:"status"`
	Weight     float64 `json:"weight"`
	Unexpected bool    `json:"unexpected,omitempty"`
}

type memberQuery func(context.Context, cachegroup.Spec, string, bool) (cachegroup.Snapshot, error)

// Query a configured management endpoint only. The current MDS may be a
// different node of the same cluster. Never trust a client-supplied command.
func (r *inspection) inspectGroups(ctx context.Context, info config.DevModes, online bool, query memberQuery) {
	mds := ""
	if len(info.IntegrationMDS) == 1 {
		mds = info.IntegrationMDS[0]
	}
	groups := map[string]*inspectedGroup{}
	for name, expected := range info.CacheGroups {
		groups[name] = &inspectedGroup{Name: name, MDS: mds, Status: "declared", Expected: expected}
	}
	for i := range r.Mounts {
		c := &r.Mounts[i]
		if c.RemoteCache != "enabled" {
			continue
		}
		if mds == "" || c.MDS != mds && !slices.Contains(c.MDSAddresses, mds) {
			c.CacheNote = "client MDS not matched to integration inventory"
			continue
		}
		if groups[c.CacheGroup] == nil {
			groups[c.CacheGroup] = &inspectedGroup{Name: c.CacheGroup, MDS: mds}
		}
		g := groups[c.CacheGroup]
		g.Clients = append(g.Clients, c.Role)
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	for _, name := range slices.Sorted(maps.Keys(groups)) {
		g := groups[name]
		if online {
			g.Status = "UNKNOWN"
			if mds == "" || !filepath.IsAbs(info.DingoBinary) {
				g.Note = "missing MDS or management tool"
			} else if s, err := query(ctx, cachegroup.Spec{QueryEndpoint: info.QueryEndpoint, Name: name, DingoBinary: info.DingoBinary}, mds, false); err != nil {
				g.Note = "member query failed"
			} else {
				g.evaluate(s.Members)
			}
		}
		r.Groups = append(r.Groups, *g)
	}
}

func (g *inspectedGroup) evaluate(members []cachegroup.Member) {
	g.Status = "READY"
	if len(members) == 0 {
		g.Status = "DEGRADED"
		g.Note = "empty group"
	}
	seen := map[string]bool{}
	for _, m := range members {
		seen[m.Endpoint] = true
		x := inspectedMember{Endpoint: m.Endpoint, State: m.State, Weight: m.Weight, Status: "ONLINE", Unexpected: len(g.Expected) > 0 && !slices.Contains(g.Expected, m.Endpoint)}
		switch m.State {
		case 1:
			if m.Weight <= 0 {
				x.Status = "NO_WEIGHT"
			}
		case 3:
			x.Status = "OFFLINE"
		default:
			x.Status = "UNKNOWN"
		}
		if x.Status != "ONLINE" || x.Unexpected {
			g.Status = "DEGRADED"
		}
		g.Members = append(g.Members, x)
	}
	for _, ep := range g.Expected {
		if !seen[ep] {
			g.Missing = append(g.Missing, ep)
			g.Status = "DEGRADED"
		}
	}
}

func (g inspectedGroup) write(out io.Writer) {
	fmt.Fprintf(out, "cache_group=%s mds=%s status=%s clients=%v", g.Name, g.MDS, g.Status, g.Clients)
	if g.Status == "declared" {
		fmt.Fprintf(out, " expected_members=%v", g.Expected)
	}
	if g.Note != "" {
		fmt.Fprintf(out, " note=%q", g.Note)
	}
	fmt.Fprintln(out)
	for _, m := range g.Members {
		fmt.Fprintf(out, "  %s %s state=%d weight=%g", m.Endpoint, m.Status, m.State, m.Weight)
		if m.Unexpected {
			fmt.Fprint(out, " unexpected")
		}
		fmt.Fprintln(out)
	}
	for _, ep := range g.Missing {
		fmt.Fprintf(out, "  %s MISSING\n", ep)
	}
}
