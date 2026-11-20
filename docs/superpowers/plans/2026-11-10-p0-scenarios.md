# P0 Scenario Expansion Implementation Plan

> **For agentic workers:** Implement the tasks in order with failing tests before production changes.

**Goal:** Add large directory pagination and unlink with open FD scenarios from the legacy integration suite.

**Architecture:** Extend the existing helper protocol with bounded paged directory reading and a retained read FD. Expose these through Supervisor, then register two Go handlers with YAML contracts. Keep each scenario inside its owned test directory.

**Tech Stack:** Go, existing executor protocol, POSIX driver, case catalog.

**Spec:** Confirmed P0 scope in the conversation, based on the two referenced legacy YAML scenarios.

## Tasks

- [x] Add failing executor tests for page traversal (including duplicate detection support) and retained read FD after unlink; add the minimal POSIX/helper/Supervisor operations and rerun tests.
- [x] Add failing case tests for exact 5000-entry manifest and sampled stat, then implement and register `meta.readdir_pagination_large_dir`.
- [x] Add failing case tests for reading original data through an open FD after cross-client unlink and ENOENT on new path open, then implement and register `data.unlink_open_fd`.
- [x] Update suite selection and coverage docs; run focused and full Go tests, catalog generation, and inspect changes.
