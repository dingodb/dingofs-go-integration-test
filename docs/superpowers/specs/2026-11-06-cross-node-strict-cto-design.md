# Cross-node strict CTO validation

用户确认继续跨节点验证。40节点writer、42节点reader，以不同boot ID证明真实跨节点；两端dingofs UID不同，使用已有跨主机目录0755/文件0644协议。

沿用产品候选d7cd21cf及测试器0beafee5（协议17/r15），不改测试判定或共享客户端。现有managed不支持remote host，故各节点专用目录手动管理测试客户端生命周期，再用attached+SSH helper运行四个新增严格CTO场景。先无缓存4例，再本地读缓存、共享远程缓存、writeback各4例，总16例；每例包含预热v1、close-only v2和fsync+close v3。保留10s窗口和200ms稳定采样。

两端每模式用新进程、新挂载和新缓存目录。记录实际flags、两端candidate/tester哈希、主机/挂载身份、完整首次操作与结果。只对匹配PID+boot/start+executable的本轮进程执行停止，卸载限定本轮mount；保留原挂载及共享服务/二进制。准备异常或清理不确定时停止新模式并保留证据，功能FAIL原样记录，不自动重试或调参。

本轮是运行验证和配置，不增加远端managed框架或自动跨机部署功能。借用远程cache组只读核验。无缓存阶段确认执行/清理路径正常后继续其他模式，不要求将真实功能FAIL掩盖为执行通过。
