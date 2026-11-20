# Continuous reader during writer recovery

User approved continuation: immutable fsync+close data, one independent reader kept alive through owned writer SIGKILL and cache-reuse restart, four existing cache profiles. No application/product change or shared-service fault.

16MiB payload and marker are generated independently; marker fsync precedes payload. Reader fresh-opens digest before Stat/EOF each round at100ms interval. Establish3 correct baseline rounds spanning200ms within10s, then crash owned writer via verified pidfd; maintain at least2s writer-down and target3 completed post-kill rounds within5s. Reader PID/token/mount and helper identity remain unchanged.

Concurrent sampling uses one thread exclusively owning reader Peer. Main records monotonic phase markers; each round records start/end and phase at each boundary, so in-flight requests are not mislabeled. No cross-host clocks. I/O errno is availability evidence, successful wrong content/length/metadata/EOF is integrity FAIL; transport loss is ERROR/coverage gap, never silent helper retry. Any mismatch remains failed even if later reads recover.

Restart only writer with same cache inode/path; writeback readiness requires two zero stage samples and no committed stage files (2min bound). Post-ready first round STARTING after readiness must be correct; sample at least2s and3 post-ready rounds, with no regression. Readiness is client mount/flag health plus stage drain, not time of first good data. Availability errors during fault are reported separately; no universal availability SLA assumed.

Coverage requires baseline, actual post-SIGKILL/pre-restart rounds, sampling overlapping restart, and post-ready rounds; missing phases INCONCLUSIVE rather than PASS. Thread must stop/join before helper closure and reader unmount. Namespace reclamation uses original independent digest and token only after observations; retain data on mismatch/unknown.

Limits: warmed same-node reader, one immutable version, writer-process fault only; no mutable-version atomicity, cold-reader or node/power/storage failure guarantee. Previous metadata boundary6FAIL remain open.
