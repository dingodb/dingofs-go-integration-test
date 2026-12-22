package external

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

const networkScriptDigest = "aaac4adb7c55a33ca5ae230b8bccb3edbed0164d733249194654af070ad8d778"

// A failed post-injection assertion triggers the tool's EXIT trap before
// it returns a UID. The lifecycle execution ID was the UID sent to chaosd.
// Only accept that exact UUID, action and host. A destroyed record still
// requires the original script's qdisc and per-UID residue checks.
const networkRecovery = `  uid="${lifecycle_state_uid}"
  if [ -z "${uid}" ] || [ "${uid}" = "null" ]; then
    [[ "${lifecycle_execution_id}" =~ ^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$ ]] || exit 1
    [[ "${uuid}" = "null" || -z "${uuid}" ]] || exit 1
    record=$(run_observer_ssh "${ssh_user}" "${agent_host}" "sudo -n /usr/local/bin/chaosd search '${lifecycle_execution_id}'")
    lifecycle_status=$(printf '%s\n' "${record}" | awk -v target="${lifecycle_execution_id}" -v mode="${action}" '$1==target && $2=="network" && $3==mode {print $4}')
    case "${lifecycle_status}" in
      destroyed) chaos_recovered=true ;;
      success) ;;
      *) exit 1 ;;
    esac
    uid="${lifecycle_execution_id}"
  fi
`

//go:embed partition_cleanup.sh
var partitionCleanup string

// The pinned partition implementation checks only the parent jump. Once it
// is gone, the detached DROP rule may still own the per-execution ipset.
func patchPartitionCleanup(raw []byte) ([]byte, error) {
	anchor := []byte(`    elif [[ "${action}" =~ ^(corrupt|delay|duplicate|loss)$ ]]; then`)
	if bytes.Count(raw, anchor) != 1 {
		return nil, fmt.Errorf("unexpected partition recovery binding")
	}
	cleanup := `      [[ "${uid}" == "${lifecycle_execution_id}" && "${uid}" =~ ^[a-f0-9-]{36}$ ]] || exit 2
      [[ "${device}" =~ ^[A-Za-z0-9_.:-]+$ ]] || exit 2
      run_observer_ssh "${ssh_user}" "${agent_host}" "bash -s -- '${uid}' '${device}'" <<'GO_AUTO_PARTITION'
` + partitionCleanup + `GO_AUTO_PARTITION
`
	return bytes.Replace(raw, anchor, append([]byte(cleanup), anchor...), 1), nil
}

func (c *client) networkCatalog(dir string) error {
	scripts := filepath.Join(c.root, "chaos_scripts")
	raw, err := os.ReadFile(filepath.Join(scripts, "network_chaos.sh"))
	if err != nil {
		return err
	}
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != networkScriptDigest {
		return fmt.Errorf("unverified network lifecycle script")
	}
	start := bytes.Index(raw, []byte(`  uid="${lifecycle_state_uid}"`))
	end := bytes.Index(raw, []byte("  if recover_chaos; then"))
	if start < 0 || end < start {
		return fmt.Errorf("unexpected network recovery binding")
	}
	patched := bytes.Join([][]byte{raw[:start], []byte(networkRecovery), raw[end:]}, nil)
	patched, err = patchPartitionCleanup(patched)
	if err != nil {
		return err
	}
	script := filepath.Join(dir, "network_chaos.sh")
	if err = os.WriteFile(script, patched, 0600); err != nil {
		return err
	}
	if err = os.Symlink(filepath.Join(scripts, "lib"), filepath.Join(dir, "lib")); err != nil {
		return err
	}
	data, err := os.ReadFile(filepath.Join(c.root, c.env.Chaos.Catalog, "system.yaml"))
	if err != nil {
		return err
	}
	entry := []byte("entry: ./chaos_scripts/network_chaos.sh")
	if bytes.Count(data, entry) != 1 {
		return fmt.Errorf("unexpected network catalog binding")
	}
	data = bytes.Replace(data, entry, []byte("entry: "+strconv.Quote(script)), 1)
	return os.WriteFile(filepath.Join(dir, "system.yaml"), data, 0600)
}
