package external

import (
	"context"
	"errors"
	"fmt"
	"os"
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
		if f.j.HoldReason == writebackHold || os.Getenv("DINGOFS_FAULT_VERIFY_RECOVERY") != "1" {
			return fmt.Errorf("preserving evidence: %s", f.j.HoldReason)
		}
		if f.j.HoldReason == stageHold {
			if err := f.preserveStage(ctx, owner); err != nil {
				return err
			}
		} else {
			if !f.verifyReads(ctx) {
				return fmt.Errorf("preserving evidence: %s", f.j.HoldReason)
			}
			f.j.ReadRecoveryVerified = true
			if err := f.j.save(); err != nil {
				return err
			}
		}
	}
	for _, r := range workflowHosts {
		if !f.opened[r] {
			continue
		}
		args := attributes{"remove_data": r == owner, "explicit": explicit}
		if !explicit && f.j.HoldReason == stageHold {
			if err := ctx.Err(); err != nil {
				return err
			}
			args["stage_sha256"] = f.j.StageArchiveSHA256
		}
		_, e := f.recoveryCall(ctx, r, "cleanup", args)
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
	if stageFailureOnly(err) {
		return stageHold
	}
	return ""
}

// Only the failed step can define the expected final version. Never use
// agreement between readers alone as proof that a write survived.
func (j *journal) recoveryProbe() attributes {
	if len(j.Events) == 0 || len(j.Actions) == 0 || j.Plan.workflow == nil {
		return nil
	}
	for _, a := range j.Actions {
		if a.Status != "recovered" {
			return nil
		}
	}
	ev := j.Events[len(j.Events)-1]
	if ev.Action != "result" || ev.Error == "" {
		return nil
	}
	for i, step := range j.Plan.Steps {
		if step.ID != ev.StepID || i >= len(j.Plan.workflow.Steps) {
			continue
		}
		s := j.Plan.workflow.Steps[i]
		a := s.Parameter
		switch j.Plan.ID {
		case "TC-FAULT-BACKEND-FAULT-01":
			if s.Operation != "s3_io_verify_error_or_valid_data" || !strings.HasPrefix(ev.Error, "silent corruption: GET returned ") || len(j.Reads) != 1 || j.Actions[0].Hits < 1 {
				return nil
			}
			r := j.Reads[0]
			if r.Name != a.str("filename") || r.Size != 16<<20 || r.ExpectedSize != r.Size || r.SHA256 == r.ExpectedSHA256 || len(r.ExpectedSHA256) != 64 {
				return nil
			}
			return attributes{"folder": "files", "file": r.Name, "length": r.Size, "digest": r.ExpectedSHA256, "timeout": float64(60)}
		case "TC-FAULT-EXTERNAL-CHAOS-002", "TC-FAULT-EXTERNAL-CHAOS-005", "TC-FAULT-EXTERNAL-CHAOS-036", "TC-FAULT-CONSISTENCY-003":
			if s.Operation != "dfs_cross_client_cache_invalidation" || a.str("writer_client") != "fs1" || a.str("reader_client") != "fs2" {
				return nil
			}
			for _, r := range j.Reads {
				if r.Size != r.ExpectedSize || r.SHA256 != r.ExpectedSHA256 {
					return nil
				}
			}
			length := a.str("size")
			if strings.Contains(ev.Error, "truncate: truncate mismatch:") {
				length = a.str("truncate_size")
			} else if !strings.Contains(ev.Error, "rewrite: stale_base=True,") {
				return nil
			}
			return attributes{"folder": a.str("scenario_root"), "file": a.str("filename"), "length": length, "timeout": float64(60)}
		}
	}
	return nil
}

func (f *flow) verifyReads(ctx context.Context) bool {
	probe := f.j.recoveryProbe()
	if probe == nil || !f.opened["fs1"] || !f.opened["fs2"] {
		return false
	}
	var first attributes
	for _, role := range []string{"fs1", "fs2"} {
		r, err := f.recoveryCall(ctx, role, "verify_recovered_read", probe)
		if err != nil || r.str("inode") == "" || r.number("bytes", 0) <= 0 || len(r.str("sha256")) != 64 || r.str("sha256") != r.str("expected") {
			return false
		}
		if first != nil && (first["inode"] != r["inode"] || first["bytes"] != r["bytes"] || first["sha256"] != r["sha256"]) {
			return false
		}
		first = r
	}
	return true
}
