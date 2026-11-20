# Direct final consistency audit

Added final-contract publication barriers to direct cross-client metadata, inode/xattr, subdirectory forward/reverse, directory identity, multi-reader permission, hardlink/symlink and held-descriptor phases. Legacy contracts retain immediate behavior. Manifest creation shares one barrier for the complete batch. Multi-reader phases share one boundary. Existing generation/CTO verification helpers supply boundaries for normal publish and serial content phases; rename absence checks now follow that verification, and unlink absence phases have explicit barriers.

WriteDuringReadConsistency keeps its legacy snapshot rule for legacy contracts. The final contract reads the whole held descriptor after the rewrite boundary and requires v2. Mtime final observation is a single endpoint sample rather than repeatedly publishing and extending the observation window. Same-client rename-held-descriptor persistence remains immediate.

Validation: `go test ./internal/cases -run TestDirectFinalBoundaries -count=1` passed (0.206s). Scaled 5ms tests cover direct metadata, xattr set/update/remove, four bidirectional subdir phases and held-descriptor rewrite, checking boundary counts and minimum elapsed time. A full internal/cases run was also started; still running at handoff. No managed cluster scenario was executed by this worker.
