# 16 集群跨节点覆盖写验证

日期：2026-09-23。

## 配对与预检

控制端从 YAML 读取 `clients.writer.host` 和 `clients.reader.host`，通过 SSH 在对应节点运行相同版本的 helper。报告中记录每个角色的 host 和挂载身份。

最初的跨节点配置指定节点 16 写、节点 17 读。真实 `plan` 返回 `BLOCKED`：节点 16 挂载 `DingoFS:dingofs-main-auto`，节点 17 挂载 `DingoFS:dingofs-stability-main16-3clients-4291`，不是同一文件系统；此预检未写测试数据。按用户要求，[16-tikv-cross-node.yaml](../configs/.legacy/16-tikv-cross-node.yaml) 现已改为节点 17 写、18 读。

节点 17 的 `/home/sunjj/dingofs-tikv` 为 writer，节点 18 的同名路径为 reader。两端挂载 `DingoFS:dingofs-stability-main16-3clients-4291`，YAML 显式要求该挂载来源和根目录 `/`；当时 `plan` 返回 `READY`。早期控制端及 16、17、18 节点 helper SHA-256 均为 `a9d6b0bc903f2615ec56c9ddbb70d1dc0c4906bf911f339210cde2341b67a2fd`，协议版本为 2。后续协议 3 验收见文末。

## 真实执行

设置专用子目录前的 YAML 实测报告：`/tmp/dingofs-test-17-18-results/42304974c66b69baa32d31b00e2f0946/report.json`（控制端本机）。命令未传 `--timeout`，报告确认使用 YAML 中的 `60s` 总超时和 `DingoFS:dingofs-stability-main16-3clients-4291 /` 挂载期望。`data.overwrite_visibility` 为 `PASS`：第 1 版在 `14.659538ms` 收敛，覆盖写第 2 版在 `124.517146ms` 收敛，删除在 `832.879159ms` 收敛，均低于各自的 10 秒上限。两次写入均返回 65536 字节，reader 两次最终内容检查均通过；组状态为 `Closed`，没有清理错误。两端挂载设备分别为 `0:67` 和 `0:78`。

## 专用子目录的 20 轮回归

在节点 17 的挂载根下建立 `dingofs-test-qa`（`0755`）；节点 18 看到相同 inode，且具有读取与进入目录的权限。[跨节点 YAML](../configs/.legacy/16-tikv-cross-node.yaml) 已设置 `test_subdir: dingofs-test-qa`，`plan` 返回 `READY`。随后串行执行 20 轮 `./bin/dingofs-test-runner run --config configs/local/16-tikv-cross-node.yaml`，未额外指定命令行超时。

20 份报告全部为 `PASS`，均记录 `timeout=1m0s`、预期挂载来源和 `test_subdir=dingofs-test-qa`；组状态均为 `Closed`，没有错误或清理错误。按各轮的实际收敛时间汇总如下（单位：毫秒；P95 使用最近秩法）：

| 操作 | 中位数 | P95 | 最大值 |
| --- | ---: | ---: | ---: |
| 第 1 版写入 | 12.969 | 14.879 | 18.035 |
| 覆盖写第 2 版 | 123.949 | 126.908 | 128.804 |
| 删除 | 830.528 | 834.540 | 835.786 |

[20 轮汇总 JSON](16-tikv-cross-node-20-round-summary.json)包含每轮报告路径与收敛时间。两个节点均能看到专用目录下的测试命名空间；运行后保留 20 个空 run 目录，没有实例目录残留。此样本证明这些顺序操作在本次环境和负载下于 10 秒内收敛，不构成所有负载下的时延上限证明。

前一版 10 秒收敛规则的报告：`/tmp/dingofs-test-17-18-results/e70257e83b0a9ff1e7908e77f5843a6f/report.json`，同样为 `PASS`，三段收敛时长分别为 `14.238933ms`、`122.037468ms`、`831.121086ms`。

早期立即可见性版本的报告：`/tmp/dingofs-test-17-18-results/595772a7d63f7a79670dae957633f329/report.json`。writer 两次写入均返回 65536 字节；第 2 版首次读取返回完整第 1 版，因此旧判定为 `FAIL`，删除阶段未执行。该历史结果表明首次读取可能滞后，不能据此判断是否满足现行 10 秒上限。失败文件按框架规则保留以供排查。

首次试运行发生 `ERROR`，因为节点 17 与 18 的 `sunjj` UID 分别为 1005 和 1004，旧私有目录权限 `0700` 阻止 reader。跨节点用例已改用独立的 `.dingofs-test-cross-host` 命名空间，目录 `0755`、生成文件 `0644`；随后真实运行到达内容比较阶段。一次 `0711` 中间方案仍被 Go `os.OpenRoot` 拒绝，因此没有沿用。

