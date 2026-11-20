# 16 TiKV Attached 用例覆盖设计

## 目标

`configs/suites/attached/16-tikv.yaml` 应覆盖当前 16 环境现有挂载能够运行的全部 Case，并保持按拓扑和语义领域分组，方便分批执行和定位失败。

## 约束

- Attached 只复用 `configs/environments/16-tikv.yaml` 中已有挂载，不启动、停止、重挂载或修改客户端配置。
- 准入规则以 `applicability.Missing` 为准：只要当前单客户端或双客户端 Attached 拓扑能满足 Case 的角色和能力要求，该 Case 就必须至少被一个 Group 选择。
- 需要 `client.remount`、`client.crash`、`client.role-*`、`client.subdir-mount`、缓存控制、文件系统管理能力或 `reader2` 的 Case 不纳入本次覆盖。
- 保留现有普通/RDMA与跨节点可见性重复覆盖，因为它们验证不同拓扑。
- 不执行真实 16 集群测试；本次只完成配置、离线校验、覆盖测试和文档生成。

## 方案

考虑过三种方式：把所有 Case 塞进现有 Group、为每个 Case 建独立 Group、按拓扑与语义领域分组。选择第三种：第一种难定位失败且生命周期过长，第二种配置过度膨胀；领域分组能保持清晰，同时复用已有挂载生命周期。

新增或扩充以下 Group：

- `local-filesystem-features`：单客户端 xattr 功能。
- `same-node-consistency`：node16 普通/RDMA上的严格可见性与状态转换。
- `cross-node-file-operations`：只接受 bounded-convergence 的跨节点操作。
- `cross-node-filesystem-semantics`：只接受 close-to-open 的数据、打开句柄、链接和 I/O 行为。
- `cross-node-metadata`：跨节点元数据及目录一致性。
- `cross-node-xattr`：跨节点 xattr 行为。

新增 `tikv-attached-all`，按安全顺序包含全部 Group；保留现有快捷 Suite，并让 `tikv-cross-node` 覆盖所有跨节点 Group。

## 验收

- 自动测试从已注册 Case 和实际加载后的 `local-basic`、`cross-node-visibility` 拓扑计算 Attached 候选集合，断言每个候选至少在一个 Group 中出现。
- 自动测试断言所有被选 Case 在其 Group 中均无缺失能力。
- `tikv-attached-all` 必须按顺序选择全部 Group，且旧 Suite 仍可选。
- 生成的 Suite 覆盖文档与配置一致。

