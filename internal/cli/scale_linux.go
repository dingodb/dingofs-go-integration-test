package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/metascale"
	"go.yaml.in/yaml/v3"
)

const scaleUsage = `       dingofs-test-runner scale plan (--case ID | --suite FILE)
       dingofs-test-runner scale run (--case ID | --suite FILE) --offline [--output NEW.jsonl]
       dingofs-test-runner scale run (--case ID | --suite FILE) --dedicated --mounts A,B[,C] --output NEW.jsonl [--client-pids PID_A,PID_B --max-fd-growth N --max-rss-kib-growth N --request-timeout 30s] [--mds-pid PID]
`

func scaleSelection(id, file string) ([]metascale.Plan, error) {
	if (id == "") == (file == "") {
		return nil, errors.New("select exactly one --case or --suite")
	}
	ids := []string{id}
	if file != "" {
		f, e := os.Open(file)
		if e != nil {
			return nil, e
		}
		defer f.Close()
		var s struct {
			Version           int
			Name, Environment string
			Cases             []string
		}
		dec := yaml.NewDecoder(f)
		dec.KnownFields(true)
		if e = dec.Decode(&s); e != nil {
			return nil, e
		}
		if s.Version != 1 || s.Environment != "any" || s.Name == "" || len(s.Cases) == 0 || dec.Decode(new(any)) != io.EOF {
			return nil, errors.New("invalid scale suite")
		}
		ids = s.Cases
	}
	var plans []metascale.Plan
	seen := map[string]bool{}
	for _, key := range ids {
		if seen[key] {
			return nil, fmt.Errorf("duplicate case %s", key)
		}
		seen[key] = true
		p, e := metascale.Lookup(key)
		if e != nil {
			return nil, e
		}
		plans = append(plans, p)
	}
	return plans, nil
}

func scaleMain(ctx context.Context, args []string, out, stderr io.Writer) int {
	fail := func(err error) int { fmt.Fprintln(stderr, err); return 2 }
	if len(args) == 0 || args[0] == "--help" {
		fmt.Fprint(out, scaleUsage)
		return 0
	}
	run := args[0] == "run"
	if !run && args[0] != "plan" {
		return fail(errors.New(scaleUsage))
	}
	f := flag.NewFlagSet("scale "+args[0], flag.ContinueOnError)
	f.SetOutput(stderr)
	id := f.String("case", "", "metadata case ID")
	suite := f.String("suite", "", "scale or stability suite YAML")
	var o metascale.Options
	var mounts, pids string
	if run {
		f.BoolVar(&o.Offline, "offline", false, "local bounded workload")
		f.BoolVar(&o.Dedicated, "dedicated", false, "use explicitly dedicated DingoFS mounts")
		f.StringVar(&mounts, "mounts", "", "comma-separated mount roots")
		f.DurationVar(&o.RequestTimeout, "request-timeout", 0, "maximum observed duration of a stability operation")
		f.IntVar(&o.MDSPID, "mds-pid", 0, "optional local MDS PID")
		f.StringVar(&pids, "client-pids", "", "client PIDs in mount order")
		f.Int64Var(&o.MaxFD, "max-fd-growth", -1, "per-client FD growth limit")
		f.Int64Var(&o.MaxRSSKiB, "max-rss-kib-growth", -1, "per-client RSS growth limit in KiB")
		f.StringVar(&o.Output, "output", "", "new JSONL report file")
	}
	if e := f.Parse(args[1:]); e != nil {
		if e == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if f.NArg() != 0 {
		return fail(errors.New("unexpected positional arguments"))
	}
	plans, e := scaleSelection(*id, *suite)
	if e != nil {
		return fail(e)
	}
	if !run {
		if e = json.NewEncoder(out).Encode(plans); e != nil {
			return fail(e)
		}
		return 0
	}
	if o.Offline == o.Dedicated {
		return fail(errors.New("select exactly one of --offline and --dedicated"))
	}
	if o.Offline && (mounts != "" || pids != "" || o.MaxFD != -1 || o.MaxRSSKiB != -1 || o.MDSPID != 0 || o.RequestTimeout != 0) {
		return fail(errors.New("offline mode rejects live parameters"))
	}
	if o.Dedicated {
		if o.Output == "" {
			return fail(errors.New("supply --output outside test mounts"))
		}
		o.Mounts = strings.Split(mounts, ",")
		if pids != "" {
			for _, s := range strings.Split(pids, ",") {
				pid, err := strconv.Atoi(s)
				if err != nil {
					return fail(err)
				}
				o.ClientPIDs = append(o.ClientPIDs, pid)
			}
		}
		needed := 0
		for _, p := range plans {
			needed = max(needed, p.Clients)
			if p.Duration != "" && (len(o.ClientPIDs) != p.Clients || o.MaxFD < 0 || o.MaxRSSKiB < 0 || o.RequestTimeout <= 0) {
				return fail(errors.New("24h workloads require client PIDs and both resource limits and --request-timeout"))
			}
		}
		if len(o.Mounts) != needed {
			return fail(fmt.Errorf("selection needs %d mounts", needed))
		}
		var ids []posix.Identity
		for _, m := range o.Mounts {
			identity, err := posix.Probe(m, o.Output)
			if err != nil {
				return fail(err)
			}
			ids = append(ids, identity)
		}
		if err := metascale.ValidateMounts(ids); err != nil {
			return fail(err)
		}
	}
	sink := out
	if o.Output != "" {
		file, err := os.OpenFile(o.Output, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
		if err != nil {
			return fail(err)
		}
		defer file.Close()
		sink = io.MultiWriter(file, out)
	}
	enc := json.NewEncoder(sink)
	o.Progress = func(s metascale.Snapshot) error { return enc.Encode(s) }
	for _, p := range plans {
		current := o
		if o.Dedicated {
			current.Mounts = o.Mounts[:p.Clients]
		}
		r, err := metascale.Run(ctx, p.ID, current)
		if e = enc.Encode(r); e != nil {
			return fail(e)
		}
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
	}
	return 0
}
