# 历史故障用例的 Go 编排与对照

在 fault plan、precheck、run、recover 中加 `--workflow-go` 可选择新路径。此选项只影响 84 条历史用例。指定相同的环境、用例和工具版本，恢复时必须沿用原执行引擎。默认仍走原执行路径，待现场对照后再决定切换。GC 仍为预留项。

## 职责和边界

Go Runner 内嵌展开后的步骤与参数，负责业务步骤、同步、校验、租约、恢复及 fault.json 记录。受管主机通过 SSH 运行内嵌的 Python 3 辅助程序，负责隔离挂载、测试盘、受管进程生命周期与 POSIX 操作。运行候选路径无需检出历史 Python 工程。更新快照和运行旧版对照仍需该工程。远端需要可用的 Python 3、pidfd、DingoFS 客户端和相应用例的系统工具。

故障注入由 dingofs-chaos-tool 负责，版本固定到 3b62fc2efa31c0218a24ea8ffe2cd65a8b00a6ee。新增定向 MDS 重启、受管进程信号、固定缓存权重、指定连接断开和隔离缓存块截断。重启受管进程时先由 Runner 拉起替代进程，再由工具核验。未能确认恢复时保留 pending 标记和现场，禁止直接删除标记后重跑。中断后 recover 仅尝试恢复能核对归属的故障，无法证明客户端已清理时仍会报错。

## 分批验证

[逐条绑定表](generated/fault-workflow-bindings.csv)按去重后的计划和场景组合统计。每条用例可能多次调用同一场景。ALIAS-06、07 的并发步骤包含断连动作。

|批次|条数|现场验收重点|
|---|---:|---|
|baseline|3|缺桶、凭证异常和隔离缓存业务检查|
|single|64|单一场景的命中、读写数据、目标身份与恢复|
|composite|11|多个场景的先后顺序、重叠时间与逆序恢复|
|blocked|6|保持机器重启、四条 TiKV 和已禁用 S3 DNS 用例的限制|

全部 84 条共 1118 个步骤，其中未被静态限制的 78 条共 1001 个步骤。未被静态限制仍须满足现场预检。不能直接运行包含受限项的 all 套件。实际执行仍需专用故障窗口和原有两个授权参数 `--allow-external-fault --allow-high-risk`。

## 离线检查

从 Go 仓库根目录执行。第一条命令检查原始 YAML 摘要和展开结果。源变更经过复核后才能使用 --write 刷新快照。生成旧版计划需要原始工程。

```bash
python3 tools/fault_workflows.py
export DINGOFS_CHAOS_TOOL_PATH="$(realpath ../dingofs-chaos-tool)"
runner=bin/dingofs-test-runner
envfile=configs/environments/dedicated/79-dingostore.yaml
suite=configs/specials/fault/suites/all.yaml
"$runner" fault plan --environment "$envfile" --suite "$suite" >old.json
DINGOFS_FAULT_REFERENCE_PATH=/nonexistent "$runner" fault plan --workflow-go --environment "$envfile" --suite "$suite" >new.json
python3 tools/compare_fault_workflows.py old.json new.json --csv docs/generated/fault-workflow-bindings.csv
```

现场对照按相同用例、环境和版本分两次独立运行，确认一次恢复完成后再运行另一次。用 `--journals 旧目录/fault.json 新目录/fault.json` 追加一对记录，可重复传入。加 `--require-all` 会在缺少任一可对照用例时失败。工具核验计划、运行 ID、按序步骤、检查结果、动作绑定和释放标志。仍需复核故障实际命中、数据内容、时间交集与资源残留，不能仅根据计划相同切换默认路径。

## 当前差异

共享缓存清空步骤只等待各成员用量不超过 1 MiB，不会驱逐其他业务的数据。若无法建立该基线，用例失败。远端并发模型与历史业务脚本独立实现，存储错误、进程重启、连接与缓存指标等断言还需逐条现场复核。尚无现场成对运行记录。
