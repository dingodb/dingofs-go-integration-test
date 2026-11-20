# Cache Validity Budget Plan

> Execute inline with superpowers:executing-plans; verify every stated result and review the complete delta.

**Spec:** ../specs/2026-11-05-cache-validity-budget-design.md

**Goal:** 下层旧数据不得因 FUSE 回复重新获得完整寿命，保留默认参数。

- [x] 记录同源前版元数据3 PASS/9 FAIL及独立源码前态。
- [x] 增加两类可选绝对到期证明和确定性边界/真实RPC回归，观察旧完整超时行为RED。
- [x] 实现源到期传播与序列化时裁剪，区分名字/属性与刷新/缓存路径。
- [x] 运行目标、完整客户端与FUSE回归，构建独立候选并审查。
- [x] 同参数元数据对照及截断/CTO回归，归档全部失败和最终清理。

当前进度：边界 RED 为 1 PASS/4 FAIL；RPC 测试编译中发现测试访问私有方法，已修正本地测试但未重新执行，不能记作有效 RPC RED。复审发现 readdirplus 逐项提前编码仍会续命，改为延迟编码并在最终组包裁剪；本地真实 libfuse 6/6 PASS，Critical/Important 0。完整客户端、固定镜像 FUSE 与29个现场实例因新文件传输被执行环境拒绝而未执行，计划保持未勾选。补丁已验证可重建11个变更文件。

恢复执行：本轮标准非交互scp已成功，未修改执行环境权限；当前补丁11文件归档哈希一致。先修复测试编译错误并补RPC RED，再运行完整GREEN与现场29实例。此前传输错误原因未确定，不宣称已定位其根因。

RPC RED恢复结果：修正测试代码后真实RPC四项全部断言失败，helper边界仍1 PASS/4 FAIL。两项进程退出码均1，RED脚本完成码0。旧源五文件已归档，之后才解包修补源并启动GREEN完整构建。

Ruling: 远端归档解包后必须验证哈希并刷新本轮所有源输入mtime，再启动固定镜像构建 — 首次GREEN链接发现旧DentryCache.Get双参调用，依赖记录正确但新头文件15:50早于旧目标15:52，新增RPC源码15:54也早于目标16:07。保留首次失败日志，重新触发依赖编译，源内容哈希不变。若不这样做，会得到混合版本产物或遗漏新增测试。

现场执行已准备额外只读证据：18个专用端口上的8个缓存相关flag逐项读取，避免归档完整flag列表中的存储凭证。该观察脚本不修改flag值。每套件结束审计进程/挂载/端口/启动身份，若残留则停止后续套件。

GREEN完整结果：固定镜像546客户端、9 FUSE、16升级全部通过；新候选SHA256 d7cd21cf7979ec726e2de1c618a26d228424dd71b57765a59bff406abf15b201。专用目录安装后12项文件哈希核对，29实例全部READY，3个原挂载保留。开始元数据→截断→CTO现场序列。

Task final: complete — 546客户端、9FUSE、16升级PASS；现场metadata12/12、truncate9/9、CTO8/8，全部suite complete，9组Closed，Errors/CleanupErrors空。18身份退出，原3挂载及共享客户端哈希保持，18端口×8实际参数与默认值一致。完整18文件产品补丁应用后哈希重建一致，原17个用户修改文件排除且保留。
Final: minor (deferred): 目录空回复与容量边界专项协议测试；Open回调notification-before-reply和failure-release编排测试。
Final: limitation: 最慢元数据观测9.981726475秒，离10秒仅约18毫秒；需要负载、时间相位与长稳覆盖，不认定硬时限保证。
