# Implementation ledger: docs/superpowers/plans/2026-09-22-dingofs-test-p01-p04.md

用户已确认实施，模块名暂用 `dingofs-test`。旧设计文档保持不变。

后续状态（2026-09-23）：16-tikv Attached 和 40 集群 Managed 已完成有限真实验收；40 集群结果见 [记录](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/40-managed-profile-validation.md)。以下任务表保留原实施阶段的历史状态。

## Pre-flight

| Producer -> Consumer | 接口检查 |
| --- | --- |
| 1 -> 3,4,8 | Ledger 私有持有契约；场景只拿检查接口；Report 决定退出码 |
| 2 -> 3,4,7 | helper 是唯一目标 I/O 边界；控制器只持有监督进程 |
| 5 -> 6,7,8 | GroupSpec 独立于具体驱动，Runner 注入 Driver |
| 6 -> 8 | session 覆盖组内全部实例，资源保留贯穿清理 |

Ruling: 不执行依赖 Git 的 worktree/commit/ledger 脚本，使用本文件记录过程 — 计划明确禁止初始化 Git，当前无仓库 — 无提交级回退记录。

## Tasks

- [x] 1 独立数据与不可变判定
- [x] 2 helper 与 Attached 边界
- [x] 3 Attached CLI/API 闭环
- [x] 4 有界取消、清理、JUnit
- [x] 5 配置与 Profile
- [x] 6 GroupSession 生命周期
- [x] 7 Managed 驱动（真实挂载/卸载验收待补）
- [x] 8 双配置、多场景与使用文档（本地 fixture）

实施阶段真实环境验收未执行；后续使用已指定的目标和客户端完成有限验收，见上方记录。

Task 1: complete. 反例先出现 PASS 误判、契约未校验和代际忽略；实现后 `go test ./...` 通过（check、report）。

Tasks 2-4: helper/真实临时目录、CLI/API smoke、JUnit、取消与所有权测试通过；`go test -race ./...` 通过。ENOENT、跨帧读写、同长度损坏、协议错身份/序号、写响应丢失、stderr 限额、提前取消、未知文件和替换 symlink 均已覆盖。

Ruling: 首批文件操作只接收实例内单层文件名，成功后保留空 run 目录 — 避免引入尚未测试的递归路径及跨实例删除 — 后续目录场景需显式扩展 API。

Task 5: unknown YAML、多文档、非法 Profile、未实现场景和多 MDS argv 反例先失败，结构化解析/渲染后全量测试通过。YAML v3.0.5 经批准下载。

Task 6: 丢失带错误返回的资源、重复关闭、borrowed 误回收、保留/隔离反例先失败，Session 实现后通过。Runner 已统一 Prepare -> 多实例 -> Close。

Task 7: 复用 PID、无身份进程、缺配置启动反例先失败；加入真实子进程的提前退出、就绪超时回滚测试。挂载就绪/卸载成功仍需真实 FUSE 目标验收，不用普通目录冒充真实挂载。

Task 8: overwrite 两代检查反例先失败，场景实现后通过；两 Profile x 两场景通过生产 Runner、真实 helper/临时文件、fixture lifecycle 验证，资源日志与启动/停止记录交叉核对。准备失败后四个已选实例均保留。

Ruling: 双组验收 fixture 位于 executor 的外部测试包而非 tests/group_session_test.go — 复用同一个仅测试二进制的 helper 工厂，避免产品暴露跳过身份检查入口 — 测试文件位置与计划不同。

Ruling: Managed 本地工作目录、配置、日志及缓存文件暂不自动递归删除 — 保留诊断证据且不混淆卸载与数据清理 — 长期回归需要显式保留期管理。

## Final Review

已按 executing-plans 要求完成一次独立只读全量复核，发现两项 Important，无 Critical/Minor。

- Final: fixed 握手失败吞掉清理证据 — TestHandshakeFailurePreservesCleanupEvidence RED -> GREEN；返回错误保留清理链和残留 PID/start token/namespace。
- Final: fixed 新实例未绑定准备时 MountID — TestMountReplacementBetweenCasesCannotPass RED -> GREEN；首实例后替换挂载，后续实例 ERROR，不再整组 PASS。
- Final: fixed prepare 健康 helper 残留时仍停止客户端 — TestResidualHealthHelperPreventsClientStop RED -> GREEN；保持隔离和资源日志，不卸载仍有在途 I/O 的客户端。
- 启动日志采集补充实际本地日志文件，TestObserveReadsActualClientLog RED -> GREEN；不能只读取 console.log。
- race 子进程测试初次失败因 race runtime 默认退出等待消耗用例期限，测试工厂给子进程设置 `GORACE=atexit_sleep_ms=0`；不改变生产期限。

Ruling: 复核暂不判断真实 FUSE/二进制兼容、跨端/MDS/远程缓存行为 — 没有真实目标且后者属于 P05-P09 — 不得用本地通过替代产品验收。

Ruling: 不承诺防御有管理员权限的恶意挂载/路径竞态 — 与设计安全范围一致，测试目录采用排他创建和身份检查 — 此类威胁需额外隔离环境。

复核暂置的启动日志采集已通过新增反例与全量验证覆盖，不作为未处理问题。

Ruling: 当前构建使用 `-buildvcs=false` — 自动 VCS stamping 在本工作区返回 exit 128，按既定约束不初始化或修改 Git — 二进制暂不包含 VCS 版本戳。

## Final Verification

- `go test -count=1 ./...`: 11 个测试包通过。
- `go test -race -count=1 ./...`: 11 个测试包通过。
- `go vet ./...`: 通过。
- `go build -buildvcs=false -o bin/dingofs-test ./cmd/dingofs-test-runner`: 通过。
- `./bin/dingofs-test-runner --help`: 退出 0，输出 run/plan 两种接入用法。
- 示例配置 `plan`: 退出 2，四个实例均 BLOCKED，原因是示例二进制不存在；未启动客户端。
- 用项目普通目录冒充挂载点的负向 CLI 验证：退出 2，未创建目标 namespace 或 output。
- `go test -tags=realenv ./tests -run '^$'`: 仅编译真实验收入口，通过，未执行真实环境用例。
- 原八份 MD 的 SHA-256 与实施前完全一致，包括最终设计和已批准实施计划。

按 finishing-a-development-branch 收尾检查保留原工作区；没有 Git 分支可合并，不提交、不推送、不删除工程。
