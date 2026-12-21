package cli

import (
	"dingofs-test/internal/config"
	"flag"
	"fmt"
	"io"
	"maps"
	"slices"
	"text/tabwriter"
)

func configPreview(args []string, out, log io.Writer) int {
	if len(args) == 0 || args[0] != "show" && args[0] != "diff" {
		fmt.Fprintln(log, "usage: ./devtest config show --target ENV | config diff --left ENV --right ENV")
		return 2
	}
	diff := args[0] == "diff"
	fs := flag.NewFlagSet("config "+args[0], flag.ContinueOnError)
	fs.SetOutput(log)
	var opt config.PreviewOptions
	fs.StringVar(&opt.Component, "component", "client", "client 或 remote-cache")
	fs.StringVar(&opt.Host, "host", "", "主机别名")
	fs.StringVar(&opt.Profile, "profile", "", "客户端测试预设")
	fs.StringVar(&opt.Pool, "pool", "", "缓存池或用途")
	fs.StringVar(&opt.Node, "node", "", "缓存节点 ID")
	var left, right string
	if diff {
		fs.StringVar(&left, "left", "", "左侧环境")
		fs.StringVar(&right, "right", "", "右侧环境")
	} else {
		fs.StringVar(&left, "target", "", "环境")
	}
	if err := fs.Parse(args[1:]); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if fs.NArg() != 0 || left == "" || diff && right == "" {
		fs.Usage()
		return 2
	}
	preview := func(id string) (config.Preview, error) {
		path, err := publicEnvironment(id)
		if err != nil {
			return nil, err
		}
		return config.PreviewConfig(path, opt)
	}
	a, err := preview(left)
	if err != nil {
		fmt.Fprintln(log, err)
		return 2
	}
	var b config.Preview
	if diff {
		b, err = preview(right)
		if err != nil {
			fmt.Fprintln(log, err)
			return 2
		}
	}
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	defer w.Flush()
	fmt.Fprintf(w, "参数\t%s\t来源", left)
	if diff {
		fmt.Fprintf(w, "\t%s\t来源", right)
	}
	fmt.Fprintln(w)
	keys := maps.Clone(a)
	maps.Copy(keys, b)
	for _, k := range slices.Sorted(maps.Keys(keys)) {
		x, y := a[k], b[k]
		if diff && x == y {
			continue
		}
		fmt.Fprintf(w, "%s\t%s\t%s", k, x.Value, x.Source)
		if diff {
			fmt.Fprintf(w, "\t%s\t%s", y.Value, y.Source)
		}
		fmt.Fprintln(w)
	}
	return 0
}
