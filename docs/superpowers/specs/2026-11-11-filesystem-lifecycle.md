# Filesystem lifecycle

> 本文的标量 `filesystem` 加 `filesystem_lifecycle` schema 已整体废弃，由 `2026-11-13-inline-s3-credentials-design.md` 中的统一 `filesystem` 对象取代。本文仅保留为历史背景；`access_key_env` 和 `secret_key_env` 也已不再支持。

User-approved direction: existing filesystem preflight plus opt-in creation for automated runs.

Approaches: keep external provisioning (simple but incomplete isolation); implicitly create missing names (rejected: hides configuration mistakes); explicitly select existing/create (chosen).

Keep environment.filesystem as the existing name or create-mode prefix. Add filesystem_lifecycle with mode existing/create, absolute controller-local dingo_binary, timeout (default 60s), and S3 endpoint/bucket/access_key_env/secret_key_env for creation. Omitted lifecycle preserves legacy behavior with explicit unverified evidence; configured existing mode performs mandatory lookup. New CI examples select create.

Create one filesystem per runnable managed client group, using a random session suffix; never adopt a collision. Plan only queries and validates credentials, never creates. Run records intent before mutation, verifies creation by listing, and passes the generated name to every client and restart. Command failures and ambiguous results retain resources. Only successfully created filesystems may be deleted, after all cases pass and client session closes successfully. Failed runs retain resources. Record actual name, MDS, ownership/status in a durable per-session journal and report. Never log credentials or raw CLI output. Filesystem deletion does not promise immediate object reclamation.

CLI dialect follows locally available Dingo command templates: fs list/create/delete --mdsaddr --format json; delete uses --noconfirm. JSON errors and unsupported shapes fail closed. No live cluster modifications during development. Existing attached and cache-only workflows remain unchanged.


## Attached completion

User confirmed final design: attached requires only existing mount paths, no filesystem name or MDS/creation settings. Validate configured attached mounts as DingoFS even without optional expected_mount; preserve direct --mount generic POSIX entry point through internal-only AllowNonDingoFS. Collect observed per-client identity in typed attached_mounts fields on plan/run reports and display targets in Markdown. Preserve multi-client identity constraints and borrowed-resource lifecycle. No backend MDS is inferred from mount names.
