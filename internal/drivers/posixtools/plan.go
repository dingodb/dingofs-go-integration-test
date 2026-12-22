// Package posixtools drives pinned external tools on dedicated DingoFS mounts.
package posixtools

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math/big"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

const Usage = "       dingofs-test-runner posix report --from DIR --output DIR\n" + "       dingofs-test-runner posix plan|precheck|run [--tool all|fsx|fsstress|xfstests] [--profile smoke|nightly|regression|probe|qualification|slow_recheck|known_issues] [--probe-results FILE] [--allow-host-vm-changes] [--case generic/001] [--seed N] [--environment 16|16-minio|16-bj-minio] [--config-dir configs/posix]\n"

type profile struct {
	Runtime   int `yaml:"runtime_seconds"`
	Seeds     []int
	Random    bool `yaml:"random_seed"`
	MaxFile   int  `yaml:"max_file_len"`
	MaxOp     int  `yaml:"max_op_len"`
	Ops       int  `yaml:"num_ops"`
	Processes int
	Round     int `yaml:"cleanup_round_timeout_seconds"`
	Total     int `yaml:"cleanup_total_timeout_seconds"`
	Stalled   int `yaml:"cleanup_stalled_rounds"`
}

type binary struct {
	Binary, SHA256 string
	Profiles       map[string]profile
}

type entry struct {
	Case, Qualification string
	Timeout             int
	Tags                []string
}

type config struct {
	Environment string
	Dir         string
	Probe       string
	AllowHostVM bool
	Env         struct {
		Host, MDS   string
		Root        string `yaml:"mount_root"`
		Filesystems map[string]string
		Pool        poolConfig
	}
	Versions struct {
		Results       string `yaml:"results_root"`
		Fsx, Fsstress binary
		Xfstests      struct {
			Root, Check string
			Helper      string `yaml:"mount_helper"`
			Conf        string `yaml:"mount_helper_conf"`
			Hash        string `yaml:"mount_helper_sha256"`
		}
	}
	List struct {
		Xfstests struct {
			Runs     int      `yaml:"required_qualification_runs"`
			Commit   string   `yaml:"git_commit"`
			Exclude  []string `yaml:"exclude_features"`
			Patterns []string `yaml:"forbidden_source_patterns"`
			Include  []entry
			Profiles map[string][]string
		}
	}
	Stress struct {
		Allowed   map[string]int `yaml:"allowed_operations"`
		Forbidden []string       `yaml:"forbidden_operations"`
	}
}

type job struct {
	BlockedReason              string `json:",omitempty"`
	Tool, Profile, ID, Version string
	Seed, Seconds              int
}

type options struct {
	dir, tool, profile, id string
	seed                   int
	probe                  string
}

func load(dir, environment string) (config, error) {
	c := config{Dir: dir, Environment: environment}
	if !slices.Contains([]string{"16", "16-minio", "16-bj-minio"}, environment) {
		return c, fmt.Errorf("unknown POSIX environment %q", environment)
	}
	for name, dst := range map[string]any{"env_16_posix": &c.Env, "suite_versions": &c.Versions, "xfstests_allowlist": &c.List, "fsstress_operations": &c.Stress} {
		b, err := os.ReadFile(filepath.Join(dir, name+".yaml"))
		if err != nil {
			return c, err
		}
		if err = yaml.Unmarshal(b, dst); err != nil {
			return c, fmt.Errorf("%s: %w", name, err)
		}
	}
	if c.Env.Root != "/home/dingofs/posix-mounts" || c.Env.Host != "10.220.32.16" || c.Env.MDS == "" || c.Versions.Results != "/mnt/disk3/dingofs/posix-results" {
		return c, fmt.Errorf("invalid env_16_posix paths or host")
	}
	for k, v := range map[string]string{"test": "xftest", "scratch": "xfscratch", "fsx": "fsx-test", "fsstress": "fsstress-test"} {
		if c.Env.Filesystems[k] != v {
			return c, fmt.Errorf("unexpected %s filesystem", k)
		}
	}
	if err := c.Env.Pool.validate(); err != nil {
		return c, err
	}
	if environment != "16" {
		c.Env.Pool.suffix(strings.TrimPrefix(environment, "16"))
		for k, v := range c.Env.Filesystems {
			c.Env.Filesystems[k] = v + strings.TrimPrefix(environment, "16")
		}
	}
	return c, nil
}

func (c config) ops() ([]string, error) {
	var names, args []string
	for name, n := range c.Stress.Allowed {
		if n < 1 || !regexp.MustCompile(`^[a-z][a-z0-9_]*$`).MatchString(name) || slices.Contains(c.Stress.Forbidden, name) {
			return nil, fmt.Errorf("invalid operation %s", name)
		}
		names = append(names, name)
	}
	if len(names) == 0 {
		return nil, fmt.Errorf("empty fsstress allowlist")
	}
	slices.Sort(names)
	for _, name := range names {
		args = append(args, "-f", fmt.Sprintf("%s=%d", name, c.Stress.Allowed[name]))
	}
	return args, nil
}

