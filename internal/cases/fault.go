package cases

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"
)

const FaultCategory = "fault"
const MetadataFaultPlan = "config/plans/dingofs/metadata_single_instance_process_fault.yaml"

// Keep legacy IDs for the external tool and existing run histories. Ordinary
// definitions still require the dotted, lower-case ID format.
var faultID = regexp.MustCompile(`^(TC-FAULT-[A-Z0-9]+(-[A-Z0-9]+)+|FAULT-EXTERNAL-CHAOS-ALIAS-[0-9]{2})$`)

// The YAML owns the individual case bindings. These constraints limit them to
// the reviewed fault targets and prevent downgrading a high-risk plan.
var faultPlans = map[string]struct {
	risk   string
	scenes *regexp.Regexp
}{
	"config/plans/templates/remote_cache_restart.yaml": {"low", regexp.MustCompile(`^remote_cache_shrink_1$`)},
	"config/plans/dingofs/network_delay_smoke.yaml":    {"low", regexp.MustCompile(`^host1_to_host2_one_way_delay$`)},
	"config/plans/dingofs/network_loss_smoke.yaml":     {"low", regexp.MustCompile(`^host1_to_host2_one_way_loss$`)},
	MetadataFaultPlan: {"high", regexp.MustCompile(`^metadata_host40_single_(mds|coordinator|store)_sigkill$`)},
}

const IntegrityS3Plan = "config/plans/dingofs/s3_proxy_fault.yaml"
const IntegrityRollingPlan = "config/plans/dingofs/metadata_rolling_restart.yaml"
const CrashManifestPlan = "config/plans/dingofs/managed_client.yaml"
const CrashFilesID = "TC-FAULT-CONSISTENCY-015"
const CrashWritebackID = "TC-FAULT-CONSISTENCY-016"
const CrashReplayID = "TC-FAULT-CONSISTENCY-017"
const CrashMDSID = "TC-FAULT-DUR-META-02"
const CrashMDSScene = "metadata_host40_single_mds_sigkill"
const CrashMetadataID = "TC-FAULT-DUR-META-01"

var writebackCrashWorkflow = caseWorkflow{steps: []workflowStep{
	{"mount_client", []string{"writer-mounted"}},
	{"prepare_writeback", []string{"backlog-confirmed"}},
	{"kill_client", []string{"writer-killed"}},
	{"verify_client_exited", []string{"writer-exited"}},
	{"capture_writeback", []string{"stage-retained"}},
	{"stop_and_umount", []string{"writer-detached"}},
	{"mount_clients", []string{"clients-mounted"}},
	{"verify_writeback_replay", []string{"stage-replayed"}},
	{"verify_writeback_file", []string{"cold-verified"}},
	{"verify_writeback_file", []string{"writer-verified"}},
	{"stop_and_umount_clients", []string{"clients-released"}},
}}

var mdsCrashWorkflow = caseWorkflow{steps: []workflowStep{
	{"mount_clients", []string{"clients-mounted"}},
	{"kill_mds_during_metadata", []string{"mds-stream-confirmed"}},
	{"chaos_status", []string{"mds-still-down"}},
	{"chaos_recover", []string{"mds-restored"}},
	{"wait_metadata_cluster_ready", []string{"cluster-ready"}},
	{"stop_and_umount_clients", []string{"clients-detached"}},
	{"mount_clients", []string{"clients-remounted"}},
	{"verify_crash_manifest", []string{"cold-verified"}},
	{"verify_crash_manifest", []string{"writer-verified"}},
	{"stop_and_umount_clients", []string{"clients-released"}},
}}

var replayCrashWorkflow = caseWorkflow{steps: slices.Concat(writebackCrashWorkflow.steps[:6], []workflowStep{
	{"mount_client", []string{"replay-writer-mounted"}},
	{"wait_writeback_progress", []string{"replay-in-progress"}},
	{"kill_client", []string{"replay-writer-killed"}},
	{"verify_client_exited", []string{"replay-writer-exited"}},
	{"capture_replay_remainder", []string{"replay-remainder-retained"}},
	{"stop_and_umount", []string{"replay-writer-detached"}},
}, writebackCrashWorkflow.steps[6:])}

