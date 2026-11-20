# Operation Timing Implementation Plan

> Execute inline with superpowers:executing-plans; TDD and one complete independent review.

**Goal:** 取得每个请求/操作的阶段相对时序，拆分整轮边界失败的观测不确定性。

**Spec:** ../specs/2026-11-05-operation-timing-design.md

- [x] 保存前态，跑基线；给真实helper和report增加会失败的时序证据测试。
- [x] 实现context关联、父请求/helper时序和状态快照，升级内部版本，深拷贝事件，测试GREEN。
- [x] 两类rename及文件/删除轮次附phase/attempt/anchor/start，验证判定不变。
- [x] 全套Go与相关race、独立审查，构建并哈希新测试器；归档变更。
- [x] 同产品候选独立现场48例同序重放，提取最后旧状态与首正确操作时序，核验资源及实际缓存参数。

Ruling: 延续用户要求直接继续的执行方式，不重复设计流程确认。Git不可用，保留源码快照而不写Git元数据；不修改既有产品候选或共享服务。

Ruling: 由聚焦12例改为原顺序48例 — 缺少前序用例会改变秒内相位和缓存背景，避免把输入变化误认为instrumentation效果。产品候选不变、seed11/23/37和四轮/两轮/两轮保持；额外耗时约数分钟。

Full verification: 所有非POSIX包本地完整通过；POSIX本地两个HTTP监听测试为既有sandbox EPERM，完整POSIX编译测试程序在远端通过。executor/cases/report相关race通过。独立审查Critical/Important0，Minor为已知mount校验失败分支专项覆盖尚未补充。内部Protocol16/r14，新测试器SHA256 5a90fc59ac38d5f1efc58bf8b52cfd9a39886a76bd83c721671d16ccd5b27e52。12文件补丁重建哈希一致；48同序实例已全READY，开始现场重放。

Final: 首轮48槽42PASS/6INCONCLUSIVE，因helper握手及历史cleanup超时；新作用域并发补跑12PASS。54实际执行，保留全部历史结果。18目标实例30676请求时序已分析；上轮6FAIL本轮未复现，不能宣布产品问题修复。五作用域最终清空，原三挂载与共享二进制保持；报告与脱敏证据已归档。
