package envlock

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"syscall"
	"time"
)

// Checkpoint is part of the atomic lock state, owned by the controller.
// Never authorize actions using a report or any path from an imported report.
type Checkpoint struct {
	Digest    string          `json:"sha256"`
	Inventory json.RawMessage `json:"inventory"`
}

type Verify func(ctx context.Context, previous Owner, inventory json.RawMessage) error

func (l *Lease) SetInventory(v any) error {
	if l.token != nil {
		return fmt.Errorf("shared tasks cannot checkpoint managed resources")
	}
	if l.closed {
		return fmt.Errorf("environment lease closed")
	}
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if len(data) > 1<<20 {
		return fmt.Errorf("environment inventory too large")
	}
	if l.remote != nil {
		_, err = l.remote.rpc(message{Op: "checkpoint", Data: data})
		return err
	}
	state, err := read(l.path, l.spec.ID)
	if err != nil {
		return err
	}
	if state.Owner != l.State.Owner || state.Status != "running" {
		return fmt.Errorf("environment lock ownership changed")
	}
	state.Recovery = &Checkpoint{fmt.Sprintf("%x", sha256.Sum256(data)), data}
	if err = write(l.path, state); err != nil {
		return err
	}
	l.State.Recovery = state.Recovery
	return nil
}

func recoverUnderLock(ctx context.Context, path string, old State, next Owner, verify Verify) error {
	if old.Recovery == nil || old.Owner.RunID == "" || old.Owner.RunID == next.RunID || old.Owner.Action != "run" || next.Action != "run" {
		return fmt.Errorf("no eligible previous run inventory")
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || st.Uid != uint32(os.Geteuid()) || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || st.Nlink != 1 {
		return fmt.Errorf("unsafe lock state ownership or permissions")
	}
	var data bytes.Buffer
	if json.Compact(&data, old.Recovery.Inventory) != nil || old.Recovery.Digest != fmt.Sprintf("%x", sha256.Sum256(data.Bytes())) {
		return fmt.Errorf("recovery inventory digest mismatch")
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	if err = logRecovery(path, old, "verify", next.RunID, "automatic resource check started"); err != nil {
		return err
	}
	bounded, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	err = verify(bounded, old.Owner, data.Bytes())
	if err == nil {
		err = bounded.Err()
	}
	if err == nil {
		now, statErr := os.Lstat(path)
		current, readErr := read(path, old.EnvironmentID)
		if statErr != nil || readErr != nil || !os.SameFile(info, now) || !reflect.DeepEqual(old, current) {
			err = fmt.Errorf("environment state changed during verification")
		}
	}
	if err != nil {
		return errors.Join(err, logRecovery(path, old, "refused", next.RunID, err.Error()))
	}
	return logRecovery(path, old, "verified", next.RunID, "owned clients, mounts and port reservations verified absent")
}
