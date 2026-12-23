package cli

import (
	"flag"
	"fmt"
	"io"
	"maps"
	"slices"

	"dingofs-test/internal/config"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/sshcredentials"
)

// Never print credentials, private filenames or caller-supplied YAML errors.
func credentialsCommand(args []string, out, log io.Writer) int {
	if len(args) == 0 || args[0] != "check" {
		fmt.Fprintln(log, "usage: ./devtest credentials check [--target NAME]")
		return 2
	}
	f := flag.NewFlagSet("credentials check", flag.ContinueOnError)
	f.SetOutput(log)
	target := f.String("target", "", "public environment")
	if f.Parse(args[1:]) != nil || f.NArg() != 0 || f.NFlag() > 0 && *target == "" {
		return 2
	}
	present, hosts, users, err := sshcredentials.Check()
	if err != nil {
		fmt.Fprintln(log, err)
		return 2
	}
	if !present {
		fmt.Fprintln(out, "未配置 ssh.yaml，沿用原 SSH 认证。")
	} else {
		fmt.Fprintf(out, "SSH 凭据离线检查通过 · %d 台机器 · %d 个账号 · 未连接主机。\n", hosts, users)
	}
	if *target == "" {
		return 0
	}
	path, err := publicEnvironment(*target)
	if err != nil {
		fmt.Fprintln(log, err)
		return 2
	}
	inv, err := config.ReadRoutingInventory(path)
	if err != nil {
		fmt.Fprintln(log, err)
		return 2
	}
	show := func(name string, ep executor.RemoteEndpoint) error {
		method := "默认 SSH"
		if ep.PasswordFile != "" || ep.Password != "" || ep.IdentityFile != "" {
			method = "已有认证配置"
		} else {
			password, key, e := sshcredentials.Lookup(ep.Host, ep.Port)
			if e != nil {
				return e
			}
			if key != "" {
				method = "ssh.yaml 私钥"
			} else if password != "" {
				method = "ssh.yaml 密码"
			}
		}
		port := ep.Port
		if port == 0 {
			port = 22
		}
		fmt.Fprintf(out, "%s  %s:%d  %s\n", name, ep.Host, port, method)
		return nil
	}
	for _, name := range slices.Sorted(maps.Keys(inv.Hosts)) {
		if err := show(name, inv.Hosts[name]); err != nil {
			fmt.Fprintln(log, err)
			return 2
		}
	}
	if inv.Lock != nil && inv.Lock.Remote != nil {
		if err := show("协调节点", inv.Lock.Remote.Endpoint); err != nil {
			fmt.Fprintln(log, err)
			return 2
		}
	}
	return 0
}