var crashWorkflow = caseWorkflow{steps: []workflowStep{
	{"mount_client", []string{"writer-mounted"}},
	{"kill_client_during_write", []string{"stream-interrupted"}},
	{"verify_client_exited", []string{"writer-exited"}},
	{"stop_and_umount", []string{"writer-detached"}},
	{"mount_clients", []string{"clients-mounted"}},
	{"verify_crash_manifest", []string{"cold-verified"}},
	{"verify_crash_manifest", []string{"writer-verified"}},
	{"stop_and_umount_clients", []string{"clients-released"}},
}}

var integrityScenes = map[string]string{
	"TC-FAULT-EXTERNAL-CHAOS-020": "s3_get_stall",
	"TC-FAULT-EXTERNAL-CHAOS-024": "s3_get_internal_error",
	"TC-FAULT-EXTERNAL-CHAOS-025": "s3_get_service_unavailable",
	"TC-FAULT-EXTERNAL-CHAOS-037": "s3_put_success_response_drop_once",
	"TC-FAULT-EXTERNAL-CHAOS-026": "s3_put_internal_error_after_first",
	"TC-FAULT-EXTERNAL-CHAOS-028": "s3_put_internal_error",
	"TC-FAULT-INTEGRITY-001":      "s3_get_delay_response_once",
	"TC-FAULT-INTEGRITY-002":      "s3_get_delay_response_twice",
	"TC-FAULT-INTEGRITY-003":      "s3_get_short_one",
	"TC-FAULT-INTEGRITY-004":      "s3_get_short_half",
	"TC-FAULT-INTEGRITY-005":      "s3_get_corrupt_first",
	"TC-FAULT-INTEGRITY-006":      "s3_get_corrupt_last",
	"TC-FAULT-INTEGRITY-007":      "s3_get_corrupt_random",
	"TC-FAULT-INTEGRITY-008":      "s3_get_corrupt_full",
	"TC-FAULT-INTEGRITY-009":      "s3_get_corrupt_middle",
	"TC-FAULT-INTEGRITY-010":      "s3_put_drop_stage",
	"TC-FAULT-INTEGRITY-011":      "s3_put_drop_repeat",
	"TC-FAULT-INTEGRITY-012":      "s3_put_drop_distinct",
	"TC-FAULT-INTEGRITY-013":      "metadata_rolling_mds_restart",
}

var faultWorkflow = caseWorkflow{steps: []workflowStep{
	{"校验故障前基线", []string{"baseline"}},
	{"注入外部故障", []string{"injected"}},
	{"确认故障生效", []string{"active-before"}},
	{"验证故障期间跨端读写", []string{"cross-client"}},
	{"复查故障状态", []string{"active-after"}},
	{"恢复外部故障", []string{"recovered"}},
	{"校验恢复后数据", []string{"persistence"}},
	{"清理独立客户端", []string{"released"}},
}}

var referenceSource = regexp.MustCompile(`^([a-z0-9_]+/){1,2}[A-Za-z0-9_-]+[.]yaml$`)
var sourceDigest = regexp.MustCompile(`^[a-f0-9]{64}$`)
var referenceOp = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
var referenceScene = regexp.MustCompile(`^config/plans/[a-z0-9_]+/[A-Za-z0-9_-]+[.]yaml#[A-Za-z0-9_-]+$`)

