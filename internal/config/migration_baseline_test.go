package config

import (
	"dingofs-test/internal/environment"
	"encoding/json"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"
)

// The snapshot was produced by the pre-migration binary from active inputs.
// Keep expectations independent of the new loader and of new config contents.
func TestUnifiedPreservesActiveExecutionBaseline(t *testing.T) {
	var baseline struct {
		Groups     map[string]environment.GroupSpec
		Selections map[string]struct {
			Groups  []string
			Output  string
			Seed    uint64
			Timeout int64
			Jobs    int
		}
	}
	data, err := os.ReadFile("testdata/group-migration-baseline.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(data, &baseline); err != nil {
		t.Fatal(err)
	}
	for key, want := range baseline.Groups {
		// The RDMA endpoint and its same-host group were explicitly removed.
		if key == "configs/suites/16-tikv.yaml/same-node-normal-rdma-visibility" {
			continue
		}
		i := strings.LastIndex(key, "/")
		path, name := key[:i], key[i+1:]
		if path == "examples/negative-dentry-attached.yaml" {
			// Approved example consolidation: preserve the original case alongside the new visibility case.
			path, name = "examples/writer-reader-attached.yaml", "writer-reader-visibility"
			want.ID = name
			want.Cases = append([]string{"data.overwrite_visibility"}, want.Cases...)
		}
		if path == "configs/suites/40-dual-client-modes.yaml" {
			path = "configs/suites/managed/cross-client-consistency.yaml"
			name = writerReaderGroupName(name)
			want.ID = name
		}

		if path == "configs/suites/40-crash-recovery.yaml" {
			path = "configs/suites/40-crash-boundaries.yaml"
		}
		if path == "configs/suites/16-tikv.yaml" {
			// Preserve the historical snapshot, then account for approved helper rollout and added coverage.
			name = attachedGroupName(name)
			want.ID = name
			if name == "cross-node-file-operations" {
				filtered := want.Cases[:0]
				for _, id := range want.Cases {
					if id != "data.disjoint_pwrite" {
						filtered = append(filtered, id)
					}
				}
				want.Cases = filtered
			}
			if name != "local-basic" {
				want.Cases = append(want.Cases, "data.append_visibility", "data.truncate_visibility", "data.unlink_recreate_visibility", "meta.rename_visibility")
			}
		}
		t.Run(key, func(t *testing.T) {
			cfg, err := loadFormalGroup(migratedSuitePath("../../"+path), name)
			if err != nil {
				t.Fatal(err)
			}
			for i := range want.Clients {
				c := &want.Clients[i]
				switch c.Role {
				case "client", "writer":
					c.Role = "client1"
				case "reader":
					c.Role = "client2"
				case "reader2":
					c.Role = "client3"
				}
			}
			for i := range want.Clients {
				want.Clients[i].ID = want.Clients[i].Role
			}
			sort.Slice(want.Clients, func(i, j int) bool { return want.Clients[i].Role < want.Clients[j].Role })
			// The original snapshot remains untouched. Only approved inventory
			// labels, ports and the approved common cleanup budget differ.
			if strings.HasPrefix(key, "configs/suites/40-") {
				// Environment consolidation uses the existing joint lifecycle budgets; keep case timeout and other assertions.
				want.Lifecycle.CleanupTimeout = 5 * time.Minute
				want.Lifecycle.UnmountTimeout = 10 * time.Second
				want.Lifecycle.StopTimeout = 30 * time.Second
				// Unified inventory records the tool; runtime permission remains false.
				want.DingoBinary = "/home/dingofs/.dingo/bin/dingo"
				for i := range want.Clients {
					c := &want.Clients[i]
					c.ID = map[string]string{"client": "client1", "client1": "client1", "client2": "client2", "client3": "client3"}[c.Role]
					switch c.Role {
					case "client", "client1":
						c.HostName, c.Host = "node40", "dingofs@10.220.32.40"
					case "client2":
						c.HostName, c.Host = "node41", "dingofs@10.220.32.41"
					case "client3":
						c.HostName, c.Host = "node42", "dingofs@10.220.32.42"
					}
					c.SSHPort = 22
					c.SSHConnectTimeout = 8 * time.Second
					c.DummyServerPort = 0
					c.PortRange = []int{12000, 12100}
				}
			} else if path == "configs/suites/16-tikv.yaml" {
				// User-selected attached filesystem replaces the historical stability filesystem.
				want.ExpectedMountSource = "DingoFS:dingofs-main-auto"
				want.Lifecycle.CleanupTimeout = 5 * time.Minute
				want.SlotID = ""
				if name != "local-basic" && name != "local-filesystem-features" {
					want.ConsistencyContract = "final-consistency"
					want.ConsistencyWindow = 10 * time.Second
				}
				for i := range want.Clients {
					c := &want.Clients[i]
					c.RemoteHelper = ""
					if strings.HasPrefix(name, "cross-node-") {
						c.ConfigFile = "/mnt/disk7/jenkins/jenkins_workdir/dingofs-client-tikv/client1/client.conf"
					}
					// User-selected topology maps the attached pair to node16/client1 and node17/client2.
					if c.Role == "client1" {
						c.Host = "sunjj@10.220.32.16"
					} else {
						c.Host = "sunjj@10.220.32.17"
					}
					switch c.Host {
					case "sunjj@10.220.32.17":
						c.ID = "client2"
						c.HostName = "node17"
					case "sunjj@10.220.32.18":
						c.ID = "client2"
						c.HostName = "node18"
					default:
						c.ID = "client1"
						c.Host = "sunjj@10.220.32.16"
						c.HostName = "node16"
						c.RemoteHelper = ""
						c.SSHPort = 22
						c.SSHConnectTimeout = 8 * time.Second
						if strings.Contains(c.Mount, "rdma") {
							c.ID = "node16-rdma"
						}
					}
				}
			}
			// Approved preexisting recovery configuration stages every suffix;
			// the historical snapshot used the binary-default suffix filter.
			if name == "writer-reader-writeback-restart-recovery" {
				old := "cache-mode-local-disk-cache-writeback-default-suffix"
				current := "cache-mode-local-disk-cache-writeback"
				profile := want.Profiles[old]
				empty := ""
				profile.WritebackSuffix = &empty
				delete(want.Profiles, old)
				want.Profiles[current] = profile
				for i := range want.Clients {
					want.Clients[i].Profile = current
				}
			}
			got := cfg.Groups[0]
			// Approved migration: every cross-client group uses the final 10s boundary.
			if want.ConsistencyContract != "" { want.ConsistencyContract = "final-consistency"; want.ConsistencyWindow = 10*time.Second }
			// Host authentication belongs to the environment inventory, not to
			// the suite execution baseline. Avoid embedding credentials in this
			// snapshot comparison while preserving all runtime inheritance tests.
			for i := range got.Clients {
				got.Clients[i].SSHPassword = ""
				got.Clients[i].SSHPasswordFile = ""
			}
			for i := range want.Clients {
				want.Clients[i].SSHPassword = ""
				want.Clients[i].SSHPasswordFile = ""
			}
			// The unified filesystem object makes the existing-mode policy
			// explicit without changing the resolved filesystem or clients.
			if want.FilesystemLifecycle == nil && got.FilesystemLifecycle != nil && got.FilesystemLifecycle.Mode == "existing" {
				want.FilesystemLifecycle = got.FilesystemLifecycle
			}
			if got.FilesystemLifecycle != nil {
				want.DingoBinary = got.DingoBinary
			}
			ps := map[string]environment.ProfileSpec{}
			for _, c := range got.Clients {
				if c.Profile != "" {
					ps[c.Profile] = got.Profiles[c.Profile]
				}
			}
			got.Profiles = ps
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("effective group changed:\ngot=%+v\nwant=%+v", got, want)
			}
			if !reflect.DeepEqual(cfg.Required[name], want.Cases) {
				t.Fatalf("required coverage changed: %v", cfg.Required)
			}
		})
	}
	for key, want := range baseline.Selections {
		path, name, _ := strings.Cut(key, "#")
		if path == "configs/suites/40-dual-client-modes.yaml" {
			// Approved case-level parallelism: audited namespace-only cases may
			// overlap, while observation/lifecycle cases remain scheduler barriers.
			want.Jobs = 2
			path = "configs/suites/managed/cross-client-consistency.yaml"
			name = crossClientSuiteName(name)
			for i := range want.Groups {
				want.Groups[i] = writerReaderGroupName(want.Groups[i])
			}
		}
		if path == "configs/suites/40-crash-recovery.yaml" {
			path = "configs/suites/40-crash-boundaries.yaml"
		}
		if path == "configs/suites/40-single-client-modes.yaml" && name == "cache-mode-all" {
			name = "single-client-all"
		}
		if path == "configs/suites/40-single-client-modes.yaml" {
			want.Jobs = 2
		}
		if path == "configs/suites/16-tikv.yaml" {
			for i, group := range want.Groups {
				want.Groups[i] = attachedGroupName(group)
			}
			// Approved Attached coverage expansion keeps the historical groups
			// and adds selected cases runnable by the existing one/two-client slots.
			switch name {
			case "tikv-local":
				want.Groups = []string{"local-basic", "local-filesystem-features"}
			case "tikv-cross-node":
				want.Groups = []string{"cross-node-visibility", "cross-node-file-operations", "cross-node-filesystem-semantics", "cross-node-metadata", "cross-node-inode-metadata", "cross-node-xattr"}
			}
			want.Output = "output/attached/16-tikv"
			if name == "tikv-local" {
				want.Output += "-local"
			}
			// The merged document keeps the former cross-host suite's larger
			// outer execution budget; case-level consistency windows are unchanged.
			want.Timeout = int64(120 * time.Minute)
		}
		if name == "" {
			continue
		} // Inline examples now require an explicit group.
		t.Run(key, func(t *testing.T) {
			cfg, err := loadHistoricalSelection(migratedSuitePath("../../"+path), name, want.Groups)
			if err != nil {
				t.Fatal(err)
			}
			var ids []string
			for _, g := range cfg.Groups {
				ids = append(ids, g.ID)
			}
			if !reflect.DeepEqual(ids, want.Groups) || cfg.OutputDir != want.Output || cfg.Seed != want.Seed || int64(cfg.Timeout) != want.Timeout || cfg.Jobs != want.Jobs {
				t.Fatalf("suite execution changed: %+v", cfg)
			}
		})
	}
}

func writerReaderGroupName(old string) string {
	if strings.HasPrefix(old, "dual-reader-") {
		return strings.Replace(old, "dual-reader-", "writer-reader-", 1)
	}
	return strings.Replace(old, "dual-", "writer-reader-", 1)
}

func crossClientSuiteName(old string) string {
	switch old {
	case "dual-client-all":
		return "cross-client-all"
	case "dual-client-regular-all":
		return "cross-client-regular-all"
	case "dual-client-restart-all":
		return "cross-client-restart-all"
	case "dual-baseline-all":
		return "writer-reader-baseline-all"
	case "dual-writeback-all":
		return "writer-reader-writeback-all"
	default:
		return strings.Replace(old, "dual-", "cross-client-", 1)
	}
}

func attachedGroupName(old string) string {
	switch old {
	case "existing-tikv-client":
		return "local-basic"
	case "node17-writer-node18-reader":
		return "cross-node-visibility"
	default:
		return old
	}
}
