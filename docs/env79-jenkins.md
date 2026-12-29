# Jenkins env79 版本与恢复

适用于 `dingofs-cicd/05-fault-test` 的 `TARGET=env79`。40-dingofs 仍走原来的单例流水线。

## 发起构建

* 新建 PLAN、PRECHECK、RUN 时，执行节点读取远端 Go 框架 main，检出本次解析的完整提交。SOURCE_REVISION 留空即可跟随 main。复现某次 PLAN 时可以填该次归档的完整 Go SHA，必须属于 main 历史且支持依赖锁。不同构建之间 main 可能变化。
* [configs/dependencies.yaml](../configs/dependencies.yaml) 是 Chaos Tool 版本的唯一来源，编译时嵌入 Runner。工具必须属于 v5.2 历史。MATCH 表示分支头与锁定提交相同。UPDATE_PENDING 表示分支已前移，本次仍执行锁定提交。升级需经验证后在框架仓库提交锁文件变更。拉取失败、非快进改写、依赖缺失或校验失败均停止。
* 执行节点必须能以非交互 SSH 读取两个仓库，预先核验主机公钥。使用节点的 Go 和 Miniforge Python，逐构建复制锁定的 Python 包。不要在运行期间替换节点的解释器、标准库、系统动态库或 SSH 配置。
* 查看 Console 的 SOURCE VERSION CHECK 及归档 evidence/source-versions.json、selection.json。实际 RUN 通过预检、双端基线后还会写 approved.json。版本记录含提交、锁文件、Runner、环境配置、源码树、Python 环境和启动脚本摘要。仅归档报告，不归档原始运行目录。
* 更新发布用的启动脚本或 Groovy 模板时，在执行节点从已审核提交执行 `python3 -B tools/jenkins/install_env79.py`，将标准输出作为 jobs.py 同目录的 env79.groovy，保留原 fault.groovy。核对参数和脚本后更新任务，用 PLAN 验证。普通框架和依赖更新无需改 Jenkins。

## 暂停和续跑

构建目录为执行节点上的 `/mnt/disk1/sunx-ai/.env79-ci/builds/build-<编号>`。go、chaos、python、launcher.py、versions.json 随原构建保留。不要对执行目录做 git pull、clean 或覆盖安装。Jenkins 构建保留策略不清理这些目录。人工回收前核实无活动进程、未决故障、未结束批次或依赖此目录的续跑，并保留必要证据。

* Go 状态使用原工程 .runtime/fault/cluster_10_220_70_79，工具 var 链接原 Chaos Tool 的 var。原工程 output/fault/.env79-campaign.lock 和工具的集群锁继续生效。暂停用原工程 output/fault/env79.stop，或当前构建的 go/evidence/STOP、Jenkins 工作区 build-<编号>/evidence/STOP。等待当前用例结束。
* RESUME_FROM 填首轮至最近一轮 RUN 的完整构建号链，按顺序逗号分隔，不含 PLAN。SOURCE_REVISION 必须留空。先 PLAN 核对剩余项，确认环境已恢复再手动 RUN，并重新确认高风险授权。续跑从原构建离线复制版本及二进制，校验有效计划和批次账本，按原顺序选择尚未派发的已批准项。已派发项含启动时中断的项，不自动重试。缺失账本的历史批次不能直接续跑。
* 原始日志在 go/output/fault/用例ID/运行编号/fault.json。共享 pending 存在时新 RUN 与 PRECHECK 暂停。不得通过删除 pending、租约或锁跳过恢复。

## 恢复中断的故障

在原执行节点核对 pending 指向的绝对目录、用例、OwnerRunID 和现场，确认原进程已退出。用原构建的本地脚本执行，恢复不需要拉取 Git 或重新编译，仍需要能连接目标节点。高风险场景经确认后另加 `--allow-high-risk`。

```bash
set -eu
build="/mnt/disk1/sunx-ai/.env79-ci/builds/build-${BUILD_NUMBER:?}"
cd "$build"
/home/dingofs/miniforge3/bin/python3 -IB launcher.py verify --build "$BUILD_NUMBER"
/home/dingofs/miniforge3/bin/python3 -IB launcher.py recover --build "$BUILD_NUMBER" \
  --case "${CASE_ID:?}" --run-id "${OWNER_RUN_ID:?}" --allow-external-fault
```

恢复沿用 Runner 的归属、计划、资源释放和清理检查。校验失败或仍有未决状态时保留现场，禁止继续派发。迁移前的构建使用原工作目录、原 Runner、原工具提交及原配置恢复，保留历史绝对路径。
