# 2026-12-22 缓存矩阵实跑复核

**cluster40 的独立缓存矩阵有 96 个场景通过、5 个失败。** 失败集中在同一条用例 [meta.directory_tree_rename_visibility](../internal/cases/definitions/metadata/directory_tree_rename_visibility.yaml)，涉及五种双端配置。PR 与日常补测的选测范围没有这五项，单看两份绿色报告会漏掉该问题。

[逐项结果 CSV](generated/cache-validation-20261222.csv)记录每次执行的 RunID、Case、Profile、场景 ID、状态、实际执行步骤数、已记录检查数、耗时和校验字节数。比对[计划覆盖表](generated/cache-coverage.md)时按场景 ID 关联，重复执行保留多行。通过次数不能累加为不同场景数。

## 实际执行

| 入口 | 通过 / 执行 | 耗时 | 批次 | 就绪 / 释放挂载 | RunID |
|---|---:|---:|---:|---:|---|
| [cache/pr](../configs/runs/cache/pr.yaml) | 2 / 2 | 1 分 29 秒 | 1 | 2 / 2 | `1ec960f7eae59d4b4c3e02838f5034b4` |
| [cache/daily](../configs/runs/cache/daily.yaml) | 36 / 36 | 19 分 40 秒 | 5 | 10 / 10 | `5278c49b5162e6f5824a412653e83364` |
| [cache/all](../configs/runs/cache/all.yaml) | 96 / 101 | 1 小时 6 分 | 12 | 29 / 29 | `617bec47ad10184abcf40eec1e647efe` |
| 仅复测失败项 | 0 / 5 | 2 分 54 秒 | 5 | 10 / 10 | `991012a83e95245486abdec15e1feaed` |

PR 和日常仅执行补测。对应的 smoke、regular 基线和正式 full、release 仅核对离线计划，未在本次实跑。完整矩阵独立执行 20 个用例的 101 种组合，包含上面两档的场景。没有跳过或自动重试。初次完整运行的 101 项均有结果，5 项失败使报告的 `suite_complete` 为 false，退出码为 1。保留原判定和 10 秒观察时点。

## 目录树改名为什么失败

写端创建 `old-tree` 及子目录，写入 4、8、12 KiB 三个文件。读端先观察旧目录树。写端改名为 `new-tree`，成功返回后开始计时。五次首轮检查均在第 10.0003 至 10.0009 秒开始。

- 读端列出父目录时只见 `new-tree`，从新路径读到三个文件共 24576 字节，内容摘要与原数据一致。
- 读端用旧路径查询 3 个目录和 3 个文件仍然成功。三个旧文件路径仍可读，三个旧目录仍能列出内容。每次观察都记录了 12 处不符合预期的结果，期望为 `ENOENT`。
- 失败发生在第 4 步 `verify-rename`。用例内后两步 `cleanup` 和 `verify-cleanup` 未执行。Runner 的客户端卸载和端口释放属于独立的环境回收阶段，不能据此推断用例已经验证了目录删除。

从原始报告使用 `--failed-from` 选出 5 项。场景 ID 与原失败集合完全相同，换用独立会话和全新客户端后 **5 项全部再次失败**，均在同一步出现相同的 12 处差异。此次复测没有延长等待时间，也没有清空共享远程缓存。

| 配置 | 首轮开始检查的时间 | 复测开始检查的时间 | 两轮结果 |
|---|---:|---:|---|
| `dual.no-cache.stage-on` | 10.000897 秒 | 10.000194 秒 | 旧路径可读 |
| `dual.local-read.stage-off` | 10.000608 秒 | 10.000320 秒 | 旧路径可读 |
| `dual.local-writeback.all-suffixes` | 10.000864 秒 | 10.000441 秒 | 旧路径可读 |
| `dual.shared-remote.fill-on-write` | 10.000830 秒 | 10.000008 秒 | 旧路径可读 |
| `dual.layered-cache` | 10.000318 秒 | 10.000228 秒 | 旧路径可读 |

