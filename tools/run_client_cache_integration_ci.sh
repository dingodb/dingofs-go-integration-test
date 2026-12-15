#!/usr/bin/env bash
# Usage: run_client_cache_integration_ci.sh BINARY SHA256 CONFIG ENVIRONMENT OUTPUT TASK [integration|diagnostics|full|recovery]
set -euo pipefail
umask 077
if [[ $# -lt 6 || $# -gt 7 ]]; then
  echo 'Usage: run_client_cache_integration_ci.sh BINARY SHA256 CONFIG ENVIRONMENT OUTPUT TASK [integration|diagnostics|full|recovery]' >&2
  exit 2
fi
binary=$(realpath "$1")
expected=$2
config=$(realpath "$3")
environment=$(realpath "$4")
output=$5
task=$6
suite=${7:-integration}
: "${DINGOFS_ENV_LOCK_DIR:?Set the shared environment lock directory}"
case "$suite" in integration|diagnostics|full|recovery) ;; *) echo 'Invalid suite' >&2; exit 2;; esac
# A new private directory prevents overwriting evidence from a prior task.
mkdir -m 700 "$output"
output=$(realpath "$output")
cp "$binary" "$output/dingofs-test-runner"
binary="$output/dingofs-test-runner"
actual=$(sha256sum "$binary")
actual=${actual%% *}
if [[ "$actual" != "$expected" ]]; then echo 'Binary SHA256 mismatch' >&2; exit 2; fi
printf '%s\n' "$actual" > "$output/binary.sha256"
cp "$config" "$output/suite.input.yaml"
cp "$config" "$output/suite.yaml"
cp "$environment" "$output/environment.yaml"
# Inputs may contain environment details; restrict access to saved evidence.
chmod 700 "$output"
chmod 600 "$output/environment.yaml"
config="$output/suite.yaml"
environment="$output/environment.yaml"
# Validate original syntax before PyYAML can normalize or fold duplicate keys.
if "$binary" validate --config "$config" --environment "$environment" > "$output/validate-input.stdout" 2> "$output/validate-input.stderr"; then
  code=0
else
  code=$?
fi
printf '%s\n' "$code" > "$output/validate-input.exit" || exit 2
if [[ $code -ne 0 ]]; then exit "$code"; fi
# This entry accepts self-contained YAML only; copying must not change imports.
python3 - "$config" "$environment" "$output/results" "$suite" <<'PYCONFIG'
import sys, yaml
for path in sys.argv[1:3]:
    doc = yaml.safe_load(open(path))
    if not isinstance(doc, dict) or any(k in doc for k in ('profile_files', 'environment_file', 'environment_profiles_file')):
        raise SystemExit('CI entry requires self-contained config/environment (no file imports)')
doc = yaml.safe_load(open(sys.argv[1]))
doc.setdefault('run', {})['output'] = sys.argv[3]
if sys.argv[4] not in doc.get('suites', {}):
    raise SystemExit('unknown CI suite')
with open(sys.argv[1], 'w') as f:
    yaml.safe_dump(doc, f, sort_keys=False)
PYCONFIG
args=(--config "$config" --environment "$environment")
set +e
"$binary" validate "${args[@]}" > "$output/validate.stdout" 2> "$output/validate.stderr"
code=$?
printf '%s\n' "$code" > "$output/validate.exit" || exit 2
if [[ $code -eq 0 ]]; then
  "$binary" plan --strict-coverage "${args[@]}" --suite "$suite" --task-id "$task-plan" --lock-wait 0s > "$output/plan.json" 2> "$output/plan.stderr"
  code=$?
  printf '%s\n' "$code" > "$output/plan.exit" || exit 2
fi
if [[ $code -eq 0 ]]; then
  if [[ ${DINGOFS_ALLOW_PROCESS_FAULT:-0} == 1 ]]; then args+=(--allow-process-fault); fi
  "$binary" run --strict-coverage "${args[@]}" --suite "$suite" --task-id "$task" --lock-wait 0s > "$output/run.stdout" 2> "$output/run.stderr"
  code=$?
  printf '%s\n' "$code" > "$output/run.exit" || exit 2
fi
exit "$code"
