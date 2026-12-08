# Continuous Reader Recovery Execution Plan

> Execute inline with superpowers:executing-plans; independent preflight safety and final evidence review.

**Goal:** Observe integrity, availability and first-post-ready correctness while writer crashes and restarts, without reader replacement.
**Architecture:** Existing pinned protocol/lifecycle scripts plus one bounded reader worker; explicit monotonic phase markers and independent oracle.
**Tech Stack:** Existing CLI/helper17/r15, Python system interpreter/pidfd, existing candidate.
**Spec:** ../specs/2026-11-06-continuous-reader-recovery-design.md

- [x] Build/test classification with wrong-data, transient errno, regression, readiness straddle and missing coverage fixtures.
- [x] Implement sampling and lifecycle; verify thread/Peer ownership, phase boundaries, reader continuity and safe reclamation; independent preflight review.
- [ ] Stage unique root and pinned binaries; record baseline mounts/shared hashes; no-cache first, remaining modes only after cleanup clear.
- [ ] Analyze every round and request overlap, distinguish integrity/availability/gaps; final resource audit, sanitized archives and independent review.

Ruling: Direct execution already authorized; no repeated approvals. Do not use synthetic tests as live coverage or conflate missing observation with successful reads.

## Execution ledger (2026-11-06)

- Classification, sampler and bounded readiness probe implemented; final local command `/usr/bin/python3 -m unittest -v test_classify test_sampler test_readiness` → 12/12 PASS. Tests and logs archived under `docs/40-continuous-reader-recovery-20261106-reports`.
- Preflight review raised three Important findings (unbounded stage I/O, cleanup with a live reader worker, loss of earlier bad content on later transport failure); fixed and verified, review confirmed closed.
- Remote setup command issued but completion unconfirmed. No `continuous.py` live command issued. Current sandbox denies SSH socket creation, exit255; two attempts preserved in execution status. Task3 and Task4 remain pending.
- Ruling: Preserve setup uncertainty and stop dependent live actions until connectivity is available; do not overwrite the remote root or convert local test success into a live PASS. Cost: matrix and final resource audit remain unverified.
- Resume details and limitations: [docs/40-continuous-reader-recovery-20261106-validation.md](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/40-continuous-reader-recovery-20261106-validation.md).
