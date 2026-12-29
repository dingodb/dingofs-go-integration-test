package cases

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

type hotFixture struct {
	appendLocal
	reads                        int
	fault                        string
	old                          []byte
	get, load, fill, remote, vfs uint64
}

func hotContext(t *testing.T, ledger *check.Ledger) *CaseContext {
	t.Helper()
	f := &hotFixture{appendLocal: appendLocal{treeLocal{localMetadata{localClient{t.TempDir()}}}}}
	return &CaseContext{Client: f, Cache: f, Checks: ledger, Seed: 17, CacheQuietPeriod: time.Microsecond, JointPhases: &[]cachepath.JointPhaseEvidence{}}
}

func (f *hotFixture) Identity() executor.Identity {
	return executor.Identity{HostID: "fixture", MountID: 23, Source: "DingoFS"}
}

func (f *hotFixture) CacheStats(context.Context) ([]byte, executor.OpResult, error) {
	raw := withObjectMetrics(localStageRemoteMetrics(0, f.fill, f.remote, 0, 0, f.load, 0, 0), f.get, 0)
	if f.fault != "missing" {
		raw = withLayeredMeters(raw, f.vfs, 0)
	}
	return raw, executor.OpResult{}, nil
}

func (f *hotFixture) ReadFileDirect(ctx context.Context, name string) ([]byte, executor.OpResult, error) {
	b, r, e := f.ReadFile(ctx, name)
	if e != nil {
		return b, r, e
	}
	f.reads++
	n := uint64(len(b))
	f.vfs += n
	switch f.reads {
	case 1:
		f.old = b
		f.get += n
		if f.fault != "no-fill" {
			f.fill += n
		}
	case 2:
		if f.fault == "cold" {
			f.get += n
		} else {
			f.load += n
		}
	case 3:
		if f.fault == "expired" || f.fault == "last-miss" {
			f.fill += n
			f.get += n
			break
		}
		switch f.fault {
		case "stale":
			b = f.old
		case "old-tail":
			b = append(b, f.old[len(b):]...)
		case "remote":
			f.remote += n
		}
		f.load += n / 2
		f.get += n - n/2
	default:
		f.load += n
		if f.fault == "last-miss" {
			f.get += n
		}
		if f.fault == "alias" && name == "renamed" {
			b[0] ^= 1
		}
	}
	r.Bytes = int64(len(b))
	return b, r, nil
}

func TestLocalHotRejectsFalsePass(t *testing.T) {
	for _, tt := range []struct {
		mutation, fault, key string
		reads                int
	}{
		{"overwrite", "no-fill", "cold-path", 1},
		{"overwrite", "missing", "", 1},
		{"append", "cold", "warm-path", 2},
		{"overwrite", "stale", "updated-content", 3},
		{"append", "stale", "updated-content", 3},
		{"truncate", "old-tail", "updated-content", 3},
		{"unlink_recreate", "stale", "updated-content", 3},
		{"rename_recreate", "alias", "retained-content", 6},
		{"overwrite", "remote", "updated-path", 3},
	} {
		t.Run(tt.mutation+"/"+tt.fault, func(t *testing.T) {
			tc, ok := Lookup("cache.local_hot_" + tt.mutation)
			if !ok {
				t.Fatal("unregistered case")
			}
			ledger, _ := check.New(tc.Spec)
			c := hotContext(t, ledger)
			f := c.Client.(*hotFixture)
			f.fault = tt.fault
			err := tc.Run(t.Context(), c)
			if f.reads != tt.reads {
				t.Fatalf("read %d times, expected %d: %v", f.reads, tt.reads, err)
			}
			if tt.key == "" {
				var missing *InconclusiveError
				if !errors.As(err, &missing) {
					t.Fatalf("missing meters must be inconclusive: %v", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tt.key) || ledger.Finish().Status != report.Fail {
				t.Fatalf("expected %s failure, got %v", tt.key, err)
			}
		})
	}
}

func TestLocalHotSizeValidation(t *testing.T) {
	for _, tt := range []struct{ mutation, size string }{
		{"overwrite", "4MiB"}, {"append", "6MiB"}, {"append", "17MiB"}, {"truncate", "8MiB"}, {"unlink_recreate", "4097"}, {"rename_recreate", "0"},
	} {
		tc, _ := Lookup("cache.local_hot_" + tt.mutation)
		tc.Definition.Parameters["updated_size"] = tt.size
		if err := validateHotParameters(tc.Definition); err == nil {
			t.Errorf("accepted %s size %s", tt.mutation, tt.size)
		}
	}
}