func (c config) bin(tool string) binary {
	if tool == "fsx" {
		return c.Versions.Fsx
	}
	return c.Versions.Fsstress
}

func (c config) plan(o options) ([]job, error) {
	var jobs []job
	if o.profile != "smoke" && o.profile != "nightly" {
		if o.tool != "xfstests" || o.seed != 0 {
			return nil, fmt.Errorf("select --tool xfstests for %s", o.profile)
		}
		return c.xfPlan(o)
	}
	if o.id != "" && o.tool != "xfstests" || o.seed < 0 || o.seed > 2147483647 || o.seed != 0 && o.tool != "fsx" && o.tool != "fsstress" {
		return nil, fmt.Errorf("specify one matching tool for --case or --seed")
	}
	for _, tool := range []string{"fsx", "fsstress", "xfstests"} {
		if tool != o.tool && o.tool != "all" {
			continue
		}
		if tool == "xfstests" {
			if o.profile == "nightly" && o.tool == "all" {
				continue
			}
			xf, err := c.xfPlan(o)
			if err != nil {
				return nil, err
			}
			jobs = append(jobs, xf...)
			continue
		}
		b := c.bin(tool)
		p := b.Profiles[o.profile]
		if p.Runtime <= 0 || len(p.Seeds) == 0 || !filepath.IsAbs(b.Binary) || len(b.SHA256) != 64 {
			return nil, fmt.Errorf("invalid %s profile %q", tool, o.profile)
		}
		if tool == "fsstress" {
			if _, err := c.ops(); err != nil {
				return nil, err
			}
			if p.Processes <= 0 || p.Round <= 0 || p.Total <= 0 || p.Stalled <= 0 {
				return nil, fmt.Errorf("invalid stress limits")
			}
		} else if p.MaxFile <= 0 || p.MaxOp <= 0 || p.Ops <= 0 {
			return nil, fmt.Errorf("invalid fsx bounds")
		}
		seeds := slices.Clone(p.Seeds)
		if o.seed > 0 {
			seeds = []int{o.seed}
		} else if p.Random {
			v, err := rand.Int(rand.Reader, big.NewInt(2000000000))
			if err != nil {
				return nil, err
			}
			seeds = append(seeds, int(v.Int64())+1)
		}
		used := map[int]bool{}
		for _, s := range seeds {
			if used[s] || s <= 0 || s > 2147483647 {
				return nil, fmt.Errorf("invalid seed")
			}
			used[s] = true
			jobs = append(jobs, job{Tool: tool, Profile: o.profile, ID: fmt.Sprintf("seed-%d", s), Version: b.SHA256, Seed: s, Seconds: p.Runtime})
		}
	}
	if len(jobs) == 0 {
		return nil, fmt.Errorf("no matching POSIX jobs")
	}
	return jobs, nil
}

func Main(ctx context.Context, args []string, out, errOut io.Writer) int {
	if len(args) > 0 && args[0] == "report" {
		return rebuild(args[1:], out, errOut)
	}
	if len(args) == 0 || !slices.Contains([]string{"plan", "precheck", "run"}, args[0]) {
		fmt.Fprint(errOut, Usage)
		return 2
	}
	f := flag.NewFlagSet("posix", flag.ContinueOnError)
	f.SetOutput(errOut)
	var o options
	f.StringVar(&o.dir, "config-dir", "configs/posix", "configuration directory")
	f.StringVar(&o.tool, "tool", "all", "all, fsx, fsstress, xfstests")
	f.StringVar(&o.profile, "profile", "smoke", "test profile")
	f.StringVar(&o.id, "case", "", "comma-separated case IDs")
	f.IntVar(&o.seed, "seed", 0, "replay one seed")
	environment := f.String("environment", "16", "16, 16-minio or 16-bj-minio")
	f.StringVar(&o.probe, "probe-results", "", "successful probe results.json for qualification")
	allowVM := f.Bool("allow-host-vm-changes", false, "allow xfstests to drop host caches and change VM dirty ratios")
	dry := f.Bool("dry-run", false, "print plan only")
	if f.Parse(args[1:]) != nil || f.NArg() != 0 {
		return 2
	}
	c, err := load(o.dir, *environment)
	c.Probe = o.probe
	c.AllowHostVM = *allowVM
	var jobs []job
	if err == nil {
		jobs, err = c.plan(o)
	}
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 2
	}
	if args[0] == "plan" || *dry {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		err = enc.Encode(struct {
			Environment any
			Jobs        []job
		}{c.Env, jobs})
	} else {
		err = c.execute(ctx, jobs, args[0] == "run", out)
	}
	if err != nil {
		fmt.Fprintln(errOut, strings.TrimSpace(err.Error()))
		return 1
	}
	return 0
}
