# Configurable client hosts

## Goal

An attached two-client case can place writer and reader on different SSH hosts using YAML. A cluster change edits host, mount, and remote helper paths rather than runner logic. Existing local attached and managed configurations remain valid.

## Configuration

Each attached client may set `host: user@hostname`. Empty host means the machine running `dingofs-test`. Remote clients require `environment.remote_helper`, an absolute path to the same `dingofs-test` build on each remote host. Host and helper values are validated as single SSH arguments, with no shell metacharacters. Managed clients remain local and reject host. A two-client group may use the same mount path on different hosts; on one host it requires distinct paths.

## Execution

The controller keeps reports and journals locally. It starts each remote helper over noninteractive SSH with the existing framed protocol; no cluster-specific host appears in Go code. Plan, preparation, and case execution all use the chosen host. The remote helper uses its own `/proc/self/mountinfo` to verify the mount. For different hosts, the pair must have the same nonempty DingoFS source and root, with nonzero mount IDs; local pairs additionally require distinct mount IDs and devices. A source mismatch blocks `plan` before data writes. SSH connection or protocol failure is reported as an error, and an unconfirmed remote helper exit quarantines the run namespace.

The current cluster uses different numeric UIDs for `sunjj` on different nodes. Cross-host cases therefore use a separate random `.dingofs-test-cross-host` namespace with directories mode `0755` and generated payloads mode `0644`; Go's `os.OpenRoot` requires directory read permission on the reader node. Only the writer can alter owned files through the helper protocol. Local cases retain the private `0700`/`0600` namespace. Other users can read generated test bytes, and this must be visible in the usage documentation.

## Validation

Unit tests cover parsing and rejecting unsafe hosts, remote helper paths, cross-host identity rules, and shared namespace permissions. A fake SSH transport integration test proves that writer and reader use their configured destinations and the existing protocol. Full Go tests and vet must pass. Live validation may use nodes 17 and 18, which currently mount the same filesystem. The present node 16 and 17 mounts have different filesystem names, so that pairing must be blocked until the mounts are aligned.
