package external

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/report"
	"go.yaml.in/yaml/v3"
)

//go:embed workflow_crash.py
var crashDriver []byte

func (c Case) crashManifest() bool {
	return (c.ID == cases.CrashFilesID || c.ID == cases.CrashMetadataID || c.writebackCrash()) &&
		c.Plan == cases.CrashManifestPlan && c.Scene == "managed_client_sigkill" && c.HighRisk
}

// The only injectable target is the writer started by this workflow. Its PID
// and start time are not available for a static tool precheck.
func (p *Plan) prepareCrashManifest() error {
	if !p.crashManifest() {
		return fmt.Errorf("invalid crash manifest binding for %s", p.ID)
	}
	raw, err := os.ReadFile(filepath.Join(p.root, p.Plan))
	if err != nil {
		return err
	}
	var spec struct {
		Plan []struct{ Scene struct{ Name string } }
	}
	if err := yaml.Unmarshal(raw, &spec); err != nil {
		return err
	}
	found := 0
	for _, entry := range spec.Plan {
		if entry.Scene.Name == p.Scene {
			found++
		}
	}
	if found != 1 {
		return fmt.Errorf("missing or duplicate crash scene %s", p.Scene)
	}
	opts := map[string]any{"--enable_cache": false, "--enable_stage": false, "--cache_store": "none",
		"--cache_group": "", "--fill_group_cache": false, "--vfs_data_writeback": false,
		"--fuse_enable_direct_io": true, "--fuse_enable_keep_cache": false, "--vfs_prefetch_blocks": 0}
	pair := []any{"fs1", "fs2"}
	writer := attributes{"client": "fs1"}
	w := &workflow{Steps: []instruction{
		{Operation: "mount_client", Parameter: attributes{"client": "fs1", "override_args": opts}},
		{Operation: "kill_client_during_write", Parameter: attributes{"client": "fs1", "timeout": float64(120)}},
		{Operation: "verify_client_exited", Parameter: writer},
		{Operation: "stop_and_umount", Parameter: writer},
		{Operation: "mount_clients", Parameter: attributes{"clients": pair, "override_args": opts}},
		{Operation: "verify_crash_manifest", Parameter: attributes{"client": "fs2"}},
		{Operation: "verify_crash_manifest", Parameter: writer},
		{Operation: "stop_and_umount_clients", Parameter: attributes{"clients": pair}},
	}}
	driver := crashDriver
	if p.writebackCrash() {
		w.Steps = writebackSteps(opts)
		driver = writebackDriver
	}
	bindings := workflowBindings(w)
	if !slices.Equal(bindings, []string{p.Plan + "#" + p.Scene}) || len(p.Steps) != len(w.Steps) {
		return fmt.Errorf("invalid crash manifest workflow %s", p.ID)
	}
	for i, s := range w.Steps {
		if p.Steps[i].Operation != s.Operation {
			return fmt.Errorf("crash manifest step drift %s/%d", p.ID, i+1)
		}
	}
	p.PlanSHA256 = fmt.Sprintf("%x", sha256.Sum256(raw))
	h := sha256.New()
	h.Write(raw)
	h.Write(driver)
	h.Write([]byte(p.ContractDigest))
	if err := json.NewEncoder(h).Encode(w.Steps); err != nil {
		return err
	}
	p.workflow = w
	p.Workflow = &WorkflowPlan{Source: "definitions/fault/" + strings.ToLower(p.ID) + ".yaml", SHA256: fmt.Sprintf("%x", h.Sum(nil)), Bindings: bindings}
	return nil
}

func (f *flow) saveCrashManifest(reply attributes) error {
	m := reply.obj("manifest")
	if m.str("run") != f.c.run || m.str("case") != f.j.Plan.ID || m.number("confirmed", 0) <= 12 {
		return fmt.Errorf("missing or foreign crash manifest")
	}
	raw, err := json.Marshal(m)
	if err != nil {
		return err
	}
	if err := report.AtomicWrite(f.j.dir, "crash-manifest.json", raw); err != nil {
		return err
	}
	f.crashEvidence = m
	f.observations = attributes{"confirmed": m["confirmed"], "pending": m["pending"], "manifest_sha256": fmt.Sprintf("%x", sha256.Sum256(raw))}
	return nil
}

func (f *flow) verifyCrashManifest(ctx context.Context, role string) error {
	if f.crashEvidence == nil {
		return fmt.Errorf("missing crash manifest")
	}
	reply, err := f.rpc(ctx, role, "verify_crash_manifest", attributes{"manifest": f.crashEvidence}, nil)
	if err != nil {
		return err
	}
	digest := reply.str("digest")
	f.observations = attributes{"client": role, "digest": digest, "confirmed": reply["confirmed"], "pending_result": reply["pending_result"]}
	if digest == "" || reply.number("confirmed", 0) != f.crashEvidence.number("confirmed", -1) {
		return fmt.Errorf("incomplete crash verification on %s", role)
	}
	if role == "fs2" {
		f.checks["cold-digest"] = digest
	} else if digest != f.checks["cold-digest"] {
		return fmt.Errorf("writer and independent reader disagree after recovery")
	}
	return nil
}
