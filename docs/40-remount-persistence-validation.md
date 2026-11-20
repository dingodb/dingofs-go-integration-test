# 40 集群重挂载持久性验收（2026-10-12）

在 `10.220.32.40` 以 `dingofs` 用户，使用 [40-dingostore.yaml](../configs/.legacy/40-dingostore.yaml) 的 `remount-persistence` 组运行 `data.remount_persistence`。客户端为 `main`，writer 和 reader 均使用 `test:local-read-off` Profile。只选择这一组，配置清单版本为 `40-dingostore-v8`。

本次程序 SHA-256 为 `6784a5a56a5b97e8e7615dd399008002fc0cc79ef1b6de0c6afbfe62f4017c57`；环境 YAML SHA-256 为 `a46d5388a9357a2285d7446cd3fc7c0cda2e8ead6611e2f73b01454de49b8db9`，远端校验和一致。`plan --group remount-persistence` 返回 `READY`，无错误。

`run --group remount-persistence` 退出码为 0，RunID 为 `8fc9229d2ff11fe2c6d03e120263ec24`。用例 `PASS`，组状态为 `Closed`，`PrepareCount=1`、`RestartCount=1`、`CloseCount=1`，执行和清理错误均为空。完整[原始报告](40-remount-persistence-report.json)保存在项目内。

写端完成 4 MiB 写入、`fsync` 和关闭。旧挂载上的读端在 348.334 ms 内读到完整内容；重挂载后新读端在 244.146 ms 内读到完整内容。两次读取长度均为 4,194,304 字节，SHA-256 均为 `97d2f192e6f2f098e9f2719452463a2d3915e206b6142302906572eeb38c31d1`，总校验字节数为 8,388,608。

资源日志显示旧 writer PID `2368045`、旧 reader PID `2367647` 先以 `restart-stopped` 结束，随后新 reader PID `2368547`、新 writer PID `2368935` 达到 `restart-ready`，最后均记录 `stopped`。四个 PID 的 start token 各不相同。事后 `/proc` 检查确认四个 PID 均不存在，`findmnt` 未发现 `/home/dingofs/dingofs-test/work/` 下的 DingoFS 挂载。

本次验证的是正常停止与重挂载后的数据持久性；没有覆盖客户端崩溃、机器断电或缓存模式组合。报告中的旧/新 mount ID 被内核复用，判定为不同客户端进程依据 PID、start token 和资源日志中的停止/启动顺序。
