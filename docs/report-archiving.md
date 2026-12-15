# 测试报告的保留、归档和恢复

在仓库根目录打开 `output/index.html`。当前记录用于趋势、日报和复测。展开“历史归档”可找到已移出的批次，点开批次后可用浏览器查找原路径、运行名称、套件名或 RunID。归档页列出每个用例状态的数量。整体结论以当次报告为准。

本机的 `output/.archive/experiments/index.html` 收录了两处旧实验目录中的 23 份报告。`historical-results.tar.gz` 按仓库相对路径保留当时的配置、脚本、示例副本和完整日志。站点私有凭据配置已单独移出，未打入归档。可在仓库根目录运行 `python3 tools/archive_reports.py --verify output/.archive/experiments` 校验这批记录。

## 日常使用

工具面向 Linux，建议使用 Python 3.11 及以上版本以识别纳秒时间戳。日常归档只处理本仓库的 `output/`。工具优先使用 `bin/` 下的报告生成器和 40 集群离线验收台账程序，缺失时用 `go run` 从源码执行。日常清理不会启动测试、挂载客户端、操作缓存或向外发送报告。

```bash
# 查看候选目录、文件数、原始大小、跳过原因
python3 tools/archive_reports.py

# 在本轮测试和报告发布都结束后执行
python3 tools/archive_reports.py --apply
```

默认预览与 `--dry-run` 等价。`--apply` 有候选记录时才创建归档和刷新首页。可将第二条命令放入每日 CI 维护任务，单独收集它的退出码和 JSON 输出。请与测试、恢复操作和其他报告发布任务串行执行，沿用测试环境的 `DINGOFS_ENV_LOCK_DIR`。工具会检查本地锁、已指定的外部锁及环境状态，并通过目录锁排除其他归档进程。检查锁不能阻止稍后启动的其他测试。

所有默认运行保存在 `output/runs/<RunID>/`。日常归档只检查该目录下直接存放的运行。`by-name` 的相对链接可用于查找原件。显式写入其他目录的结果由对应任务管理。

| 运行类型 | 默认在线保留期 | 查找入口 |
|---|---|---|
| `dev` 开发自测 | 7 天 | `output/by-name/dev/` |
| `smoke` 冒烟 | 30 天 | `output/by-name/smoke/` |
| `integration` 日常集成 | 90 天 | `output/by-name/integration/` |
| `fault` 故障专项 | 180 天 | `output/by-name/fault/` |

正式验收归入 `integration`。在执行命令中增加 `--keep-report` 或在配置中设置 `run.keep_report: true` 可让任意类型的报告长期保留。归档工具先检查保留标记，再应用上表的期限。只在名称中加入 `acceptance` 不会改变保留期。[标记与检索](reporting.md#版本验收与长期保留)

保留期按 `manifest.json` 的 `run_type` 和完成时间计算。工具会交叉核对 `report.json`、`manifest.json`、`summary.json` 的运行身份、类型、完成时间及结果。只有单次执行完成、全部任务通过、环境就绪、超过保留期才进入候选。日常模式跳过失败、未定稿、隔离、复测、多批次执行、旧格式及信息不全的记录。迁移补录的验收记录长期保留。环境锁、日报、名称索引和隐藏目录不参与日常清理。

## 归档内容和验收核对

每批保存在 `output/.archive/retention-YYYYMMDD-HHMMSS/`。日期和时间使用北京时间。归档包没有自动删除期限。

| 文件 | 用途 |
|---|---|
| `index.html` | 从原路径进入报告，查找用例状态和保留完整现场的运行 |
| `historical-results.tar.gz` | 所有入选目录及其文件，包括完整事件、运行日志、脚本及当次存在的配置 |
| `manifest.json` | 批次范围、原始相对路径、文件大小、SHA-256 及是否保留展开副本 |
| `evidence/` | 直接读取原始报告、已有的配置快照、命令、摘要、诊断、JUnit、资源记录和缓存会话。历史隔离运行在此保留完整目录 |
| `ledger-before.json`、`ledger-after.json`、`ledger-check.json` | 40 集群验收台账及核对摘要 |
| `SHA256SUMS` | 压缩包、清单、归档页面和验收文件的校验值 |

压缩后工具逐个核对成员、源文件及摘要，再把所选目录移至归档批次。验收台账能扫描隐藏目录下的 `report.json`。比对时仅排除台账生成时间，把本批迁移的报告路径映射回原路径，并对证据排序。用例状态、证据条目、版本和契约摘要均须一致。包含物理路径的 `report_set_sha256` 会因迁移变化。当前首页跳过隐藏目录，单独链接已发布批次，活动统计不重复计数。

压缩、台账或首页核对失败时，在清理前回滚目录。若原路径已被新任务占用，工具会停止并保留冲突现场。强制中断后应先检查归档目录和 `evidence/`，无 `SHA256SUMS` 的批次不可视为已完成。清理仅移除已校验并收入压缩包的大日志等展开副本，以及明确指向已移走运行的名称链接。归档保存在同一块磁盘，重要验收材料还应按项目要求备份到独立存储。历史包可能含有敏感环境信息，请限制读取权限。

## 校验与恢复

以下示例针对首批旧报告。将 `dest` 设为仓库外尚不存在的目录，以免旧报告再次进入验收扫描。

```bash
batch=output/.archive/legacy-20261214
python3 tools/archive_reports.py --verify "$batch"
dest=$(mktemp -d)/results
python3 tools/archive_reports.py --verify "$batch" --restore-to "$dest"
```

校验会读取整个压缩包、检查所有成员的 SHA-256，并验证保留的展开证据。恢复后按原来相对 `output/` 的路径查找日志。工具采用私有权限恢复，保留文件内容和文件修改时间。报告内部原有绝对路径不会改写，可通过原目录和实例 ID 对照定位。`--lookup` 默认不扫描历史归档。复测仍需原始配置、匹配的 Runner 和有效的授权，旧报告缺失的信息无法补录。

## 原有记录迁入统一目录

`output/.archive/layout-20261214/` 保存本次目录迁移的 `migration.json`、验收核对结果及 `previous-layout.tar.gz`。压缩包包含旧的 `40-step-acceptance/`、`execution-verification/` 及此次调整前的正式 Suite 和 Run 配置。原始验收报告及开发自测记录已进入 `runs/`，配套计划、日志与旧版索引在迁移目录中留存。该目录可用 `sha256sum -c SHA256SUMS` 核对。日常归档工具的 `--verify` 用于 `legacy-YYYYMMDD` 和 `retention-YYYYMMDD-HHMMSS` 批次。

原验收记录的名称链接已迁至 `output/by-name/integration/`。`output/.archive/run-types-20261214/` 保存变更前的 10 份运行清单、迁移校验结果及 SHA-256 清单。旧路径和旧类型仍可用于核对历史。

## 迁移旧格式

仅在迁移已人工核对的老目录时使用 `--legacy-list`。文件为 JSON 字符串数组，按 `output/` 下的一级目录名逐一列出。此模式会归档其中的旧失败报告、无报告的辅助目录和日志，绕过日常保留期。工具拒绝路径穿越、受保护目录、包含新版运行清单的目录以及符号链接。使用同一份清单先预览，再显式执行。

```bash
python3 tools/archive_reports.py --legacy-list /path/to/reviewed-directories.json
python3 tools/archive_reports.py --legacy-list /path/to/reviewed-directories.json --apply
```

首批 `legacy-20261214` 的详细范围保存在批次 `manifest.json` 的 `paths` 中。旧目录名可能被后续任务重新使用，日常维护不要重复运行旧清单。
