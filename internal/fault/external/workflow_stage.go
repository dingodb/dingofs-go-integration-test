package external

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
)

const (
	stageHold    = "stage backlog requires verified archive"
	stageSize    = 64 << 20
	stageFailure = "s04 verify_local_disk_cache_status: "
)

var stageError = regexp.MustCompile(`^fs1 verify_local_disk_cache_status: StageBacklog: stage blocks not drained: \[([0-9]+), ([0-9]+)\]$`)

// Only the completed, isolated writer provides a trustworthy expected digest.
// Unknown failures, including an interrupted write or an SSH timeout, stay held.
func (f *flow) stageDigest() string {
	j := f.j
	if !f.restoring || f.c == nil || len(f.active) != 0 || len(f.opened) != 1 || !f.opened["fs1"] ||
		j.Plan.Environment != "env_79_dingofs" || j.Plan.workflow == nil || len(j.Plan.workflow.Steps) < 4 ||
		len(j.Actions) != 1 || len(j.Events) < 4 || j.OwnerRunID == "" || j.OwnerRunID != f.c.run {
		return ""
	}
	phase := map[string]string{"TC-FAULT-CLIENT-CACHE-002": "before_fsync", "TC-FAULT-CLIENT-CACHE-003": "after_fsync"}[j.Plan.ID]
	key := "fault/client_cache/local_stage_" + phase + "/data.bin"
	w, probe := j.Plan.workflow.Steps[2], j.Plan.workflow.Steps[3]
	a := w.Parameter
	action := j.Actions[0]
	prev, last := j.Events[len(j.Events)-3], j.Events[len(j.Events)-1]
	if phase == "" || w.Operation != "fault_path_loss_during_write" || !stagePathLoss(a) ||
		a.str("phase") != phase || a.str("client") != "fs1" || a.str("size") != "64M" ||
		a.str("filename") != key || a.str("checksum_key") != key ||
		probe.Operation != "verify_local_disk_cache_status" || probe.Parameter.str("client") != "fs1" ||
		action.Status != "recovered" || action.Scene != "client_test_path_hide" || action.Alias != "path" || action.ExecutionID == "" ||
		prev.Action != "result" || prev.StepID != "s03" || prev.Error != "" ||
		last.Action != "result" || last.StepID != "s04" || last.Check != "s04-verify-local-disk-cache-status" || !stageError.MatchString(last.Error) {
		return ""
	}
	sha := f.checks[key]
	if b, err := hex.DecodeString(sha); err != nil || len(b) != sha256.Size || prev.Observations["writer_sha256"] != sha {
		return ""
	}
	return sha
}

func (f *flow) stageOwner(state State) bool {
	return state.Pending == f.j.dir && state.PendingCase == f.j.Plan.ID && state.OwnerRunID == f.j.OwnerRunID &&
		state.SharedPending == "" && len(state.Unresolved) == 0
}

