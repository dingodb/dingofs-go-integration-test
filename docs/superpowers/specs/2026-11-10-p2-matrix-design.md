# P2 Cache Matrix and Cross-Host Validation Design

## Intent

Extend the P1 cases that passed on two no-cache mounts to representative cache modes and a real cross-host topology. Reuse the existing case implementations and independent data oracles.

## Scope and constraints

- On cluster 40, run all three P1 cases with local disk read cache, remote shared cache, and writeback profiles. Keep each profile in an independent managed Group, with serial execution and the 5-minute cleanup budget used for directory cases.
- On 17/18, use the existing attached mounts for `dingofs-stability-main16-3clients-4291`. Run sparse seek write, readdir mutation, and unlink/open-FD with writer on 17 and reader on 18.
- The 17/18 users have different UIDs. Existing cross-host files are mode 0644, so cross-host disjoint pwrite is outside this matrix. Do not change client mounts or shared filesystem permissions for this validation.
- Stage the current helper binary at unique paths on 17/18; leave `dingofs-test-r15` in place. Retain all reports, including failures. Require a READY plan before each run, inspect cleanup and process residue afterward.

## Approaches considered

1. Exhaustively cross all existing profiles and hosts. This gives broad coverage but repeats expensive 64 MiB and 500-file cases many times and mixes cache and topology effects.
2. Run three representative cache profiles on 40, then a separate cross-host read-oriented Group on 17/18. This isolates the effect of cache configuration from host topology and fits the available file permissions. **Chosen for this continuation.**
3. Run only existing baseline cases under the new profiles. This is cheaper but leaves the new P1 behaviors untested.

## Verification

Add dedicated P2 Suite entries without altering existing Groups. Validate generated catalogs and suite coverage, run local tests, run the 40 and 17/18 plans, then execute the suites and archive machine and Markdown reports. Report any failing product behavior as observed; do not relax assertions solely to make the matrix pass.
