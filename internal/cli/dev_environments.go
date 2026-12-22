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
	store40Target = "40-dingofs-DingoStore"
	store40ID     = "40-dingofs"

	devEnvironmentDir = "configs/environments"
	// The previous station default used node16 and the cluster16 MDS.
	defaultDevTarget = "16-TiKV"
)

// Normalize historical names for lookups without rewriting archived runs.
func canonicalTargetID(id string) string {
	switch id {
	case "cluster16", defaultDevTarget:
		return "16-tikv"
	case "40-dingostore", "cluster40", store40Target:
		return store40ID
	}
	return id
}

// Named targets always refer to the shared inventory. Private aliases must
// never shadow an operator's explicit cluster selection.
func publicEnvironment(target string) (string, error) {
	switch canonicalTargetID(target) {
	case "16-tikv":
		target = defaultDevTarget
	case store40ID:
		target = store40Target
	}
	if target == "" {
		target = defaultDevTarget
	}
	if !targetName.MatchString(target) {
		return "", fmt.Errorf("invalid target name")
	}
	path, err := filepath.Abs(filepath.Join(devEnvironmentDir, target+".yaml"))
	if err != nil {
		return "", err
	}
	st, err := os.Lstat(path)
	if os.IsNotExist(err) && target != store40Target && target != defaultDevTarget {
		// Only the integration directory is public. Never search dedicated/.
		name := target
		if prefix, ok := strings.CutSuffix(name, "-tikv"); ok {
			name = prefix + "-TiKV"
		} else if !strings.HasSuffix(name, "-TiKV") && !strings.HasSuffix(name, "-DingoStore") {
			name += "-DingoStore"
		}
		path = filepath.Join(filepath.Dir(path), "managed", name+".yaml")
		st, err = os.Lstat(path)
	}
	if err != nil {
		return "", err
	}
	if !st.Mode().IsRegular() {
		return "", fmt.Errorf("%s is not a regular environment file", path)
	}
	return path, nil
}

func devEnvironments(args []string, out, log io.Writer) int {
	names := map[string]bool{}
	if len(args) == 2 && args[0] == "show" {
		names[args[1]] = true
	} else if len(args) == 0 || len(args) == 1 && args[0] == "list" {
		for _, dir := range []string{devEnvironmentDir, filepath.Join(devEnvironmentDir, "managed")} {
			entries, err := os.ReadDir(dir)
			if os.IsNotExist(err) && dir != devEnvironmentDir {
				continue
			}
			if err != nil {
				fmt.Fprintln(log, err)
				return 2
			}
			for _, file := range entries {
				name, ok := strings.CutSuffix(file.Name(), ".yaml")
				if file.Name() != config.StorageFilename && ok && file.Type().IsRegular() && targetName.MatchString(name) {
					names[name] = true
				}
			}
		}
	} else {
		fmt.Fprintln(log, "./devtest environments [list | show NAME]")
		return 2
	}
	var sorted []string
	for name := range names {
		sorted = append(sorted, name)
	}
	slices.Sort(sorted)
	if len(sorted) == 0 {
		fmt.Fprintln(log, "未找到环境，请查看 configs/environments/README.md")
		return 2
	}
	code := 0
	for _, name := range sorted {
		path, err := publicEnvironment(name)
		if err != nil {
			fmt.Fprintln(log, name, err)
			code = 2
			continue
		}
		info, err := config.ReadDevModes(path)
		if err != nil {
			fmt.Fprintln(log, name, "无法解析环境，请检查配置", path)
			code = 2
			continue
		}
		fmt.Fprintf(out, "%s  id=%s  %s  %s\n", envStem(path), info.ID, devModeLabel(info), path)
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
		*path = os.Getenv("DINGOFS_TEST_ENVIRONMENT")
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
