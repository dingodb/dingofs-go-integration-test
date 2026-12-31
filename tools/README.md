# 工具索引

[项目首页](../README.md) · [配置指南](../configs/README.md) · [文档中心](../docs/README.md)

在仓库根目录运行。下表按操作影响分类，列出常用入口。涉及当前内置用例时先[重建 Runner](../README.md#构建与查看用例)。Python 脚本使用 Python 3，部分脚本还需 PyYAML。调用 Go 的检查需要 Go 1.24 或更高版本。

## 本地校验

| 入口 | 输入与检查结果 | 写入行为 |
|---|---|---|
| [check_readme.py](check_readme.py) | 检查 README 的相对链接、章节锚点、命令中的配置路径和目录树标记 | 只读，不执行文档中的命令 |
| [check_dev_modules.py](check_dev_modules.py) | 对照模块、拓扑、Runner 选测结果和导航索引 | 默认校验，`--write` 更新生成文件及首页目录树 |
| [check_regression_quality.py](check_regression_quality.py) | 运行本地测试，核对断言、资源授权、全量和发布计划 | 默认临时构建并比对。更新审计表需单独指定写入选项 |
| [check_cache_coverage.py](check_cache_coverage.py) | 从源 Suite 和基线计划计算缓存缺口，`--details` 查看逐项差异 | `--write` 导出矩阵 |
| [review_test_matrix.py](review_test_matrix.py) | 将场景设计、绑定关系与离线计划对照 | `--write` 更新映射与派生清单，见[矩阵维护](../docs/scenario-design/test-matrix-template.md) |
| [sync_fault_cases.py](sync_fault_cases.py) | 指定 `--legacy` 和 `--chaos-tool` 两个本地源码目录，核对故障定义 | `--write` 更新定义及[派生套件](../configs/specials/README.md#维护方式) |

文档检查需要 PyYAML，检查当前工作区中 Git 跟踪及未忽略的新增文件。历史评审只检查链接，保留旧版命令。跨仓库源码、在线地址、变量形式的动态参数和实际执行结果需另行核对。

修改文档、模块或测试范围后，按需执行以下检查。最后一条包含 Go 和 Python 测试，耗时较长。

```bash
python3 tools/check_readme.py
python3 tools/test_check_readme.py
python3 tools/check_dev_modules.py
go run -buildvcs=false ./cmd/dingofs-test-runner-suite-doc --check
python3 tools/check_regression_quality.py
```

[case_matrix.py](case_matrix.py)、[functional_coverage.py](functional_coverage.py) 和 [module_catalog.py](module_catalog.py) 提供检查脚本调用的函数。优先从上表对应入口运行。若索引过期，先核对输入差异和 Runner 版本，再按生成文件头的说明更新并检查变更。

## 已有结果分析与归档

| 入口 | 输入与输出 | 影响 |
|---|---|---|
| [analyze_run_progress.py](analyze_run_progress.py) | 传入单次运行目录，核对已落盘结果与未结束实例 | 本地诊断，最终结论以报告和审计为准 |
| [archive_reports.py](archive_reports.py) | 读取报告历史并列出待归档记录 | 默认预览，`--apply` 移动记录并刷新首页。先看[校验与恢复](../docs/report-archiving.md) |
| [send_report_daily.py](send_report_daily.py) | 按报告数据生成日报，详见[离线导出和通知](../docs/reporting.md#离线导出和通知) | 涉及外部通知，先核对发送设置及收件范围 |

## 调度与环境操作

| 入口 | 预览或准备 | 实际影响与限制 |
|---|---|---|
| [ordinary40.py](ordinary40.py) | `--optimized` 在私有副本中规划 40 环境的普通回归 | `--execute` 启动实际任务。排除故障、管理变更和磁盘夹具，不能据此判定正式全量通过 |
| [client_matrix/](client_matrix/README.md) | `run.py` 默认列出计划 | `--run-40-dingofs` 通过 SSH 操作独立客户端。该工具不取得常规环境锁，压力场景涉及特权操作 |
| [env79_campaign.py](env79_campaign.py) | `--since` 指定时间起点，默认刷新本地报告 | `--execute` 在专用环境逐项执行故障流程。按[故障指南](../docs/fault-testing.md)核实授权、排除项和恢复记录 |
| [prepare_mds.py](prepare_mds.py) | 根据部署、工具和镜像生成服务端清单 | 探测访问远端，升级会改变服务。严格按[服务端准备指南](../docs/server-preparation.md)核验目标和恢复方式 |

选择日常测试范围请优先查 [Run](../configs/runs/README.md)。独立脚本的计划、锁、报告或权限可能与普通 Runner 不同。