可以在原报告的 `Cases[].observations` 中查找 `phase=rename`，核对 `round_started_elapsed`、`directory_entries` 和 `path_mismatches`。用例步骤及实际调用见 `step_executions` 和对应的读端事件文件。

同类现象在 [12 月 16 日的复核](assessment-2026-12-16/README.md)和[12 月 21 日的复核](assessment-2026-12-21/report-ux/README.md)中也有记录。无数据读缓存的配置仍有内核与元数据缓存。仅凭这一轮无法判定具体失效位置。后续可以保留已读过旧树的读端，增加独立冷读端，在同一边界分别采集旧路径的 stat、open 和 readdir 结果，再分别对照 FUSE 目录项和 VFS 目录项缓存开关。

## 计划、配置与隔离核对

- PR、日常、完整矩阵使用 `--strict-coverage`。逐项核对离线计划、在线 READY 计划和报告中的场景 ID、角色预设、执行组。复测仅选原始报告中的失败场景。控制机上的证据目录为 `results/cache-matrix-20261222-124740/`，原始报告位于 `output/runs/<RunID>/`。
- 客户端版本为 `main-1c98d6ee1`，MDS 为 `main-1c98d6e`。使用现有文件系统和借用的三成员 shared 组。每次使用远程组都核对了 READY 状态与预期成员集合。各角色绑定独立主机，挂载、客户端日志和本地缓存目录按运行、会话和角色隔离。共享缓存没有主动清空。检查结果说明读写行为符合用例时的配置，不能充当缓存命中的证据。
- 对照报告中的生效预设、基础模板和生成的客户端配置，核对本地缓存、stage、远程组、写回、后缀和填充参数。本地只读配置从模板继承 `fill_group_cache=true`，远程组为空。写回全后缀为显式空字符串，默认后缀没有覆盖该字段。两种设置分开统计。
- 五个双端配置都完成了 `data.disjoint_pwrite`。seed 为 1，先验证全文件，再按 5、4、6、1、0、2、7 的块号顺序读回，八块各读一次。五个三端 `data.fdatasync_replace` 全部通过。
- PR 和日常实跑后修复了 `data.disjoint_pwrite` 在整文件摘要错误时的偏移诊断。它不在这两档补测任务中。完整矩阵与失败复测使用修正后的同一二进制。运行前还比对了两版完整在线计划的全部任务。

四份报告合计 51 个挂载全部释放。环境锁恢复空闲。结束后在三台主机按运行和会话 ID 复核，没有发现属于这些运行的残留客户端、挂载或端口租约。复核也包括早期探跑和中断会话。

## 复现与记录范围

以下示例使用控制机保留的环境副本、原二进制和原报告，仅预览复测任务。原环境、脚本输入或二进制变更可能使复测校验拒绝执行。

```bash
dir=results/cache-matrix-20261222-124740
id=617bec47ad10184abcf40eec1e647efe
"$dir/runner-all2" plan --dry-run --run-file configs/runs/cache/all.yaml \
  --environment "$dir/40-dingofs-DingoStore.yaml" --failed-from "output/runs/$id/report.json"
./devtest report "$id"
```

本轮使用 40 环境清单的本地副本，指定当前账号可访问的 `/home/dingofs/bin/dingo`，没有升级或部署服务。首次 PR 探跑沿用原有自动保留策略，Runner 在 40、41 两台机器分别报告清理 608、358 项，变更过的历史产物被保留并提示。上表各轮使用关闭自动清理的副本。

首次日常运行 `84c95372485511f258d2486948cc33fe` 在已记录 17 项后控制进程中断。复核两个 stage 目录无待上传文件后，按原会话核验客户端归属，普通卸载残留读端，确认进程、挂载、端口和租约释放，再按原 RunID 恢复环境锁。上表仅统计完整重跑。首次 PR 探跑和中断任务均不计入 CSV。

离线验证通过 Go 全包测试、go vet、135 个 Python 测试、回归质量检查、套件与模块索引检查、快照对照及浏览器筛选检查。正式 smoke、regular 的计划项以及 full、release 的矩阵摘要与扩展前一致。未改 CI 触发规则和发布门槛。
