package envlock

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestRecoveryHoldsLockUntilHandover(t *testing.T) {
	ctx := context.Background()
	for _, stale := range []bool{false, true} {
		t.Run(fmt.Sprint("stale=", stale), func(t *testing.T) {
			s := Spec{ID: "shared", Directory: t.TempDir()}
			a, err := Acquire(ctx, s, Owner{RunID: "a", Action: "run"}, nil)
			if err != nil {
				t.Fatal(err)
			}
			if err = a.SetInventory(map[string]string{"key": "a"}); err != nil {
				t.Fatal(err)
			}
			calls := 0
			verify := func(ctx context.Context, prev Owner, raw json.RawMessage) error {
				calls++
				if prev.RunID != "a" || string(raw) != `{"key":"a"}` {
					t.Fatalf("unexpected payload %s %v", raw, prev)
				}
				if _, err := Acquire(ctx, s, Owner{RunID: "c"}, nil); !errors.Is(err, ErrBusy) {
					t.Fatal("not exclusive", err)
				}
				if calls == 1 {
					return fmt.Errorf("foreign client")
				}
				return nil
			}
			next := Owner{RunID: "b", Action: "run"}
			if _, err = AcquireWithRecovery(ctx, s, next, nil, verify); !errors.Is(err, ErrBusy) || calls != 0 {
				t.Fatal(err, calls)
			}
			if stale {
				err = a.file.Close()
			} else {
				err = a.Close(false, "timeout")
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err = Acquire(ctx, s, next, nil); !errors.Is(err, ErrRecovery) {
				t.Fatal("default must block", err)
			}
			if _, err = AcquireWithRecovery(ctx, s, next, nil, verify); !errors.Is(err, ErrRecovery) || calls != 1 {
				t.Fatal(err, calls)
			}
			state, err := Status(s)
			if err != nil || state.Status == "ready" || state.Owner.RunID != "a" || state.Recovery == nil {
				t.Fatal("lost previous proof", err)
			}
			b, err := AcquireWithRecovery(ctx, s, next, nil, verify)
			if err != nil {
				t.Fatal(err)
			}
			if calls != 2 || b.State.RecoveredRun != "a" || b.State.Owner.RunID != "b" || b.State.Recovery != nil {
				t.Fatal(b.State)
			}
			if err = b.Close(true, ""); err != nil {
				t.Fatal(err)
			}
			log, err := os.ReadFile(a.path + ".recovery.jsonl")
			if err != nil || !strings.Contains(string(log), `"action":"refused"`) || !strings.Contains(string(log), `"action":"verified"`) {
				t.Fatal("missing audit", err)
			}
		})
	}
}

func TestRecoveryRefusesInvalidCheckpoint(t *testing.T) {
	for _, scenario := range []string{"missing", "digest", "permissions", "same run", "state drift", "plan"} {
		t.Run(scenario, func(t *testing.T) {
			ctx := context.Background()
			s := Spec{ID: "shared", Directory: t.TempDir()}
			a, err := Acquire(ctx, s, Owner{RunID: "a", Action: "run"}, nil)
			if err != nil {
				t.Fatal(err)
			}
			if scenario != "missing" {
				if err = a.SetInventory([]string{"a"}); err != nil {
					t.Fatal(err)
				}
			}
			if err = a.Close(false, "failed"); err != nil {
				t.Fatal(err)
			}
			next := Owner{RunID: "b", Action: "run"}
			switch scenario {
			case "digest":
				a.State.Recovery.Inventory = []byte("[]")
				err = write(a.path, a.State)
			case "permissions":
				err = os.Chmod(a.path, 0644)
			case "same run":
				next.RunID = "a"
			case "plan":
				next.Action = "plan"
			}
			if err != nil {
				t.Fatal(err)
			}
			_, err = AcquireWithRecovery(ctx, s, next, nil, func(context.Context, Owner, json.RawMessage) error {
				if scenario != "state drift" {
					t.Fatal("unverified state reached driver")
				}
				return write(a.path, a.State)
			})
			if !errors.Is(err, ErrRecovery) {
				t.Fatalf("unsafe handover %v", err)
			}
		})
	}
}
