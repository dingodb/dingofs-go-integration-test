# Client Recovery Execution Plan

> Execute inline with superpowers:executing-plans; owned fault scripts independently reviewed before use.

**Goal:** Validate graceful remount and process crash across four configured cache modes with explicit publication boundaries.
**Architecture:** Existing managed runner for normal remount; isolated bounded Python protocol driver for owned writer SIGKILL and cache-reuse restart.
**Tech Stack:** Existing Go CLI/helper protocol17/r15, Python, YAML.
**Spec:** ../specs/2026-11-06-client-recovery-design.md

- [x] Read semantics and stage recovery limitations; stage new own root/pinned binaries and capture preexisting mount/shared hashes.
- [x] Generate alias-free normal remount configs; static config.LoadFile check; run normal no-cache first then remaining modes and writeback split.
- [x] Implement bounded helper protocol and identity-gated fault controller; test protocol framing, held FD, lost response no retry, marker-before-payload, safe target rejection; independent safety review.
- [x] Run12 fault samples, strict4 fsync plus8 diagnostics; record actual stage cut/replay coverage without manufacturing guarantees.
- [x] Audit processes, mounts, ports, cache reuse and shared preservation; archive evidence and independent final review.

Ruling: Same-node independent clients on40 are sufficient for this client-process fault scope; cross-node CTO16PASS remains independent evidence. No cluster-service faults. Application and product code unchanged.

Ruling: 原CLI正常场景仅内容/长度，补4个禁止KILL的正常元数据探针，完整mtime/EOF断言。首个故障控制器误判可复用MountID，保留ERROR并以原oracle补验PASS；正式矩阵用r2新目录。
Final: normal8PASS/1INC，正式fault4strictPASS+8OBSERVED，writeback3个样本残留4MiB块且loader确实加载1块后清空。13个显式SIGKILL，70个专用客户端均退出，原3挂载/共享二进制保持。最终独立证据复核无阻断问题，四阶段归档及成员哈希全部匹配。