func validateReferenceFault(d CaseDefinition) error {
	keys := []string{"source", "source_sha256", "environment_contract", "filesystem_profile", "chaos_profile", "risk_level", "mode"}
	p := d.Parameters
	if bindings, ok := p["bindings"]; ok {
		keys = append(keys, "bindings")
		for _, b := range strings.Split(bindings, " | ") {
			if !referenceScene.MatchString(b) {
				return fmt.Errorf("%s: invalid fault binding %q", d.ID, b)
			}
		}
	}
	if err := validateParameterKeys(d, keys...); err != nil {
		return err
	}
	if !referenceSource.MatchString(p["source"]) || !sourceDigest.MatchString(p["source_sha256"]) || p["risk_level"] != "high" ||
		!slices.Contains([]string{"reference", "validation"}, p["mode"]) || (p["mode"] == "validation") != slices.Contains(d.Tags, "manual") ||
		strings.HasPrefix(p["source"], "external_chaos/") != slices.Contains(d.Tags, "external-chaos") {
		return fmt.Errorf("%s: invalid reference fault contract", d.ID)
	}
	prev := ""
	for i, step := range d.Steps {
		id := fmt.Sprintf("s%02d", i+1)
		if step.ID != id || step.After != prev || step.Actor != "" || step.Generation != 0 || step.Boundary != "" || !referenceOp.MatchString(step.Operation) ||
			!slices.Equal(step.Checks, []string{id + "-" + strings.ReplaceAll(step.Operation, "_", "-")}) {
			return fmt.Errorf("%s: invalid reference step %s", d.ID, step.ID)
		}
		prev = id
	}
	return nil
}

func validateFault(d CaseDefinition) error {
	crash := d.ID == CrashFilesID || d.ID == CrashWritebackID || d.ID == CrashReplayID || d.ID == CrashMDSID || d.ID == CrashMetadataID
	if !crash && d.Parameters["source"] != "" {
		return validateReferenceFault(d)
	}
	if err := validateParameterKeys(d, "environment_contract", "plan_file", "scene_name", "risk_level"); err != nil {
		return err
	}
	p := d.Parameters
	rule, ok := faultPlans[p["plan_file"]]
	valid := ok && rule.scenes.MatchString(p["scene_name"]) && rule.risk == p["risk_level"]
	w := faultWorkflow
	if crash {
		valid = p["plan_file"] == CrashManifestPlan && p["scene_name"] == "managed_client_sigkill" && p["risk_level"] == "high"
		w = crashWorkflow
		switch d.ID {
		case CrashWritebackID:
			w = writebackCrashWorkflow
		case CrashReplayID:
			w = replayCrashWorkflow
		case CrashMDSID:
			valid = p["plan_file"] == MetadataFaultPlan && p["scene_name"] == CrashMDSScene && p["risk_level"] == "high"
			w = mdsCrashWorkflow
		}
	}
	if scene, managed := integrityScenes[d.ID]; managed {
		plan := IntegrityS3Plan
		if scene == "metadata_rolling_mds_restart" {
			plan = IntegrityRollingPlan
		}
		valid = p["plan_file"] == plan && p["scene_name"] == scene && p["risk_level"] == "high"
	}
	if !valid || p["environment_contract"] != "dingostore_external_chaos_v1" {
		return fmt.Errorf("%s: unsupported external fault plan, scene, risk or environment contract", d.ID)
	}
	if err := w.validate(d); err != nil {
		return err
	}
	previous := ""
	for _, step := range d.Steps {
		if step.Actor != "" || step.After != previous {
			return fmt.Errorf("fault step %s must be coordinated after %q", step.ID, previous)
		}
		previous = step.ID
	}
	return nil
}

var embeddedFaults = sync.OnceValue(func() []Case {
	catalog, err := loadCatalog(definitionFiles, nil, true)
	if err != nil {
		panic("invalid embedded fault catalog: " + err.Error())
	}
	return catalog
})

// FaultCatalog is visible for inspection and the dedicated fault command only.
// Ordinary Lookup, suite selection and require_all_cases never use it.
func FaultCatalog() []Case {
	catalog := embeddedFaults()
	out := make([]Case, len(catalog))
	for i, c := range catalog {
		out[i] = cloneCase(c)
	}
	return out
}
