# 40 集群追加写入可见性验收（2026-10-10）

`data.append_visibility` 在 40 集群的默认组和关闭读端元数据缓存组首轮均 PASS；两组各独立重复一次，也均 PASS。四个用例结果都包含 15 项通过的检查，完整内容累计核对 229,376 字节。

## 场景与环境

[用例 YAML](../internal/cases/definitions/data/append_visibility.yaml)展示 baseline、append、cleanup 三步。writer 写入并关闭 64 KiB；reader 读取基线；writer 通过真实 `O_APPEND` 追加并关闭 96 KiB；reader 同轮验证 160 KiB 的属性、长度、旧前缀、新尾部和完整内容；删除后 reader 的 stat/read 均返回 ENOENT。Go handler 使用独立 writer/reader actor，helper 协议为 9/r7。

使用[专用配置](../configs/.legacy/40-append-visibility.yaml)：主机 `10.220.32.40`、用户 `dingofs`、文件系统 `dingofs-main-auto`、MDS `10.220.32.42:26900`，两个独立 Managed 客户端，10 秒 bounded-convergence。端口 11057–11060 运行前为空闲；两个组的 plan 预检均 READY。最终二进制安装在 `/home/dingofs/dingofs-test/append-visibility-f2a01dfd/`，没有覆盖之前的验收程序。本地/远端二进制 SHA-256 均为 `f2a01dfd12d3b55028d07575a24b022587aaa6008a153c9ee46e36eb4b606cf4`；配置均为 `c44faac6560dbd113486987beab0412c8d267399ebce6469401bf71703a8f3ae`。

## 实测结果

| 运行 | 组 | baseline 最终观察 | append 最终观察 | cleanup 最终观察 | 结果 |
| --- | --- | ---: | ---: | ---: | --- |
| 首轮 | 默认 | 18 ms | 251 ms（第 3 轮） | 718 ms（第 7 轮） | PASS |
| 首轮 | 读端元数据缓存关闭 | 31 ms | 44 ms | 16 ms | PASS |
| 默认组重复 | 默认 | 19 ms | 251 ms（第 3 轮） | 710 ms（第 7 轮） | PASS |
| 缓存关闭组重复 | 读端元数据缓存关闭 | 43 ms | 38 ms | 14 ms | PASS |

首轮默认组追加后，前两轮仍读到 65,536 字节和旧大小，第 3 轮读到 163,840 字节并通过完整内容验证。删除后前六轮仍见旧文件，第 7 轮 stat/read 均为 ENOENT。默认组重复运行也出现短暂旧值并在窗口内收敛。关闭读端元数据缓存组两次均在首次观察通过。每阶段的计时起点为写端操作返回时；这些是顺序 stat/read 观测，不是原子快照。

原始报告：[首轮双组](40-append-visibility-report.json)（RunID `1b9eb80091d1958c4bf9ca732b10906f`，SHA-256 `bb16608bbfcc549a62f691eaef922feec238feaa8ea58b93a6475dbd22cb3372`）、[默认组重复](40-append-visibility-baseline-repeat-report.json)（`739959b88a4e842d9b51b59060f0d2aa`，`33d47c04b60b592c3deca421a8cff4c93e62fbff903488691992d7e0514cd493`）、[缓存关闭组重复](40-append-visibility-metadata-off-repeat-report.json)（`83d1b7fdaf6b0057ce189cfeb2167fdb`，`138b2abe5e433f75bc46ea8f3d2455960391239f7ad2bb80f7c71c0b87c7dca2`）。三个文件与远端 `/home/dingofs/dingofs-test/results/<RunID>/report.json` 的摘要逐一一致。

## 参数与回收

[过滤后的实机参数与进程证据](40-append-visibility-evidence.json)来自八个 actor 的 observed 文件。四个 writer/默认 reader 的 FUSE attr/entry TTL 为 1/1、readdir=true、VFS dentry/inode TTL 为 10/10；关闭组 reader 为 0/0、false、0/0。四个 actor 配置均为 disk、enable_cache=false、enable_stage=false、cache_group 为空、vfs_data_writeback=false。证据文件只保留本次判定所需参数，不包含其他客户端配置或凭证。

三个最终版本运行的组均为 Closed，PrepareCount/CloseCount 均为 1，报告无执行或清理错误。八个 observed PID 均已不存在；PID 1 的 mountinfo 无四个本次 Session ID；11057–11060 均不再监听。原始资源日志、rendered/observed 文件和 actor 事件在远端对应 RunID 的结果目录中。四次用例成功执行显式删除，实例按 runner 规则移除；没有清理其他历史数据。

## 本地验证与限制

本地全量 `go test -count=1 ./...`、全量 `go test -race -count=1 ./...`、`go vet ./...`、构建、15 个 YAML 定义校验及生成目录 `--check` 均通过。两个独立 helper 的 Attached 链路验证了真实追加、两端观测及清理；丢失追加回复标记 Unknown，不自动重试。独立审查发现读取 errno 被成功字节掩盖的误判风险，新增 RED→GREEN 回归后修复；本报告全部实机结果来自修复后的最终二进制。

本用例只证明在上述配置和 10 秒窗口内的跨客户端追加内容及元数据可见性。基线读取不证明本地数据缓存命中，也不验证并发追加原子性、截断后追加或故障恢复。当前工作区没有 Git 元数据，未提交或推送。
