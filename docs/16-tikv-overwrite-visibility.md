# 16-tikv 双客户端覆盖写可见性验证

日期：2026-09-23。配置：`configs/local/16-tikv.yaml`。

## 目标与用例

writer 使用 `/home/sunjj/dingofs-tikv`，reader 使用 `/home/sunjj/dingofs-rdma-tikv`。节点 16 主机上，两者当前都是 `DingoFS:dingofs-main-auto` 的可写 FUSE 挂载，设备号分别为 `0:158` 和 `0:156`，对应两个独立的 `dingo-client` 进程。这是同一节点上普通客户端与 RDMA 客户端的配对，不是 16 节点写、17 节点读。当前配置已将组名改为 `same-node-normal-rdma-visibility`；下方历史报告仍使用原组名 `cross-client-visibility`。程序不重配或停止这两个已有客户端。

当前 `data.overwrite_visibility` 在随机专属目录写入 64 KiB 第 1 版，覆盖写第 2 版，再删除文件。每次 writer 操作返回后，reader 通过独立挂载重复重新打开读取，或查询文件是否已删除。每步默认允许最多 10 秒暂时不一致；超过该窗口仍未收敛才 FAIL。`configs/local/16-tikv.yaml` 明确设置 `consistency_window: 10s`，报告记录每步实际收敛时长。

## 当前 10 秒窗口结果

使用当前 YAML 和协议版本 2 的 helper 在节点 16 重跑，`plan` 的三项均为 READY；`fs.smoke`、`data.overwrite`、`data.overwrite_visibility` 均为 PASS。报告：`/home/sunjj/dingofs-test/16-tikv/results/840c6d6efa55c1e25c8a68157c82521f/report.json`。双客户端用例的第 1 版、覆盖写第 2 版、删除分别在 `35.256105ms`、`200.864821ms`、`723.525149ms` 收敛；每步上限均为 `10s`。报告确认使用 YAML 中的 `60s` 总超时以及 `DingoFS:dingofs-main-auto /` 挂载期望。两组状态均为 `Closed`，没有清理错误。该次通过只证明此次顺序操作在窗口内收敛。

前一版 10 秒规则的报告为 `/home/sunjj/dingofs-test/16-tikv/results/e20fdaa2da9e9ff8c7228f1cabfc0e9e/report.json`，三项用例同样通过。

## 早期立即可见性结果

以下两次真实运行使用早期的立即可见性判定：`plan` 对 `fs.smoke`、`data.overwrite`、`data.overwrite_visibility` 均返回 READY。前两项均 PASS；双客户端用例均在 reader 的第 2 版首次读取处 FAIL。第二次报告识别为“reader observed stale version 1 after version 2 write”。writer 两次写入均返回 65536 字节且无错误；reader 两次读取均返回 65536 字节且无错误。失败时未执行删除检查。这些历史结果不能判断是否满足当前的 10 秒收敛要求。

报告路径：

- `/home/sunjj/dingofs-test/16-tikv/results/40d01446f5ef023306d53a9e0b51c6a1/report.json`
- `/home/sunjj/dingofs-test/16-tikv/results/c18bbb72388ea7a420a2f699c3d9ff15/report.json`

失败实例按框架规则保留文件。第二次运行的文件位于两挂载点下的 `.dingofs-test/c18bbb72388ea7a420a2f699c3d9ff15/3e08a07dcb0a1344192dc02e258d10bf/payload`。第一次运行后，两挂载点稍后读取该文件的 SHA-256 均为 `3f391ed9eea8d613de5aa1be1eac2468702332a614cbb560ce2c2f1d748ab749`，即第 2 版内容。此观察说明失败发生在写入完成后的立即读取窗口；它不证明具体是哪一层缓存或元数据机制导致。

补充验证：在同一普通/RDMA 配对上，writer 覆盖写第 2 版并调用 `fsync` 后，reader 立即重新打开仍读到第 1 版；稍后从两个挂载点读取均为第 2 版。这排除了“只需增加 writer 的 `fsync`”作为本次失败的直接修复。两个客户端分别启用磁盘缓存和 stage，且配置了不同的远端 cache group；目前没有日志或跟踪证据可将延迟归因到其中某一层。

另外，17 和 18 节点上的两个普通客户端均挂载 `DingoFS:dingofs-stability-main16-3clients-4291`，与节点 16 的 `dingofs-main-auto` 不是同一个文件系统。因此节点 16 与 17 的普通客户端不能直接组成此用例的 writer/reader。使用 17 作 writer、18 作 reader 的独立 64 KiB 覆盖写检查读到了第 2 版；两次 SSH 调用之间存在几秒间隔，该结果不证明关闭后立即可见。该独立检查创建的测试文件已清理。

## 验证边界

该测试检查关闭并重新打开后 10 秒内的顺序可见性，不检查并发写入、远程缓存命中或故障后持久性。框架支持在 YAML 中指定 writer/reader 的 SSH 节点；上述两次失败仍是同一主机上普通/RDMA 配对的历史立即可见性结果，不能推断当前窗口判定或 16/17 跨节点结果。两次失败尚未定位 DingoFS 内部原因。
