# POSIX 外部工具

使用 Go 主程序的 `posix` 子命令运行外部工具。支持 fsx 和 fsstress 的 smoke、nightly，以及 xfstests 的冒烟、回归、候选验证和问题复测。命令独立于日常回归，每次执行生成框架通用报告和原始日志。

## 执行方式

在工程根目录编译并查看执行计划。plan 和 run --dry-run 只读本地配置，不访问集群。

```bash
go build -o bin/dingofs-test-runner ./cmd/dingofs-test-runner
bin/dingofs-test-runner posix plan
bin/dingofs-test-runner posix run --profile nightly --dry-run
```

实机运行需要将二进制和 configs/posix 放在 10.220.32.16 上，在包含 configs 的目录使用 dingofs 账号执行。也可以使用 --config-dir 指向配置目录。环境中需具备非交互 sudo、GNU timeout、findmnt、fuser 和原项目安装的工具。配置不含 SSH 凭据。预检不会安装或更新程序。

```bash
runner=bin/dingofs-test-runner
"$runner" posix precheck --environment 16-bj-minio --tool xfstests
"$runner" posix run --environment 16-bj-minio --tool xfstests
"$runner" posix run --environment 16-bj-minio --tool xfstests --case generic/028
"$runner" posix run --environment 16-bj-minio --tool fsx
"$runner" posix run --environment 16-minio --tool fsstress
"$runner" posix run --environment 16-bj-minio --tool fsx --profile nightly --seed 101
```

| 环境 | 挂载名称后缀 | 说明 |
| --- | --- | --- |
| 16 | 无 | 默认，原 env_16_posix。先确认对象存储可用及 xfscratch 已挂载 |
| 16-minio | -minio | 同集群 MinIO 专用文件系统 |
| 16-bj-minio | -bj-minio | 同集群北京 MinIO 专用文件系统 |

挂载根目录为 /home/dingofs/posix-mounts。依次对应 fs1 的 xftest、fs2 的 xfscratch、fs3 的 fsstress-test 和 fs4 的 fsx-test。环境由调用者选定，执行失败不会自动换环境。所有初始挂载必须已准备好。首次迁移验证期间，默认环境的 xfscratch 启动卡在 RADOS 初始化，另外两个压力测试客户端出现对象上传超时。排障完成前建议使用上面的分工具命令。

## 运行和清理边界

- 默认 all + smoke 顺序执行 fsx 两个 seed、fsstress 一个 seed、xfstests 五项。all + nightly 执行 fsx 十个固定 seed 和一个随机 seed、fsstress 三个固定 seed。随机 seed 以本次结果为准。--seed 指定一个正整数。原始时间预算和参数见 [suite_versions.yaml](../configs/posix/suite_versions.yaml)。
- 工具运行前检查主机、程序 SHA256 或 Git 提交、挂载源、文件系统类型和占用。xfstests 还检查 helper、MDS、工作树、资格、标签与源码排除项。共保留 269 项历史清单，按 profile 和资格过滤。
- Go 实例对同环境同工具加互斥锁。xfstests 共用工作树，跨环境互斥。旧 Python 和人工任务不持有此锁，运行时须独占对应资源。
- fsx 和 fsstress 每个 seed 新建独立工作目录。保留历史目录，只清理本轮目录。fsstress 按单轮、总时限和连续无进展次数控制清理。fsx 到达设置时长并正常响应 TERM 可通过，强杀、校验失败或异常退出不通过。
- xfstests 有权卸载、重挂和清空专用 TEST、SCRATCH。运行前两者应为空，忽略根目录 .stats。结束后恢复被该用例卸载的挂载，校验身份、占用并清理，再次确认无残留。工具适配文件位于 [tools/xfstests](../tools/xfstests)，仅供部署核对，不自动写入系统目录。
- 若进程组仍存在或清理失败，停止后续任务，保留现场。D 状态的进程可能在收到 SIGKILL 后继续等待内核 I/O。先检查对应客户端日志及存储连通性，确认进程退出、挂载身份和工作目录归属后再回收。

## 结果

