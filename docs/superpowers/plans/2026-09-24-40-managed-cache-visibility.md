# 40 Managed 双客户端缓存可见性实施计划

**目标：**在 40 集群同一文件系统上启动两个独立 Managed 客户端，复用 `data.overwrite_visibility`，并增加远程缓存读端对新版数据的内容和路径检查。

**设计约束：**保留现有 `client-gn-auto` 为 borrowed；仅清理本次创建的客户端和测试文件。双客户端共享组生命周期，但各有独立挂载、缓存目录、角色和身份。远程缓存指标仅归因于读端专用客户端；指标缺失或背景流量使路径结论为 `INCONCLUSIVE`，内容错误为 `FAIL`。

**目标环境：**`configs/local/40-dingostore.yaml`，节点 `10.220.32.40` 的 `dingofs` 用户，文件系统 `dingofs-main-auto`，客户端 `main`，MDS `10.220.32.42:26900`。

## Task 1: 双 Managed 组配置与缓存组预检

- [x] 先增加配置解析测试：接受 `writer`、`reader` 两个 Managed Profile 和 `consistency_window`；拒绝缺角色、远端 Managed host/mount、错误场景、非法缓存 Profile。
- [x] 运行定向测试，确认新配置因当前单客户端限制失败。
- [x] 调整 `internal/config/load.go` 的组角色和场景校验，保留 Attached 原有规则。
- [x] 增加 `selectedCacheGroups` 测试：双客户端引用的 borrowed 组在 `plan` 和 `run` 中均需预检；相同组只查询一次。
- [x] 实现并运行配置、runner 测试。

## Task 2: 双客户端身份与生命周期

- [x] 增加 Managed 准备后身份测试：两个资源必须指向同一文件系统、不同客户端挂载；身份不完整或复用同一挂载应阻断场景。
- [x] 在 Managed `Ready` 阶段保存 helper 实际观察到的完整挂载身份，核对挂载 ID。
- [x] 在 `run` 中校验准备后的资源；两个 actor 都携带准备身份进行握手复核。异常按原会话规则回滚并记录资源日志。
- [x] 运行 session、driver、runner 定向测试。

## Task 3: 缓存覆盖写场景与报告

- [x] 先写反例测试：读端旧版内容超时、缺指标、背景流量和本地缓存路径均不得 PASS；新版内容和远程命中证据同时满足才 PASS。
- [x] 新增 `cache.remote_overwrite_visibility`：写端发布 v1，读端直接读并预热；写端发布 v2，读端在 10 秒内重新打开直到读到 v2；静默后再次直接读 v2 并记录远程缓存计数器增量；最后删除并核查读端不可见。
- [x] 扩展双客户端执行器将读端作为缓存观察者，把路径证据写入 `report.json`；保留现有 `data.overwrite_visibility` 的检查。
- [x] 运行场景与报告测试。

## Task 4: 40 集群配置与真实验收

- [x] 在同一 YAML 增加双客户端组，写端为无缓存 Profile，读端为现有远程缓存 Profile；两端均使用 `main` 客户端，组内运行 `data.overwrite_visibility` 和 `cache.remote_overwrite_visibility`。
- [x] 本地运行 `go test -count=1 ./...`、`go test -race -count=1 ./...`、`go vet ./...`、`go build -buildvcs=false ./...`。
- [x] 将当前二进制及 YAML 复制到 40 节点，先 `plan --group`，再 `run --group`；核对两个独立 PID/挂载、两项结果、缓存组成员、指标证据、停止与卸载。
- [x] 保存原始报告和验收记录，更新 40 集群用例文档。
