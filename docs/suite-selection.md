# 回归套件选择与覆盖边界

正式配置以测试目标组织。Suite 选择已有 Group，名称中的 `all` 只代表该 Suite 声明的范围。Group 独立管理客户端生命周期，公共 `case_sets` 用于复用用例列表。

每个 Suite 的组顺序、实例数和用例成员由[正式 Suite 覆盖清单](generated/suite-coverage.md)从 YAML 生成。

## 推荐入口

下表中的配置路径相对于 `configs/suites/`。

| 用途 | 配置文件 | Suite |
|---|---|---|
| 单客户端缓存模式回归 | managed/single-client-cache-modes.yaml | single-client-all |
| 双客户端常规语义回归 | managed/cross-client-consistency.yaml | cross-client-regular-all |
| 发布后 10 秒最终一致性 | managed/strict-close-to-open.yaml | strict-cto-all |
| 双客户端基线回归，包含重挂载 | managed/cross-client-consistency.yaml | cross-client-all |
| 打开 FD 与大目录分页专项 | managed/cross-client-consistency.yaml | cross-client-p0-scenarios |
| 重挂载专项 | managed/cross-client-consistency.yaml | cross-client-restart-all |
| fsync 崩溃恢复验收 | managed/crash-boundaries.yaml | crash-recovery-all |
| 未 fsync 的崩溃诊断 | managed/crash-boundaries.yaml | crash-diagnostics-all |
| fdatasync 后保持 FD 打开的崩溃恢复 | managed/crash-boundaries.yaml | fdatasync-open-no-cache |
| 已同步写的崩溃恢复验收（fsync 和 fdatasync） | managed/crash-boundaries.yaml | crash-boundaries-all |
| 三客户端发布可见性（一写两读） | managed/multi-reader-visibility.yaml | multi-reader |
| 16 集群单客户端 Attached | attached/16-tikv.yaml | tikv-local |
| 16 集群跨机 Attached | attached/16-tikv.yaml | tikv-cross-node |
| 16 集群跨机补充 | attached/16-tikv.yaml | cross-node-recheck |
| 16 集群 Attached 全量 | attached/16-tikv.yaml | attached-regression |
| 16 集群 Managed 全量 | managed/16-tikv.yaml | managed-regression |

日常跨文件回归使用 `configs/runs/regular.yaml`，包含单客户端模式、跨客户端基线、缓存一致性和一写两读可见性；需提供三个客户端。运行这份 run-file 时用 `--environment` 指定统一环境，如 `configs/environments/40-dingostore.yaml`。四种缓存配置下的 10 秒最终一致性专项可单独选择 `strict-cto-all`。16 集群的 Managed 套件配对 `configs/environments/16-tikv-managed.yaml`。40 集群的 `filesystem-features.yaml` 子目录挂载组配对同主机环境 `40-dingostore-same-host.yaml`。

运行 `cross-client-p0-scenarios` 前，参与测试的 helper 必须由包含 `readdir_pages_at`、`open_read_held`、`read_held` 和 `close_read_held` 操作的当前源码构建；沿用旧 helper 二进制会拒绝这些操作。

40 集群执行该专项时使用 [40-dingostore.yaml](../configs/environments/40-dingostore.yaml)。统一环境的 `cleanup_timeout` 为 5 分钟，覆盖 5000 文件的所有权核对和清理；用例超时和断言保持不变。

缓存模式相关跨客户端场景已迁入 cache-consistency.yaml；cross-client-all 只覆盖基线文件。完整选择范围以[覆盖清单](generated/suite-coverage.md)为准。运行某一完整 Suite 后，不要叠加其普通、重挂载或 Profile 子集，以免重复执行。

`crash-boundaries-all` 包含 `crash-recovery-all` 的四个 fsync 恢复组和一个 fdatasync 后保持 FD 打开的恢复组。需要观察未同步写时，另选 `crash-diagnostics-all` 的八个诊断组。全部正常完成的诊断记录为 `OBSERVED`，退出码为 3。[崩溃边界套件配置](../configs/suites/managed/crash-boundaries.yaml)

以上为配置选择，不代表产品已通过这些测试。不同任务不能同时占用环境中的同一客户端资源池。

16 TiKV Attached 的执行位置、环境参数和 Group 选择见 [Attached 套件运行说明](../configs/suites/attached/README.md)。

## 专项入口

按配置定位问题时，基线使用 `managed/cross-client-consistency.yaml` 的 `writer-reader-baseline-all`，writeback 使用 `managed/cache-consistency.yaml` 的 `cache-writer-reader-writeback-all`。P0 专项的两个用例分别位于 `writer-reader-baseline-open-fd` 和 `writer-reader-baseline-large-dir`，需要显式选择 `cross-client-p0-scenarios` 或相应 Group。

同一 Case 在不同 Profile 下分别计为用例实例。跨客户端判定见[一致性契约](environment-yaml-configuration.md#一致性契约)。

## 入口迁移

| 原入口 | 当前入口 |
|---|---|
| `dual-client-modes.yaml` | `cross-client-consistency.yaml` |
| `dual-client-all` / `dual-client-regular-all` / `dual-client-restart-all` | `cross-client-all` / `cross-client-regular-all` / `cross-client-restart-all` |
| `dual-*` Group | 对应的 `writer-reader-*` Group；原 `dual-reader-*` 简化为 `writer-reader-*` |
| `40-crash-recovery.yaml` + `crash-recovery-all` | `managed/crash-boundaries.yaml` + `crash-recovery-all` |
| `40-crash-diagnostics.yaml` + `crash-diagnostics-all` | `managed/crash-boundaries.yaml` + `crash-diagnostics-all` |
| 旧 `crash-boundaries-all` 同时选择 fsync 与未同步写诊断 | 在 `managed/crash-boundaries.yaml` 中分别选择 `crash-recovery-all` 和 `crash-diagnostics-all` 可覆盖旧组合 |
| `40-single-client-modes.yaml` + `cache-mode-all` | `managed/single-client-cache-modes.yaml` + `single-client-all` |
| crash-fsync-close-* Group | crash-recovery-* Group，使用合并后的配置文件 |

旧 crash 文件归档至 configs/.legacy/suite-consolidation，仅用于历史对照，不是可运行入口。旧路径和 cache-mode-all 不提供运行时重定向，自动化脚本需要按上表修改。

## 覆盖清单与裁剪规则

[自动生成的覆盖清单](generated/suite-coverage.md)列出各 Suite 的成员和实例数，以及每个 Group 声明的客户端角色、Profile、契约和用例。实际主机、挂载与资源适用性由所选环境决定。生成命令：

```bash
go run ./cmd/dingofs-test-runner-suite-doc
go run ./cmd/dingofs-test-runner-suite-doc --check
```

正式配置保留原有稀疏矩阵，未把所有用例机械地扩展到全部 Profile。清单中的“未选择”仅代表没有配置该组合，不能解释为“不适用”或“已经验证无须测试”。没有明确依据的历史裁剪，应在下一轮覆盖评审中决定。

当前明确的选择规则：

- single-basic 在 11 种单端缓存模式下运行；每种模式另加对应路径验证。
- strict-cto 在四种模式下统一执行六个用例。
- `cross-client-consistency.yaml` 的三个元数据缓存对照组各执行 `meta.negative_dentry_rename_publish`。独立的 `cache-isolation.yaml` 有自己的用例清单。
- 重挂载和崩溃场景保持独立 Group。
- 多读端场景要求独立读端。按 Case ID 在覆盖清单中查找当前选用它的 Group，再通过目标环境核对客户端。
