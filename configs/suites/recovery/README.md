# 持久化与恢复测试怎么选

[全部 Suite](../README.md) · [通用故障回归](../../runs/fault/README.md) · [独立故障专项](../../specials/README.md)

**先看要验证的结果和需要控制的对象。** 验证受管客户端或临时缓存成员恢复后的数据，先查本目录。需要定向重启 MDS、模拟网络故障，或核对故障注入与恢复记录时，查独立故障专项。两边都有客户端崩溃场景，仅凭“进程被强杀”无法选定入口。

| 我想做什么 | 从哪里开始 | 入口的职责 |
|---|---|---|
| 验证同步、重挂或写回后的数据 | [恢复 Suite](#按验证目标选择恢复-suite) | `configs/suites/recovery/` 将用例与适用的客户端配置配对，用 `plan`、`run` 选择 |
| 一次安排客户端崩溃和缓存成员中断 | [通用故障 Run](../../runs/fault/README.md) | `configs/runs/fault/` 引用已有 Suite，安排执行顺序和控制节点，用 `plan --run-file` 预览 |
| 指定故障目标，验证故障前后状态和服务恢复 | [独立故障专项](../../specials/README.md) | `configs/specials/fault/suites/` 按主题选择故障用例 ID，用 `fault list`、`fault plan` 核对范围 |

## 按验证目标选择恢复 Suite

| 要验证的结果 | 选择文件 | 判定边界 |
|---|---|---|
| 正常卸载重挂后内容正确 | [remount.yaml](remount.yaml) | 同机、无缓存的正常重挂 |
| 写端异常退出后已同步的数据完整 | [client-crash.yaml](client-crash.yaml) | 分别检查 fdatasync 后仍打开、fsync 后已关闭的文件 |
| 写回积压能恢复，旧版本不会覆盖新版 | [writeback.yaml](writeback.yaml) | 覆盖重放、远端持久性及限速积压 |
| 临时缓存成员重启后，新挂载读到正确数据 | [cache-restart.yaml](cache-restart.yaml) | 分别在上传完成前后中断成员 |
| 观察未显式同步的写入在异常退出后的表现 | [crash-diagnostics.yaml](crash-diagnostics.yaml) | 仅作诊断，不能用来证明已同步数据的持久性 |

例如，[process-fault.yaml](../../runs/fault/process-fault.yaml) 组合了 [client-crash.yaml](client-crash.yaml) 和 [cache/fallback.yaml](../cache/fallback.yaml)。后者验证成员离线期间的读写与回退。若目标是成员重启后的写回恢复，请单选 [cache-restart.yaml](cache-restart.yaml)。

**实际执行前检查授权。** 普通重挂无需进程故障授权。通用计划中涉及强杀客户端或中断缓存成员的任务需要隔离资源和 `--allow-process-fault`。独立专项按[故障操作说明](../../../docs/fault-testing.md)核对专用环境、授权和回收条件。

## 离线预览与验收

在仓库根目录预览正常重挂。检查所选配置可以独立管理客户端。实际运行时核对重挂前的同步边界、重挂后的内容和资源回收证据。

```bash
./bin/dingofs-test-runner plan --summary --config configs/suites/recovery/remount.yaml \
  --environment configs/environments/40-dingofs.yaml
```

## 元数据持久性在哪里验证

[元数据常规回归](../../runs/metadata/README.md)覆盖日常操作、竞争和可见性。故障场景集中在 [metadata.yaml](../../specials/fault/suites/metadata.yaml)，使用 Go 工作流（`--workflow-go`）。[选测与离线预演](../../../docs/scenario-design/metadata/crash-consistency.md)列出了各组验证目标。

| 事件 | 选取方式 |
|---|---|
| 双端正常重挂，无故障注入 | 单选 `TC-FAULT-DUR-DIR-01` 并加 `--remount-control` |
| 客户端强杀后验证已发布目录树 | `TC-FAULT-CONSISTENCY-009` |
| 持续创建、删除、硬链接和改名覆盖期间强杀写端 | `TC-FAULT-DUR-META-01` |
| 持续写入独立文件期间强杀写端，逐文件核对内容 | [data-integrity.yaml](../../specials/fault/suites/data-integrity.yaml) 中的 `TC-FAULT-CONSISTENCY-015` |
| 写回积压期间强杀写端，检查原暂存盘逐块上传和无缓存复读 | [data-integrity.yaml](../../specials/fault/suites/data-integrity.yaml) 中的 `TC-FAULT-CONSISTENCY-016` |
| 写回重放期间再次强杀写端，检查两轮逐块上传及最终内容 | [data-integrity.yaml](../../specials/fault/suites/data-integrity.yaml) 中的 `TC-FAULT-CONSISTENCY-017` |
| 持续变更期间强杀单个 MDS，恢复集群后双端重挂验证 | `TC-FAULT-DUR-META-02` |
| 单个 MDS 定向重启 | `TC-FAULT-DUR-DIR-01` |
| 单个 MDS 强杀并恢复后重挂 | `TC-FAULT-DUR-DIR-01-EXT` |
| 隔离期间验证七项元数据操作的请求改道 | 单选 `TC-FAULT-EXTERNAL-CHAOS-006` 并加 `--mds-switch` |

**仅做正常重挂对照时，务必保留 `--remount-control`。** 省略该选项会选择真实 MDS 重启流程。参见[四种配置的离线预演与判据](../../../docs/fault-workflow-go.md#元数据恢复首批验证)。

`--remount-control` 和 `--mds-switch` 均要求单独指定对应的 `--case`，不能与 `--suite` 合用。后者的验收范围见[请求改道专项](../../../docs/scenario-design/metadata/mds-switch.md)。
