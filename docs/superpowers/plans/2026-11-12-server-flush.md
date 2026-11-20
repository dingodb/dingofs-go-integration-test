# Server Flush Evidence Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement inline.

**Goal:** Replace unconditional writeback INCONCLUSIVE with measured server upload evidence, then run ten normal cases.
**Architecture:** optional typed cachegroup FlushController, strict bounded metrics transport, shared evaluator, handler wait and report evidence.
**Tech Stack:** existing Go helpers, YAML, SSH.
**Spec:** docs/superpowers/specs/2026-11-12-server-flush-design.md

1. RED/GREEN parser/evaluator tests: successful bytes, no successful requests, errors, pending/stage, identity/reset/missing/duplicates. Implement typed snapshot, transport and node/session plumbing.
2. RED/GREEN handler: baseline before write; wait after first exact-content read, before remount can introduce auxiliary writes; missing observer remains INCONCLUSIVE. Record server snapshots and verdict. Preserve existing content/path checks and diagnostic CI placement until live evidence passes.
3. Run focused/full tests, docs validation, fresh code review. Freeze binary and config. Run all ten on node40 under cluster40 lock, retain exact results and audit cleanup. If live metrics/version cannot support evidence, report the concrete gap without weakening verdicts.
