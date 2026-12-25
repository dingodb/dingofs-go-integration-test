package external

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// A successful SSH cancellation says nothing about outstanding FUSE calls.
// Freeze all participating hosts before restoring faults, then require an
// exclusive local lease on each host before deleting any shared data.
type recoveryRecord struct {
	At              time.Time
	Role, Operation string
	Evidence        attributes `json:",omitempty"`
	Error           string     `json:",omitempty"`
}

var workflowHosts = []string{"fs3", "fs2", "fs1"}

func (f *flow) recoveryCall(ctx context.Context, role, op string, a attributes) (attributes, error) {
	evidence, err := f.remote(ctx, role, op, a, nil)
	r := recoveryRecord{At: time.Now().UTC(), Role: role, Operation: op, Evidence: evidence}
	if err != nil {
		r.Error = err.Error()
	}
	f.j.Recovery = append(f.j.Recovery, r)
	return evidence, errors.Join(err, f.j.save())
}

func (f *flow) freeze(ctx context.Context) error {
	var err error
	for _, r := range workflowHosts {
		if f.opened[r] {
			_, e := f.recoveryCall(ctx, r, "freeze", attributes{"timeout": float64(10)})
			err = errors.Join(err, e)
		}
	}
	return err
}

func (f *flow) drain(ctx context.Context, explicit bool) error {
	owner := ""
	var err error
	for _, r := range workflowHosts {
		if !f.opened[r] {
			continue
		}
		res, e := f.recoveryCall(ctx, r, "drain", attributes{"timeout": float64(90), "explicit": explicit})
		err = errors.Join(err, e)
		if res["mounted"] == true && owner == "" {
			owner = r
		}
		if e == nil && res["mounted"] != true && res["mounted"] != false && res["absent"] != true {
			err = errors.Join(err, fmt.Errorf("%s: missing drain acknowledgement", r))
		}
	}
	if err != nil {
		return err
	}
	if !explicit && f.j.HoldReason != "" {
		return fmt.Errorf("preserving evidence: %s", f.j.HoldReason)
	}
	for _, r := range workflowHosts {
		if !f.opened[r] {
			continue
		}
		_, e := f.recoveryCall(ctx, r, "cleanup", attributes{"remove_data": r == owner})
		err = errors.Join(err, e)
	}
	return err
}

func holdReason(err error) string {
	if err == nil {
		return ""
	}
	for _, s := range []string{"stable directory entries mismatch", "wrong stable file metadata", "temporary publishing path remained", "stale version", "unexpected v2", "silent corruption", "checksum mismatch", "wrong content or length", "torn ", "stale_base=", "fio verification", "unexpected visible data", "failed data visible", "short write", "truncate mismatch"} {
		if strings.Contains(err.Error(), s) {
			return "data integrity requires review"
		}
	}
	return ""
}
