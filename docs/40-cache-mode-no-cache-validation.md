# 40 集群无缓存模式路径验证（2026-10-15）

`cache-mode-no-cache` Suite 的 `plan` 显示三项 READY。构建与配置独立部署在 40 节点 `/home/dingofs/dingofs-test/cache-mode-20261015-r1/`，实跑 RunID 为 `407d1f9416c6b96aa76f9447eb386802`；`fs.smoke`、`data.overwrite`、`cache.no_cache_read` 均 PASS，Suite 完整通过。[原始报告](40-cache-mode-no-cache-report.json)保存在本目录。

专项用例写入并直接读取 64 KiB 内容，均通过完整内容校验。写入时本地 stage/cache 与远程 cache/put 计数器增量均为 0；读取静默窗口后，远程读取字节、hit、miss 和本地加载增量均为 0。报告中的 `write_placement_path` 和 `cache_path` 均为 PASS。客户端生命周期 PrepareCount=1、CloseCount=1，组状态 Closed，无清理错误。

这证明该测量窗口未观察到客户端缓存路径流量。当前报告没有 S3 GET/PUT 指标，不能据此证明对象存储请求；数据量小于旧用例的 50 MiB。旧用例的直达 S3 契约尚未完整验收。

## 对象存储计数器补充验收

后续 r3 构建在同一正式 Suite 实跑，RunID `42161727fe9ee9b8a80813914d392e18`，三项均 PASS，组正常 Closed。[补充原始报告](40-cache-mode-no-cache-s3-report.json)记录专项写入窗口客户端对象存储 PUT 增加 65,536 字节、GET 增加 0；直接读取窗口 GET 增加 65,536 字节、PUT 增加 0。两阶段本地和远程缓存计数器仍为 0，写前和读前静默窗口通过。独立单用例探针 RunID `9e56329f6fb64ae5e25604d05013b92c` 也得到相同的 PUT/GET 增量。

对象存储 GET/PUT 使用该客户端 `.stats` 的累积字节计数器，与 `dingo fs stats` 的 object 列同源；同挂载的异步 I/O 可能影响按文件归因。当前 Managed 组独占客户端且用例串行，静默窗口有助于排除已有流量；仍未测试旧用例的 50 MiB 数据量。
