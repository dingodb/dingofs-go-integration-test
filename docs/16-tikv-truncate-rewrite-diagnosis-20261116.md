# 16 TiKV 截断重写读到全零：诊断记录

## 补充：等待10秒后验证最终状态

按用户要求，使用独立诊断脚本 `tools/probe_tikv16_final_consistency.py`，保留相同两端挂载、seed和数据大小，对每阶段写端操作关闭返回后等待10秒，再由读端重新打开校验。窗口内只作一次早期观测，不据中间内容失败；这与原用例约100ms轮询及非法状态立即失败的判定不同，也可能影响预热触发时序。

本轮 `final10s-77ad196ba1894b38886b233435274dbf` 五阶段全部通过：64KiB基线、截断为零、32KiB重写、追加至48KiB、删除后不存在。重写、追加与删除的早期读取仍看到旧状态，等待后均正确。测试文件及专属目录清理完成。

验证读请求在等待约10.000秒后从控制端发起，经SSH于约10.29–10.31秒返回；本轮证明“等待10秒后检查通过”，不能据此精确证明首次收敛时刻≤10.000秒，也不推翻原用例捕获的瞬时全零。原注册用例未改动，原FAIL报告仍保留。

证据：[final10s-probe.jsonl](../output/attached/16-tikv-truncate-append/final10s-probe.jsonl)。

2026-11-16，在 EnableUidGidMap=true 的 FS 10006 上，完整基线及随后三次独立运行均在 `data.truncate_append_visibility` 的 rewrite/content 失败。失败发生在追加操作之前，不能称为 O_APPEND 本身的故障。

## 复现

```bash
./bin/dingofs-test-runner run --environment configs/environments/16-tikv.yaml --config configs/experiments/16-tikv-truncate-append.yaml --group truncate-append --lock-wait 0s
```

两端仍是已有普通挂载，node16 UID=1003、node17 UID=1005，目录0755/文件0644，bounded-convergence 窗口15s，seed=1，jobs=1。未修改客户端参数、缓存或测试判定。

独立复现 RunID：`df1ed10f476d18bfbe04492045105f9c`、`ef8501ed55f189caedb3e0d29494eefe`、`309e518586740bfefc0d1793aed7a1d4`。报告位于 `output/attached/16-tikv-truncate-append/<RunID>/report.json`。

## 证据

第三轮 inode=1132496996609280220；完整取证输出见 [publication-probe.log](../output/attached/16-tikv-truncate-append/publication-probe.log)，[报告](../output/attached/16-tikv-truncate-append/309e518586740bfefc0d1793aed7a1d4/report.json)。

1. node16 客户端日志：17:49:33.987 重写 slice 写入成功，17:49:33.992 flush 成功；测试 helper 的 write 也成功返回32768字节。helper 在响应之前已关闭写入 FD。
2. node17 日志：17:49:34.108 read_slice 使用2个slice、version 2；用例读取32768字节全零，错误摘要为 `c35020473aed1b4642cd726cad727b63fff2824ad68cedd7ffb73c7cbd890479`。
3. 失败后立即通过 MDSService/ReadSlice（epoch=1，is_bypass_cache=true）查询，17:49:34.665 控制端已收到version 3：原64KiB数据slice、64KiB零区间、最后32KiB重写slice（ID 11652007119）。这是失败后的观测，不宣称是失败瞬间的服务端快照。
4. 随后独立 sha256sum：node16读到 `b75c100e2a0142c276eb280117a3cfda0b779970c82c8b9f4de6e9efa67717d4`，node17仍读到上述全零摘要。前者已通过独立重建seed=1、object=payload、generation=2的测试数据验证。
5. 再次读取node17后摘要恢复正确。说明错误是短暂的读取状态，而非已证实的永久存储损坏。

所有独立复现均保留失败证据，未放宽断言；第三轮 Group Closed、无运行基础设施错误或清理错误，环境锁ready且已释放。

## 判断边界与下一步

已定位到客户端跨节点读取时的版本一致性问题：新文件长度可见时，读端仍使用截断后的旧slice视图，可产生新长度的全零内容。MDS最新slice及写端内容均正确时读端仍可复现，权限和数据生成错误不是这次失败的原因。

客户端运行时 `vfs_data_writeback=false`，`vfs_meta_chunk_fresh_time_s=10`，`vfs_meta_inode_attr_ttl_s=10`，FUSE attr TTL=1s。不能仅凭这些参数认定某个TTL就是根因。

本机相邻源码 `src/client/vfs/metasystem/mds/metasystem.cc` 的 Open 存在缓存inode命中后异步DoOpen路径；ReadSlice存在session chunk与read chunk cache路径。这为“新attr与旧slice混用”提供了排查方向，但尚未确认该工作树与运行二进制完全一致，也未通过单变量实验区分具体缓存层，不能宣称已找到应修改的代码行。

测试的bounded-convergence允许已发布旧状态或新数据的合法前缀；全零32KiB既不是旧的空文件状态，也不是正确新内容的前缀，因此立即FAIL，而不是等满15s。这是现有数据完整性判定，不应通过加大窗口或允许任意内容隐藏问题。

下一步应在匹配运行版本的客户端源码中检查异步Open完成前的Read、inode长度更新与chunk版本更新的配对，以及读缓存失效顺序。需要运行参数对照时应使用隔离Managed客户端；当前诊断没有修改共享Attached客户端配置。