每次通过预检的 run 打印 /mnt/disk3/dingofs/posix-results/go-posix-* 目录。config.json 保存本次配置，results.json 按子项记录实际命令参数、版本、耗时、结果、清理状态与重放参数。将 Replay 接在主程序名之后使用。子目录包含 console.log、客户端 INFO 日志尾部（读取失败记录在 Logs）、fsx 数据校验文件、fsstress 输出或 xfstests 的 host-options.conf 和原始结果。错误码 2 表示参数或配置错误，1 表示预检、执行、判定或回收失败，0 表示成功。


## xfstests 回归与资格验证

以下命令在 16 节点的工程根目录执行。例子使用 Bash 数组复用参数。

```bash
xf=(bin/dingofs-test-runner posix)
target=(--environment 16-bj-minio --tool xfstests)
"${xf[@]}" plan "${target[@]}" --profile regression
"${xf[@]}" precheck "${target[@]}" --profile regression
"${xf[@]}" run "${target[@]}" --profile regression
"${xf[@]}" run "${target[@]}" --profile regression --case generic/028,generic/029
"${xf[@]}" run "${target[@]}" --profile probe --case generic/471
```

| Profile | 来源及行为 |
| --- | --- |
| smoke | 5 项已准入用例 |
| regression | 按原清单顺序选择 148 项 qualified，可指定子集 |
| probe | 使用 --case 从 candidate 中显式选择，单轮执行。拒绝 unsupported 和源码排除项 |
| qualification | 指定候选 ID 和 --probe-results，按清单要求执行 3 轮，分别保存每轮结果 |
| known_issues | 5 项已知问题，保留真实失败和跳过 |
| slow_recheck | 独立复测 generic/736 |

共享节点默认隔离 generic/086、generic/391、generic/460。前两项会清空全机页缓存，后一项会修改脏页比例。计划中的 BlockedReason 标识原因。执行保留全部 148 条记录，3 项显示 BLOCKED，无工具调用。即使其余 145 项通过，完整回归仍返回非零。仅在获准执行全机变更的独占环境使用 --allow-host-vm-changes。当前 16 共享节点保持隔离。

资格验证需使用同一环境、同一工具提交、相同用例的独立 probe 结果。probe 必须实际通过且清理成功。旧资格历史不能代替本次证据。以下示例使用本次 16-bj-minio 验证的 probe 文件。

```bash
"${xf[@]}" run "${target[@]}" --profile qualification --case generic/471 \
  --probe-results /mnt/disk3/dingofs/posix-results/go-posix-1540507246/results.json
```

通过三轮并成功回收后，qualification.txt 显示 awaiting manual review。按用例核对每轮日志、版本、TEST 与 SCRATCH 的切换和清理记录，人工审核后才修改 [准入清单](../configs/posix/xfstests_allowlist.yaml) 中的资格和 regression 成员。程序不会自行改写清单。

## 文件系统池

[16 环境配置](../configs/posix/env_16_posix.yaml) 指定专用备用成员。fs5 对应 xftest-spare-01，fs6 和 fs7 对应 xfscratch-spare-01、xfscratch-spare-02。环境后缀同时应用于主备。压力工具挂载不能入池。

每项执行前优先复检当前成员，依次检查候补。挂载缺失、身份异常、占用、已有残留或探测不确定时隔离该成员，保持原有数据。只对本轮用例开始前已验证为空的专用挂载执行回收。清理明确结束且仍有残留时，由一个后台工作线程重试，默认最多 3 次。遇到超时或占用时停止自动回收。只有清理成功并复检空闲且为空才能重新分配。无可用成员且有同角色清理任务时最多等待 900 秒，无恢复机会则提前结束。后续切换成功保留原有回收失败结论。

## 报告与证据

- 执行期间查看 results.json 的状态、实际挂载及轮次，pool.json 记录成员状态与事件。每项的 host-options.conf 固定其实际设备。未执行项保留 NOT_RUN 或 BLOCKED。
- 执行结束后查看 report.html，或使用 report.md、report.json、summary.json、junit.xml。资格验证按用例聚合，轮次在实例和步骤中分别保留。
- 使用下列命令从完整归档在新目录重建报告。归档应包含 config.json、results.json、pool.json 和 report.json。重建过程不访问集群。早期版本若缺少工具起止时间，报告会标注由池事件确定的挂载占用时间。

```bash
bin/dingofs-test-runner posix report --from "$run_dir" --output "$new_dir"
```
