# Suite 历史版本

[2026-12-14-coverage-rules](2026-12-14-coverage-rules/) 与[同名Profile快照](../../profiles/.archive/2026-12-14-coverage-rules/) 保存迁移到 `coverage_rules` 前的正式配置。两处均可运行 `sha256sum -c SHA256SUMS` 校验。 在独立副本中恢复 `configs/suites/{attached,managed}`、`configs/runs` 和 `configs/profiles/{clients,topologies}`。用 `go test -buildvcs=false -tags=profilemigration -run ^TestCoverageRulesMigration$ ./internal/config` 核对迁移前后的用例、批次顺序、排除原因、客户端及资源配置。

[2026-12-14-topology-names](2026-12-14-topology-names/) 配套[同名 Profile 快照](../../profiles/.archive/2026-12-14-topology-names/)，保留组合改名前的 Suite 和 Run。请在独立副本中还原 `configs/suites/` 下的 `managed/`、`attached/` 和 `configs/runs/`，配套恢复 `configs/profiles/` 和当时的 Runner。[名称对照与验证](../../profiles/README.md#组合名迁移)

[2026-12-14-suite-levels](2026-12-14-suite-levels/) 与[同名 Profile 快照](../../profiles/.archive/2026-12-14-suite-levels/) 保存精简 Suite 入口前的文件。对应的[脚本迁移表](../managed/README.md#旧入口迁移)包含进程故障和缓存清理的独立入口。两处快照都可用 `sha256sum -c SHA256SUMS` 校验。核对精简前后的用例、客户端参数、各份 Run 的批次顺序及运行设置，可在仓库根目录运行 `go test -buildvcs=false -tags=profilemigration -run '^TestSuiteLevel(Migration|RunParity)$' ./internal/config`。

[2026-12-14-managed-domains](2026-12-14-managed-domains/) 保存按测试领域合并前的 Managed、Attached、运行清单和原说明。[新旧入口对照](../managed/README.md#旧入口迁移)列出对应文件和 Suite。配套 [Profile 快照](../../profiles/.archive/2026-12-14-managed-domains/) 保留当时的矩阵和客户端参数。两处快照都可在各自目录使用 `sha256sum -c SHA256SUMS` 校验。

还原时在独立副本中将 `managed/` 和 `attached/` 放回 `configs/suites/`，将 `runs/` 放回 `configs/runs/`，把配套的 `clients/` 和 `topologies/` 放回 `configs/profiles/`。在当前仓库根目录运行 `go test -buildvcs=false -tags=profilemigration -run '^TestManagedDomainMigration$' ./internal/config`，可逐批核对原有 Suite 的任务顺序、角色参数、资源和调度设置。

[2026-12-14-profile-layout](2026-12-14-profile-layout/) 保存 Profile 分层前的 16 份 Suite YAML 和原说明。旧入口可按上方迁移表查找，各文件用途见[目标索引](../../../docs/suite-selection.md)。恢复时配套使用[同名 Profile 快照](../../profiles/.archive/README.md#恢复与校验)。

## 早期入口调整

`2026-12-14/` 保存整理前的文件，子目录与原路径一致。使用日期目录内的 `sha256sum -c SHA256SUMS` 校验原件。正式清单及验收账本跳过隐藏目录。这里保留了旧相对引用，复现旧版本时先在独立工作副本恢复原路径并配套当时的 Profile。

| 旧入口 | 当时的入口与变更 |
| --- | --- |
| managed/rsync-regression.yaml | managed/file-tools.yaml 的 rsync，保留两项 |
| managed/tar-regression.yaml | managed/file-tools.yaml 的 tar，保留一项 |
| managed/cache-client-lifecycle.yaml | 同名文件新增 fault，覆盖单端读取和双端覆盖写 |
| managed/cache-consistency.yaml | 同名文件把写回后重挂切到显式全后缀配置 |
| managed/single-client-cache-modes.yaml | 同名文件声明远程写回的两个必测配置 |
| managed/strict-close-to-open.yaml | 同名文件增加 reopen，覆盖旧句柄关闭后重开读取新版 |
| README.md | [现用说明](../README.md) |
