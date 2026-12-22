package external

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Exercise the pinned shell branch with an in-memory ruleset and no SSH.
func TestFaultPartitionCleanup(t *testing.T) {
	const branch = `
if [[ "${action}" == partition ]]; then
    :
    elif [[ "${action}" =~ ^(corrupt|delay|duplicate|loss)$ ]]; then
    exit 2
fi
`
	patched, err := patchPartitionCleanup([]byte(branch))
	if err != nil {
		t.Fatal(err)
	}
	const fixture = `
set -eu
uid=4d80109b-8676-4578-9e71-a7b5d2c1cea2
lifecycle_execution_id=$uid
ssh_user=test
agent_host=test
device=eth0
action=partition
mode=$1
if [[ "$mode" == foreign ]]; then lifecycle_execution_id=other; fi
run_observer_ssh() {
  bash -s -- "$uid" "$device"
}
sudo() {
  shift
  local setname=chaos-4d80109b-8676-45 chain=OUTPUT/4d801_58f489cc9e302_
  case "$*" in
   'iptables -t filter -S')
     if [[ ! -f removed && "$mode" != clean ]]; then
       echo "-N $chain"
       echo "-A $chain -o eth0 -m set --match-set $setname dst,dst -j DROP"
       if [[ "$mode" == active ]]; then echo "-A CHAOS-OUTPUT -j $chain"; fi
       if [[ "$mode" == extra ]]; then echo "-A $chain -j ACCEPT"; fi
     fi ;;
   'ipset list -name') if [[ ! -f removed && "$mode" != clean ]]; then echo "$setname"; fi ;;
   "ipset list $setname") if [[ "$mode" == shared ]]; then echo "References: 2"; else echo "References: 1"; fi ;;
   "iptables -t filter -D $chain -o eth0 -m set --match-set $setname dst,dst -j DROP") echo delete >> actions ;;
   "iptables -t filter -X $chain") echo remove >> actions ;;
   "ipset destroy $setname") echo destroy >> actions; touch removed ;;
   *) exit 3 ;;
  esac
}
export mode
export -f sudo
`
	for _, mode := range []string{"detached", "clean", "foreign", "active", "extra", "shared"} {
		cmd := exec.Command("bash", "-c", fixture+string(patched), "test", mode)
		cmd.Dir = t.TempDir()
		out, err := cmd.CombinedOutput()
		if (err == nil) != (mode == "clean" || mode == "detached") {
			t.Fatalf("%s: %v %s", mode, err, out)
		}
		actions, _ := os.ReadFile(filepath.Join(cmd.Dir, "actions"))
		if mode == "detached" {
			if string(actions) != "delete\nremove\ndestroy\n" {
				t.Fatal(string(actions))
			}
		} else if len(actions) != 0 {
			t.Fatal("mutated unrelated rules", mode)
		}
	}
}

func TestFaultPinnedNetworkSyntax(t *testing.T) {
	root := os.Getenv("DINGOFS_CHAOS_TOOL_PATH")
	if root == "" {
		t.Skip("set DINGOFS_CHAOS_TOOL_PATH to test pinned network script")
	}
	if !filepath.IsAbs(root) {
		root = filepath.Join("../../..", root)
	}
	c, err := verifiedTool(t.Context(), testEnvironment(t), root)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err = c.networkCatalog(dir); err != nil {
		t.Fatal(err)
	}
	name := filepath.Join(dir, "network_chaos.sh")
	raw, err := os.ReadFile(name)
	if err != nil || !strings.Contains(string(raw), partitionCleanup) {
		t.Fatal("missing partition cleanup", err)
	}
	if out, err := exec.Command("bash", "-n", name).CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
}
