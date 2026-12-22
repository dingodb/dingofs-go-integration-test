package envlock

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

// Migrate fences the legacy namespace before enabling the coordinator.
// A failed acknowledgement can be retried with the same destination. The
// retired record is deliberately unreadable by legacy controllers.
func Migrate(ctx context.Context, old Spec, next Spec) error {
	if next.Remote == nil || next.Remote.Migration == "" || old.ID != next.ID || old.Remote != nil {
		return errors.New("expected matching legacy and pinned SSH environments")
	}
	if err := old.Validate(); err != nil {
		return err
	}
	_, path := paths(old)
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("existing legacy state required: %w", err)
	}
	f, _, err := open(old)
	if err != nil {
		return err
	}
	defer f.Close()
	if err = try(f); err != nil {
		return err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var previous State
	if json.Unmarshal(raw, &previous) != nil || previous.EnvironmentID != SiteID(old.ID) || previous.Version != 1 {
		return errors.New("invalid legacy identity or active shared tasks")
	}
	previous.EnvironmentID = old.ID
	if previous.Status != "migrated" || previous.Reason != next.Location() {
		previous, err = read(path, old.ID)
		if err != nil {
			return err
		}
		if previous.Status != "ready" || previous.Recovery != nil || previous.Held {
			return ErrRecovery
		}
		if _, err = next.request(ctx, message{Op: "probe"}); err != nil {
			return err
		}
		if err = logRecovery(path, previous, "migrate", "", next.Location()); err != nil {
			return err
		}
		previous.Status = "migrated"
		previous.Reason = next.Location()
		if err = write(path, previous); err != nil {
			return err
		}
	}
	_, err = next.request(ctx, message{Op: "activate", State: previous})
	return err
}

func checkActivation(s Spec, expected string) error {
	_, path := paths(s)
	if _, e := os.Stat(path); e != nil {
		return fmt.Errorf("%s 协调节点尚未完成迁移或状态不可读，禁止执行", s.ID)
	}
	return nil
}
func activate(s Spec, m message) error {
	if m.Expected == "" || m.State.Status != "migrated" || m.State.EnvironmentID != s.ID || m.State.Reason != m.Expected {
		return errors.New("invalid migration record")
	}
	f, path, e := open(s)
	if e != nil {
		return e
	}
	defer f.Close()
	if e = try(f); e != nil {
		return e
	}
	if _, e = os.Stat(path); e == nil {
		_, e = read(path, s.ID)
		return e // A retry must never overwrite a newer task or quarantine.
	} else if !os.IsNotExist(e) {
		return e
	}
	if e = logRecovery(path, m.State, "activate", "", m.Expected); e != nil {
		return e
	}
	return write(path, State{Version: 1, EnvironmentID: s.ID, Status: "ready", Reason: "legacy environment retired"})
}
