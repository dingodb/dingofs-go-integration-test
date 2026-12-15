package portlease

import (
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"testing"
)

func TestRecoverAbandonedPort(t *testing.T) {
	for _, scenario := range []string{"exact", "supervisor", "role", "owner", "replaced", "link", "listener", "content", "missing live", "mode", "live release"} {
		t.Run(scenario, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.Chmod(dir, 0700); err != nil {
				t.Fatal(err)
			}
			port := availablePort(t)
			l, err := acquire(dir, "session", []Request{{Name: "client1", Fixed: port}})
			if err != nil {
				t.Fatal(err)
			}
			proof := l.proofs()["client1"]
			if proof.Inode == 0 || proof.Supervisor != os.Getpid() {
				t.Fatal("no supervisor evidence")
			}
			if err = l.handoff(); err != nil {
				t.Fatal(err)
			}
			l.abandon()
			name := filepath.Join(dir, itoa(port)+".json")
			owner, role := "session", "client1"
			if scenario != "supervisor" {
				proof.Supervisor = 1 << 30
			}
			data, _ := json.Marshal(map[string]any{"owner": owner, "role": role, "port": port, "supervisor_pid": proof.Supervisor})
			data = append(data, '\n')
			if err = os.WriteFile(name, data, 0600); err != nil {
				t.Fatal(err)
			}
			switch scenario {
			case "owner":
				owner = "other"
			case "role":
				role = "client2"
			case "replaced", "link":
				if err = os.Rename(name, name+".old"); err != nil {
					t.Fatal(err)
				}
				if scenario == "link" {
					err = os.Symlink(name+".old", name)
				} else {
					err = os.WriteFile(name, data, 0600)
				}
			case "listener":
				var s net.Listener
				s, err = net.Listen("tcp4", ":"+itoa(port))
				if err == nil {
					defer s.Close()
				}
			case "content":
				err = os.WriteFile(name, []byte("{}"), 0600)
			case "mode":
				err = os.Chmod(name, 0644)
			case "missing live":
				err = os.Remove(name)
			}
			if err != nil {
				t.Fatal(err)
			}
			if scenario == "exact" {
				if err = reconcile(dir, proof, owner, role, port, false, false); err != nil {
					t.Fatal(err)
				}
				if _, err = os.Stat(name); err != nil {
					t.Fatal("inspection removed lease", err)
				}
				for range 2 {
					if err = reconcile(dir, proof, owner, role, port, false, true); err != nil {
						t.Fatal(err)
					}
				}
				if _, err = os.Stat(name); !os.IsNotExist(err) {
					t.Fatal("stale file retained")
				}
				return
			}
			if err = reconcile(dir, proof, owner, role, port, scenario == "live release" || scenario == "missing live", scenario != "missing live"); err == nil {
				t.Fatal("unverified removal")
			}
			if _, err = os.Lstat(name); scenario != "missing live" && err != nil {
				t.Fatal("removed unrelated lease", err)
			}
		})
	}
}
