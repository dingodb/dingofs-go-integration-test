# Attached 一致性契约与跨主机前置条件设计

## 背景

`configs/suites/attached/16-tikv.yaml` 使用 node16/node17 的既有挂载。实机结果为 51 个用例中 23 个失败：1 个失败来自两端运行用户 UID/GID 不一致且测试文件为 `0644`；其余 22 个失败集中在数据、inode 属性、目录项、readdir 和 xattr 的跨客户端陈旧读取。

源码与运行参数表明，当前客户端具有 FUSE attr/entry 1 秒缓存、VFS dentry/inode 10 秒缓存、readdir 缓存和 keep-cache，且没有发现跨客户端 mutation invalidation 通知。因而该既有挂载能证明的是 TTL 驱动的最终收敛能力，不能在未验证客户端能力时宣称严格 close-to-open。

一致性契约不是多余配置。它是测试判定标准；问题在于 Attached 套件把无法控制、也未验证缓存配置的既有挂载声明成了严格 close-to-open。

## 目标

1. Attached 常规回归只声明它能验证的契约，不以重试掩盖严格 CTO 失败。
2. 严格 close-to-open 用例继续在 Managed、Profile 可控的独立客户端上执行。
3. 有界收敛窗口必须大于已知最大 TTL，并包含调度和 RPC 裕量。
4. 跨主机测试在运行用例前验证 reader 对 writer 创建对象的实际访问能力。
5. Attached 报告留下足够的客户端运行证据，以解释契约是否适用。

## 非目标

- 不修改 DingoFS 客户端源码或其缓存一致性实现。
- 不把只接受 `close-to-open` 的 Case 改造成轮询通过。
- 不由 Attached runner 重启、重挂载或重配现有业务客户端。
- 不自动修复远端账户、组或 ACL。

## 方案

### 1. Suite 分层

`attached/16-tikv.yaml` 的默认跨节点 Suite 采用 `bounded-convergence`。其中只保留 Case 元数据允许该契约的用例。当前只接受严格 `close-to-open` 的 Case 从 Attached 常规 Suite 移除，不修改 Case 的 oracle。

严格 CTO 覆盖继续由 `configs/suites/managed/strict-close-to-open.yaml` 承担。Managed 模式创建并控制客户端 Profile，因此可以把 Profile 与测试结论绑定。

Attached 如将来需要严格验收，应新增显式的 capability Suite；只有探测到并记录所需缓存能力后才能 READY，否则在 plan/preflight 阶段拒绝，不允许运行后用失败结果猜测配置。

### 2. 有界收敛窗口

当前实现把窗口硬限制为 10 秒，而实机 VFS TTL 本身就是 10 秒。这没有为定时误差、远端 helper 调度、RPC 和 FUSE 往返留下余量。

将通用窗口上限从 10 秒提高到 60 秒；16 TiKV Attached 使用 15 秒，表达“已知 10 秒 TTL + 5 秒执行裕量”。窗口仍是失败上限，不是固定等待：观察到目标状态后立即结束。

报告继续记录每次 observation 的 elapsed 和最终窗口，便于发现接近窗口上限的退化。

### 3. 跨主机权限前置检查

仅比较用户名或 UID/GID 不足以判断权限，因为 ACL、共享组和服务端权限映射都可能改变结果。runner 在正式 Case 前执行一次最小可逆探针：

1. client1 在本次隔离测试命名空间创建目录和文件；
2. client2 读取文件并尝试写入一个探针文件或对允许修改的探针执行写操作；
3. 两端校验结果后清理探针；
4. 任一步失败则 Group 在执行 Case 前失败，并报告两端身份、配置 mode 与具体 errno。

探针验证实际能力，不自动 chmod 为全局可写，也不放宽生产挂载目录。`cross_host_permissions` 仍描述测试创建对象的 mode，但配置校验应提示：跨 UID/GID 的双向写场景通常需要共享组、ACL 或显式的安全权限策略。

只读跨客户端 Case 可以只要求 reader 可读；需要第二客户端修改 writer 对象的 Case 必须要求跨主机写。所需级别从 Case 已注册的 execution operations/capabilities 推导，而不是在 YAML 重复声明 writer/reader 角色。

### 4. Attached 客户端证据

plan/run 对每个 Attached client 记录以下可获得证据：

- host、mount path、mount source/root 和 mount identity；
- 远端 helper 实际运行身份（user、uid、gid、supplementary groups）；
- 能可靠取得时，记录 dingo-client 可执行文件路径、版本/摘要和配置文件摘要；
- 能从进程参数或配置解析时，记录与一致性有关的 cache/TTL/keep-cache/readdir/writeback 参数；无法取得的字段明确标为 unknown。

证据进入结构化 report/plan，不把配置文件中的密钥写入报告。严格能力判定只能基于已确认字段；unknown 不得被当作满足严格 CTO。

### 5. Case 分类

不按 hosts 上的 writer/reader 标签分类客户端。客户端身份仍是 `client1/client2/client3`，Case 自身的 execution requirements 决定某一步由哪个客户端执行。

为诊断和覆盖报告增加缓存层分类：data/page、inode-attr、dentry/namespace、readdir、xattr、open-fd。分类用于报告与选择，不改变 Case 的 pass/fail oracle。

## 配置结果

16 TiKV Attached 常规 Suite：

- node16/node17 仍分别由 `client1/client2` 使用普通挂载；
- bounded 用例窗口改为 15 秒；
- 严格 CTO-only Case 不再属于默认 Attached Suite；
- 跨主机写能力不满足时在 Case 执行前给出明确 preflight 错误，而不是产生业务断言失败。

Managed 严格 Suite：

- 保持现有逐客户端 Profile 写法和严格 oracle；
- 不因本次 Attached 实机失败而放宽契约。

## 测试与验收

1. 配置测试：Attached 默认 Suite 不包含 CTO-only Case，窗口 15 秒可加载；超过 60 秒拒绝。
2. oracle 测试：strict Case 在第一次陈旧读取时仍失败，bounded Case 可在窗口内收敛。
3. preflight 测试：同 UID、共享组/有效权限通过；EACCES 在 Case 前失败并带两端身份与 errno；只读需求不误要求写权限。
4. 报告测试：Attached 证据结构化输出、unknown 明示、敏感字段脱敏。
5. 回归：`go test ./...`；随后只在用户指定时重跑 node16/node17 实机 Suite，不自动改动现有挂载。

## 风险与边界

- 15 秒是针对当前已观测 10 秒 TTL 的环境基线，不代表产品 SLA；客户端参数变化后应同步调整或从可靠证据推导。
- 权限探针只能证明本次测试命名空间中的实际访问能力，不能证明所有目录的权限策略。
- Attached 证据可能因进程权限或启动方式不完整；这种情况允许 bounded 回归，但不得据此宣称严格 CTO。
