// Package metascale executes dedicated metadata scale and stability cases.
package metascale

import (
	"fmt"
	"strconv"
	"strings"

	"dingofs-test/internal/cases"
)

type Plan struct {
	ID                      string
	Operation               string
	Counts                  []int
	Clients, Workers, Batch int
	Duration                string
	Parameters              map[string]string
}

func Lookup(id string) (Plan, error) {
	d, err := cases.MetadataScaleDefinition(id)
	if err != nil {
		return Plan{}, err
	}
	p := d.Parameters
	x := Plan{ID: id, Parameters: p, Clients: 2}
	name := strings.Split(id, ".")[2]
	if p["page_size"] != "257" || p["visibility_window"] != "10s" || p["settle"] != "10s" {
		return x, fmt.Errorf("unsupported scan or timing parameters in %s", id)
	}
	if strings.HasSuffix(name, "_boundary") {
		expected := map[string]string{"page_boundary": "256,257,258,513,514,515", "count_boundary": "65535,65536,65537"}[name]
		if expected == "" || p["entry_counts"] != expected {
			return x, fmt.Errorf("invalid boundary %s", id)
		}
		x.Operation = name
		for _, s := range strings.Split(expected, ",") {
			n, _ := strconv.Atoi(s)
			x.Counts = append(x.Counts, n)
		}
		return x, nil
	}
	i := strings.LastIndexByte(name, '_')
	if i < 1 {
		return x, fmt.Errorf("missing tier %s", id)
	}
	op, tier := name[:i], name[i+1:]
	n := map[string]int{"10k": 10000, "100k": 100000, "1m": 1000000, "24h": 10000}[tier]
	if n == 0 || (tier == "24h") != strings.HasPrefix(id, "stability.") {
		return x, fmt.Errorf("invalid tier %s", id)
	}
	x.Operation = op
	x.Counts = []int{n}
	want := map[string]string{"entry_count": strconv.Itoa(n), "directory": "wide"}
	if tier == "24h" {
		x.Duration = "24h"
		want["duration"] = x.Duration
		want["sample_interval"] = "60s"
		want["checkpoint_interval"] = "1h"
		want["fd_budget_env"] = "DINGOFS_SCALE_MAX_FD_GROWTH"
		want["rss_kib_budget_env"] = "DINGOFS_SCALE_MAX_RSS_KIB_GROWTH"
	}
	if strings.HasPrefix(op, "hot") {
		x.Workers = map[string]int{"10k": 4, "100k": 16, "1m": 32, "24h": 16}[tier]
		want["workers_per_writer"] = strconv.Itoa(x.Workers)
		if n >= 100000 {
			x.Clients = 3
		}
	}
	want["clients"] = strconv.Itoa(x.Clients)
	if op == "random_lookup" || op == "mixed" {
		want["seed"] = "20261230"
	}
	switch op {
	case "mixed":
		want["operations_per_client"] = "100"
	case "large_directory", "move_tree", "recursive_delete", "bulk_unlink":
		if tier != "24h" {
			want["sample_count"] = "33"
			switch op {
			case "large_directory":
				want["rounds"] = "1"
			case "move_tree":
				want["directory"] = "left/wide"
			case "recursive_delete":
				want["directory"] = "tree/wide"
			}
		} else {
			x.Batch = n / 10
		}
	case "random_lookup", "rename", "cross_parent_rename", "recreate", "readdir_mutation", "hot_create", "hot_unlink", "hot_rename", "hot_mixed", "hotspot":
		x.Batch = n / 10
		if op == "recreate" && tier == "24h" {
			x.Batch = 16
		}
	default:
		return x, fmt.Errorf("no workload for %s", id)
	}
	if x.Batch > 0 {
		want["batch_count"] = strconv.Itoa(x.Batch)
	}
	for key, v := range want {
		if p[key] != v {
			return x, fmt.Errorf("%s requires %s=%s", id, key, v)
		}
	}
	return x, nil
}
