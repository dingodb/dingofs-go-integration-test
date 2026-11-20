# Final whole-handler review

Read-only source audit of registered pair/readers handlers, using the approved final-consistency plan and implementation reports. No tests or managed scenarios were rerun. Core helper internals and the timing-field changes owned by the parent were outside this review.

## Important findings

1. **Unlink-held-FD setup still requires immediate cross-client visibility.** `internal/cases/unlink_open_fd.go:42` opens the reader descriptor immediately after the writer creates the file, with no initial publication boundary. A reader returning ENOENT during its allowed initial 10 seconds fails the case before the already-migrated deletion loop can run. Add a final-contract setup barrier before opening the held descriptor. The held read at line 52 and content assertion at line 56 also execute immediately after the cross-client unlink; for the requested arbitrary-intermediate-state contract, defer that final held-content assertion to the unlink boundary while retaining `mutationDone` as the shared origin for the subsequent path-absence audit. Leave legacy/same-client behavior unchanged.

2. **Concurrent readdir still rejects intermediate namespace states.** `internal/cases/readdir_mutation.go:62` and `:67` fail on empty/oversized pages or duplicate entries during ongoing cross-client namespace mutations. Those intermediate listing anomalies must be evidence only under final-consistency; structural and exact-set assertions belong in the existing final endpoint audit. In addition, the scan at `:55` begins immediately after creating/seeding the directory, with no initial publication boundary; `operation` at `:56` treats an allowed initial ENOENT as a hard error. Establish the seeded directory boundary before scanning, or explicitly tolerate intermediate ENOENT while continuing to fail transport/permission errors immediately.

No additional concrete blocker was found in the inspected direct metadata, xattr, subdirectory, link, directory identity, normal-publication, generation/chunk multi-reader, IO, and shared-loop callers. MultiReaderVisibility uses one publication origin with concurrent reader loops; generation/chunk final hot/cold checks retain a shared origin. A reported live truncate mismatch at its final endpoint remains a valid failure, not a migration defect.

## Follow-up verdict

The parent fixed both findings, and a focused source reinspection confirms they are resolved: unlink setup now has a publication barrier and its held-content audit waits on `mutationDone`, which is retained for the path-absence loop; readdir setup has a seed barrier and concurrent page/duplicate assertions apply only to legacy contracts, with the final audit unchanged. The additional single-directory setup barrier and second-scan handshake correctly avoid requiring intermediate content visibility; its full final audit still waits on the writer completion boundary. No new blocker found in these fixes. No tests rerun during this reinspection.
