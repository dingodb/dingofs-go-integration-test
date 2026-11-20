# Filesystem Semantics 20 Coverage Audit

Local verification date: 2026-11-11. Local PASS means handler, definition, protocol, configuration, and contract tests passed; it does not imply a real DingoFS cluster PASS.

| Family | Cases | Local status | Cluster status |
|---|---|---|---|
| Manifest | `metadata.cross_client_manifest_10k` | PASS | Not run |
| Links | `data.hardlink_inode_coherence`, `data.symlink_semantics` | PASS | Not run |
| Xattr | `xattr.lifecycle_matrix`, `xattr.cross_client_visibility`, `xattr.namespace_mutation_matrix`, `xattr.unlink_recreate_isolation`, `xattr.large_value_boundary` | PASS | Not run |
| Subdir mount | `mount_subdir.bidirectional_visibility`, `mount_subdir.remount_persistence` | PASS (local Managed path) | Not run |
| Quota | `quota.fs_capacity_boundary`, `quota.fs_inode_boundary`, `quota.subdir_capacity_inode_matrix`, `quota.mutation_reclaim_matrix`, `quota.cross_directory_move_accounting` | PASS with typed fake controller | Control tool not deployed |
| Dirstat | `dirstat.basic_delta_matrix`, `dirstat.rename_accounting`, `dirstat.recursive_reconcile` | PASS with typed fake controller | Control tool not deployed |
| Warmup | `warmup.directory_filelist_matrix` | PASS with typed fake controller | Control tool not deployed |
| Trash | `trash.delete_restore_integrity` | PASS with typed fake controller | Control tool not deployed |

The dedicated suite is `configs/suites/managed/filesystem-semantics.yaml`; its unified cluster environment is `configs/environments/40-dingostore.yaml`. The configured control-tool path must be deployed before cluster execution. Raw cluster reports must be archived before any cluster status is changed.

Current execution requires `--allow-filesystem-control` for selected management cases. `control_tool` is inventory only; the legacy mutable YAML flag does not grant runtime permission.