早期 `FAIL` 只证明当次首次读取未立即看到新版；它不定位 DingoFS 内部延迟发生的具体层。当前 `PASS` 证明此次 17→18 顺序操作在各自 10 秒窗口内收敛，不保证每次首次读取都能看到新版，也不证明所有负载下的延迟上限。

## 协议 3 与可配置环境验收

2026-09-23 将 writer、reader 各自的 helper 路径、SSH 端口与连接超时，以及跨主机测试目录权限放入 [YAML](../configs/.legacy/16-tikv-cross-node.yaml)。控制端和节点 17、18 的 helper SHA-256 均为 `258c44cb9a345eb42a5bc1ede37d7f32f3e0baeb2ac92a607bfa8bd556074d67`，协议版本为 3。17、18 节点使用独立的 `dingofs-test-v3` 文件，旧 helper 未覆盖。

新 YAML 的 `plan` 为 `READY`。一轮真实运行 [JSON 报告](16-tikv-cross-node-configurable-env-report.json) 位于控制端 `/tmp/dingofs-test-17-18-results/155e32627f29d0cb14ef0a0f67579a94/report.json`，`data.overwrite_visibility` 为 `PASS`，三段收敛分别为 `15.122255ms`、`120.013647ms`、`626.416244ms`，均低于 10 秒。报告记录两端各自的 helper 路径、SSH `22/8s`、测试权限 `0755/0644`；组状态 `Closed`，无清理错误。两端旧挂载仍在，用例实例目录已删除，空 run 目录按框架设计保留。该样本验证了默认权限配置的真实跨节点路径；非默认权限 `0750/0640` 已通过端到端 fixture 测试，尚未在不同 UID 的真实节点上验证。

## 协议 4 与实际主机身份

复核发现两个 SSH 别名可能指向同一主机，原先按 YAML `host` 字符串判断跨节点会跳过同机独立挂载检查。协议 4 helper 在挂载身份中返回内核启动标识，`plan` 据此判定是否同机；同机别名与显式 `cross_host_permissions` 的冲突由 fixture `plan` 测试验证会被阻断。另修正了远端单 `primary` 用例执行位置、非默认权限下残留命名空间路径，以及共享目录组可写权限的校验。

控制端与节点 17、18 的协议 4 helper SHA-256 均为 `8a539cc33eaa8cdf30e84f656a574abc36fbd587386ca6ece9cee230d00ee91e`，远端使用独立 `dingofs-test-v4` 文件。当时 [YAML](../configs/.legacy/16-tikv-cross-node.yaml) 的 `plan` 为 `READY`。真实运行 [JSON 报告](16-tikv-cross-node-host-identity-report.json) 位于控制端 `/tmp/dingofs-test-17-18-results/bafe0beb374cc8263f827777e583c56a/report.json`：`PASS`，三段收敛分别为 `14.047938ms`、`121.333407ms`、`834.072322ms`，均低于 10 秒。报告记录两个不同的 `host_id`、各自的 helper 与 SSH 参数、权限 `0755/0644`；组 `Closed`，无清理错误。两端测试实例目录已删除，原有挂载未改变。

## 协议 5 与跨连接身份核对

复查发现 `run` 的预检查、客户端准备和用例执行各自建立 SSH 连接；若 SSH 别名在连接之间改指，原实现可能误报跨节点覆盖。协议 5 在准备阶段对比预检查的完整主机与挂载身份，并在每个用例 helper 握手时再次核对完整准备身份。不一致时拒绝创建用例命名空间。

控制端、节点 17 和 18 的协议 5 helper SHA-256 均为 `8aab2002ad625322edada93ebfd9f8054f88b839407538041f67264740c27c1e`，远端使用独立的 `dingofs-test-v5` 文件。当前 [YAML](../configs/.legacy/16-tikv-cross-node.yaml) 的 `plan` 为 `READY`。真实运行的 [JSON 报告](16-tikv-cross-node-prepared-identity-report.json) 位于控制端 `/tmp/dingofs-test-17-18-results/12a6fbd355b94aa7cde78a7d6c7415cc/report.json`：`data.overwrite_visibility` 为 `PASS`，三段收敛分别为 `15.367133ms`、`123.67057ms`、`836.325126ms`，均低于 10 秒。报告记录节点 17 与 18 不同的 `host_id`，组 `Closed`，无执行或清理错误。身份改指的拒绝路径由单元测试验证，本轮真实运行验证正常跨节点路径。
