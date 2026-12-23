package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"dingofs-test/internal/config"
)

const (
	store40ID = "40-dingofs"

	devEnvironmentDir = "configs/environments"
	// The previous station default used node16 and the cluster16 MDS.
	defaultDevTarget = "16-tikv"
)

// Normalize historical names for lookups without rewriting archived runs.
func canonicalTargetID(id string) string {
	switch id {
	case "cluster16":
		return "16-tikv"
	case "40-dingostore", "cluster40":
		return store40ID
	}
	return config.InventoryID(id)
}

// Named targets always refer to the shared inventory. Private aliases must
// never shadow an operator's explicit cluster selection.
func publicEnvironment(target string) (string, error) {
	path, _, err := publicInventory(target)
	return path, err
}

func publicInventory(target string) (string, config.DevModes, error) {
	var empty config.DevModes
	if target == "40-dingostore" {
		return "", empty, fmt.Errorf("旧别名 40-dingostore 有歧义，请指定 40-dingofs（原 cluster40）或 40（原 40-DingoStore）")
	}
	target = canonicalTargetID(target)
	if target == "" {
		target = defaultDevTarget
	}
	if !targetName.MatchString(target) || target+".yaml" == config.StorageFilename {
		return "", empty, fmt.Errorf("invalid target name")
	}
	path, err := filepath.Abs(filepath.Join(devEnvironmentDir, target+".yaml"))
	if err != nil {
		return "", empty, err
	}
	st, err := os.Lstat(path)
	if err != nil {
		return "", empty, err
	}
	if !st.Mode().IsRegular() {
		return "", empty, fmt.Errorf("%s is not a regular environment file", path)
	}
	info, err := config.ReadDevModes(path)
	if err != nil {
		return "", empty, err
	}
	if info.Deployment != "" && info.Deployment != target {
		return "", empty, fmt.Errorf("%s 与 deployment_ref %q 不一致", path, info.Deployment)
	}
	return path, info, nil
}

// Public discovery is deliberately non-recursive. Credentials, templates and
// dedicated fault inventories never participate in ordinary target selection.
func publicNames() ([]string, error) {
	entries, err := os.ReadDir(devEnvironmentDir)
	if err != nil {
		return nil, err
	}
	var names []string
	seen := map[string]string{}
	for _, f := range entries {
		name, ok := strings.CutSuffix(f.Name(), ".yaml")
		if !ok || f.Name() == config.StorageFilename {
			continue
		}
		if !f.Type().IsRegular() || !targetName.MatchString(name) || canonicalTargetID(name) != name {
			return nil, fmt.Errorf("invalid or reserved public inventory name %q", f.Name())
		}
		key := strings.ToLower(name)
		if old := seen[key]; old != "" {
			return nil, fmt.Errorf("ambiguous public inventories %s and %s", old, name)
		}
		seen[key] = name
		names = append(names, name)
	}
	slices.Sort(names)
	return names, nil
}

func devEnvironments(args []string, out, log io.Writer) int {
	var sorted []string
	if len(args) == 2 && args[0] == "show" {
		sorted = []string{args[1]}
	} else if len(args) == 0 || len(args) == 1 && args[0] == "list" {
		var err error
		sorted, err = publicNames()
		if err != nil {
			fmt.Fprintln(log, err)
			return 2
		}
	} else {
		fmt.Fprintln(log, "./devtest environments [list | show NAME]")
		return 2
	}
	if len(sorted) == 0 {
		fmt.Fprintln(log, "未找到环境，请查看 configs/environments/README.md")
		return 2
	}
	code := 0
	for _, name := range sorted {
		path, info, err := publicInventory(name)
		if err != nil {
			fmt.Fprintln(log, name, err)
			code = 2
			continue
		}
		fmt.Fprintf(out, "%s  id=%s  %s  shared=%d pools=%d workers=%d  %s\n", envStem(path), info.ID, devModeLabel(info), info.BorrowedGroups, info.IsolatedPools, info.Workers, path)
		if len(args) == 2 {
			for i, m := range info.Mounts {
				host := m.Worker
				if host == "" {
					host = "local"
				}
				fmt.Fprintf(out, "  client%d %s %s\n", i+1, host, m.Path)
			}
			if info.DevMDS != "" {
				fmt.Fprintf(out, "  dev mds=%s hosts=%v\n", info.DevMDS, info.DevHosts)
			}
			if len(info.Managed) > 0 {
				fmt.Fprintf(out, "  integration mds=%v hosts=%v\n", info.IntegrationMDS, info.Managed)
			}
		}
	}
	return code
}
func devModeLabel(m config.DevModes) string {
	var modes []string
	if len(m.Mounts) > 0 {
		modes = append(modes, fmt.Sprintf("attached(%d)", len(m.Mounts)))
	}
	if m.DevMDS != "" {
		modes = append(modes, "dev")
	}
	if len(m.Managed) > 0 {
		modes = append(modes, "integration")
	}
	if len(modes) == 0 {
		return "需指定 --mount 或专项配置"
	}
	return strings.Join(modes, " + ")
}

// Managed is the default on mixed sites. Startup options require managed
// resources and never silently replace a borrowed process.
func resolveDevMode(d *devOptions, path *string, managed bool) error {
	if d.target != "" && *path != "" {
		return fmt.Errorf("--target and --environment are mutually exclusive")
	}
	if d.target == "" && *path == "" {
		*path = config.ResolveInventoryPath(os.Getenv("DINGOFS_TEST_ENVIRONMENT"))
	}
	if *path == "" {
		p, err := publicEnvironment(d.target)
		if err != nil {
			return err
		}
		*path = p
	}
	d.target = ""
	info, err := config.ReadDevModes(*path)
	if err != nil {
		return err
	}
	if len(info.Managed) > 0 {
		return nil
	}
	if managed {
		return fmt.Errorf("managed overrides require managed hosts; cannot replace attached clients")
	}
	switch len(info.Mounts) {
	case 0:
		return fmt.Errorf("no configured client topology; supply --mount")
	case 1:
		d.mount = info.Mounts[0].Path
		d.worker = info.Mounts[0].Worker
	case 2:
		d.attached = true
	default:
		return fmt.Errorf("select one or two mounts explicitly using --mount")
	}
	return nil
}

// Keep compatibility at the CLI boundary, before a command records its inputs.
func inventoryPathArgs(args []string) []string {
	var result []string
	for i, arg := range args {
		if arg == "--" {
			break
		}
		key, value, inline := strings.Cut(arg, "=")
		if key != "--environment" && key != "-environment" {
			continue
		}
		index, prefix := i, key+"="
		if !inline {
			if i+1 >= len(args) {
				break
			}
			index, prefix, value = i+1, "", args[i+1]
		}
		if path := config.ResolveInventoryPath(value); path != value {
			if result == nil {
				result = slices.Clone(args)
			}
			result[index] = prefix + path
		}
	}
	if result != nil {
		return result
	}
	return args
}
