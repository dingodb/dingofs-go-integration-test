# Strict CTO mutation coverage

用户已确认实现四类变更的严格首次重新打开检查，接入四种缓存模式；沿用本会话直接执行授权，不重复设计确认。

新增独立场景 shrink / extend-zero-fill / append / chunk-overwrite，每类 v1 基线预热、v2 close-only、v3 fsync+close。真实原地操作，不能用整文件覆盖掩盖失败。shrink 1MiB→256KiB→64KiB，extend 256KiB→1MiB→2MiB，append 64KiB 后各追加32KiB；chunk 64MiB+64KiB文件，在64MiB边界两侧各改4096字节（先boundary-2048，再boundary-1024）。预期由seed及操作计划独立生成。

复用原文件边界安全打开逻辑，新增有界原地 mutation 请求，显式传播操作、fsync、close错误。协议升17/r15；丢响应变更为Unknown且禁止重试。独立可选 CaseContext 接口避免影响已有客户端实现。

reader 使用专用DigestFirstOpen（无leaf Lstat，完整读取前无fstat）（完整读取且抵达EOF），再Stat、ReadAt(预期EOF,1)，核对摘要、精确大小、mtime、EOF和200ms稳定观察。close-to-open首次错误直接FAIL，不做收敛重试；保留10s窗口。完整摘要避免原ReadFile 16MiB限制，不改变已有读协议。基线读取成功后才允许下一变更。

替代方案：复用bounded用例会改变旧场景意义且遗漏fsync；整文件重写不能证明原地操作，因此新增四个场景而不改已有场景。四种模式均计划适用，不预设writeback通过。

验证：真实helper mutation及安全拒绝；首次旧数据、新大小旧内容、非零扩展、EOF多字节、元数据陈旧、回退、发布错误；全部首次读取必须先于reader stat；四模式六场景配置完整。现场使用独立目录、候选客户端，不修改共享服务；真实失败保留。

Review ruling: 原DigestFile安全打开会预先Lstat/fstat，可能掩盖CTO；旧接口保持，新接口只读+NOFOLLOW+NONBLOCK+有界读后验证类型。首次digest错误须先记录FAIL并返回，避免后续EOF安全错误掩盖ENOENT。
