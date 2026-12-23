package cli

import (
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"dingofs-test/internal/config"
)

// Resolve short names only inside the public configuration trees. Explicit
// paths remain available through --config and --run-file.
func shortFile(tree, name string) (string, error) {
	name = strings.TrimSuffix(name, ".yaml")
	if !filepath.IsLocal(name) || filepath.Clean(name) != name || strings.HasPrefix(name, ".") || strings.Contains(name, "/.") {
		return "", fmt.Errorf("无效的 %s 名称 %q", tree, name)
	}
	path := filepath.Join("configs", tree, name+".yaml")
	if tree == "runs" {
		path = resolveRunPath(path)
	}
	if st, err := os.Stat(path); err != nil || !st.Mode().IsRegular() {
		return "", fmt.Errorf("找不到配置 %s", path)
	}
	return path, nil
}

func shortSuite(ref string) (string, string, error) {
	file, name, explicit := strings.Cut(ref, "#")
	path, err := shortFile("suites", file)
	if err != nil {
		return "", "", err
	}
	listing, err := config.ListFile(path)
	if err != nil {
		return "", "", err
	}
	names := slices.Sorted(maps.Keys(listing.Suites))
	if !explicit {
		if len(names) == 1 {
			name = names[0]
		} else if slices.Contains(names, "integration") {
			name = "integration"
		}
	}
	if !slices.Contains(names, name) {
		return "", "", fmt.Errorf("请用 --suite %s#名称 指定套件，可选 %s", file, strings.Join(names, ", "))
	}
	return path, name, nil
}

// Forward the original options (including repeated values) to the normal
// integration parser so its conflict checks and authorization flags still apply.
func integrationArgs(f *flag.FlagSet, args []string) ([]string, error) {
	if f.NArg() != 0 || args[0] == "preflight" {
		return nil, fmt.Errorf("快捷入口仅支持 plan 和 run，请检查多余参数")
	}
	out := []string{args[0]}
	env := f.Lookup("environment").Value.String()
	var embeddedEnv, sequenceDefault bool
	explicit := map[string]bool{}
	f.Visit(func(opt *flag.Flag) { explicit[opt.Name] = true })
	seen := map[string]bool{}
	for i := 1; i < len(args); i++ {
		raw := args[i]
		if raw == "--" {
			break
		}
		key, value, inline := strings.Cut(strings.TrimLeft(raw, "-"), "=")
		option := f.Lookup(key)
		if option == nil {
			return nil, fmt.Errorf("unknown option %s", raw)
		}
		if !inline {
			if b, ok := option.Value.(interface{ IsBoolFlag() bool }); ok && b.IsBoolFlag() {
				value = "true"
			} else {
				i++
				value = args[i]
			}
		}
		if oneOf(key, "run", "suite", "target", "profile", "all-profiles") && seen[key] {
			return nil, fmt.Errorf("duplicate --%s", key)
		}
		seen[key] = true
		switch key {
		case "integration", "managed":
			if !explicit["run"] || seen["integration"] && seen["managed"] || f.Lookup("attached").Value.String() == "true" || explicit["mount"] {
				return nil, fmt.Errorf("invalid mode --%s", key)
			}
		case "target":
			if env != "" || value == "" {
				return nil, fmt.Errorf("请指定一个 --target 或 --environment")
			}
			var err error
			env, err = publicEnvironment(value)
			if err != nil {
				return nil, err
			}
		case "environment":
			if value == "" {
				return nil, fmt.Errorf("empty --environment")
			}
		case "run":
			path, err := shortFile("runs", value)
			if err != nil {
				return nil, err
			}
			embeddedEnv = config.RunFileVersion(path) == 2
			// The historical cluster aliases retain their pinned-target contract.
			if embeddedEnv && path == filepath.Join("configs", "runs", strings.TrimSuffix(value, ".yaml")+".yaml") {
				sequenceDefault, err = config.SequenceHasDefault(path)
				if err != nil {
					return nil, err
				}
				embeddedEnv = !sequenceDefault
			}
			out = append(out, "--run-file="+path)
		case "suite":
			path, name, err := shortSuite(value)
			if err != nil {
				return nil, err
			}
			out = append(out, "--config="+path, "--suite="+name)
		default:
			out = append(out, "--"+key+"="+value)
		}
	}
	if sequenceDefault && env == "" {
		return out, nil
	}
	if embeddedEnv {
		if env != "" {
			return nil, fmt.Errorf("该 Run 已绑定执行环境，请去掉 --target 或 --environment")
		}
		return out, nil
	}
	if env == "" {
		env = config.ResolveInventoryPath(os.Getenv("DINGOFS_TEST_ENVIRONMENT"))
	}
	if env == "" {
		var err error
		env, err = publicEnvironment("")
		if err != nil {
			return nil, err
		}
	}
	return append(out, "--environment="+env), nil
}
