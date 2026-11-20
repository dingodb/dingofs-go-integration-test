# Consolidate cluster 40 environment YAML

The current 40 environment has two YAML files because its local-read groups
use the validated `v1` client while `cache.remote_read` uses `main`. Keep the
existing environment default client binary and allow a Managed test group to
override `client_binary`. `Plan` and `Run` already use the resolved
`GroupSpec.ClientBinary`; the loader is the only missing binding.

1. Add a failing config test for valid per-group override and invalid
   relative/Attached overrides; implement strict binding in
   `internal/config/load.go`.
2. Add `--group NAME` for config-backed `plan` and `run`, so an individual
   group can still run after consolidation. Filter only after strict YAML
   validation; unknown groups and `--mount --group` are errors.
3. Move the borrowed `client-gn-auto` declaration, remote profile, and remote
   test group into `configs/local/40-dingostore.yaml`. Give only the remote
   group the `main` binary; keep `v1` as the environment default. Raise the
   shared health timeout to 60s for `main` initialization. Remove the duplicate
   remote-cache YAML.
4. Update current usage docs to the one-file matrix, keeping historical
   validation reports accurate. Run unit/race/vet/build, then `plan` and one
   bounded full matrix run on 40. Preserve exact report and cleanup evidence.