func (f *flow) preserveStage(ctx context.Context, owner string) error {
	sha := f.stageDigest()
	records := f.j.Recovery
	if owner != "fs1" || sha == "" || len(records) != 2 || records[0].Operation != "freeze" ||
		records[1].Operation != "drain" || records[0].Evidence.str("mount_id") == "" {
		return fmt.Errorf("unverified stage writer or mount")
	}
	for _, record := range records {
		if record.Role != owner || record.Error != "" || record.Evidence["ok"] != true {
			return fmt.Errorf("unverified stage recovery sequence")
		}
	}
	if workers, ok := records[0].Evidence["workers"].([]any); !ok || len(workers) != 0 {
		return fmt.Errorf("unconfirmed stage workers")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	proof, err := f.recoveryCall(ctx, "fs1", "archive_stage", attributes{"expected": sha, "timeout": float64(180)})
	if err != nil {
		return err
	}
	if proof["ok"] != true || proof["owner"] != f.j.OwnerRunID || proof["bytes"] != float64(stageSize) ||
		proof["sha256"] != sha || proof["mount_id"] != records[0].Evidence["mount_id"] || !validStageBlocks(proof) {
		return fmt.Errorf("stage archive acknowledgement mismatch")
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	state, err := f.c.status(ctx)
	if err != nil {
		return err
	}
	if !f.stageOwner(state) {
		return fmt.Errorf("unverified stage recovery owner")
	}
	// Reopen the published path after checking the pending marker. Never
	// authorize cleanup from an acknowledgement or a temporary file alone.
	file, err := os.OpenFile(filepath.Join(f.j.dir, "stage.bin"), os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() != stageSize {
		return fmt.Errorf("invalid private stage archive")
	}
	hash := sha256.New()
	if _, err = io.CopyN(hash, file, stageSize); err != nil {
		return err
	}
	if hex.EncodeToString(hash.Sum(nil)) != sha {
		return fmt.Errorf("stage archive checksum mismatch")
	}
	f.j.StageArchiveSHA256 = sha
	return f.j.save()
}

// Receive the actual blocks followed by a bounded JSON acknowledgement. Keep
// binary evidence out of the journal, console and SSH error messages.
func (f *flow) receiveStage(cmd *exec.Cmd, expected string) (attributes, error) {
	tmp, err := os.CreateTemp(f.j.dir, ".stage-*")
	if err != nil {
		return nil, err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err = cmd.Start(); err != nil {
		return nil, err
	}
	n, copyErr := io.Copy(tmp, io.LimitReader(pipe, stageSize+4097))
	pipe.Close()
	waitErr := cmd.Wait()
	if copyErr != nil {
		return nil, copyErr
	}
	if waitErr != nil {
		return nil, fmt.Errorf("stage transfer: %w", waitErr)
	}
	if n <= stageSize || n > stageSize+4096 {
		return nil, fmt.Errorf("incomplete or oversized stage archive (%d bytes)", n)
	}
	trailer := make([]byte, n-stageSize)
	if _, err = tmp.ReadAt(trailer, stageSize); err != nil {
		return nil, err
	}
	var proof attributes
	if json.Unmarshal(trailer, &proof) != nil || proof["ok"] != true || proof["sha256"] != expected {
		return nil, fmt.Errorf("stage archive acknowledgement mismatch")
	}
	if err = tmp.Truncate(stageSize); err != nil {
		return nil, err
	}
	if err = tmp.Sync(); err != nil {
		return nil, err
	}
	hash := sha256.New()
	if _, err = io.CopyN(hash, io.NewSectionReader(tmp, 0, stageSize), stageSize); err != nil {
		return nil, err
	}
	if hex.EncodeToString(hash.Sum(nil)) != expected {
		return nil, fmt.Errorf("stage archive checksum mismatch")
	}
	if err = tmp.Close(); err != nil {
		return nil, err
	}
	// Publish without replacing previously collected evidence.
	if err = os.Link(tmp.Name(), filepath.Join(f.j.dir, "stage.bin")); err != nil {
		return nil, err
	}
	dir, err := os.Open(f.j.dir)
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	return proof, dir.Sync()
}

func validStageBlocks(proof attributes) bool {
	counts, _ := proof["counts"].([]any)
	disks, _ := proof["staged"].([]any)
	if len(counts) != 2 || len(disks) != 2 {
		return false
	}
	var seen [16]bool
	for i, disk := range disks {
		indices, ok := disk.([]any)
		count, numeric := counts[i].(float64)
		if !ok || !numeric || count != float64(int(count)) || count < 0 || count > float64(len(indices)) {
			return false
		}
		for _, index := range indices {
			n, ok := index.(float64)
			if !ok || n != float64(int(n)) || n < 0 || n >= 16 || seen[int(n)] {
				return false
			}
			seen[int(n)] = true
		}
	}
	return true
}

func stageFailureOnly(err error) bool {
	return err != nil && strings.HasPrefix(err.Error(), stageFailure) && stageError.MatchString(strings.TrimPrefix(err.Error(), stageFailure))
}
