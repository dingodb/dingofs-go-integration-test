# Metadata Boundary Repeat Plan

> Execute inline with superpowers:executing-plans; reuse existing runner and candidate.

**Goal:** 验证10秒元数据边界在重复与独立环境并行下的表现。

**Spec:** ../specs/2026-11-05-metadata-boundary-repeat-design.md

- [x] 核验候选和测试器，生成三个独立输入根，确认48实例READY、16个专用端口互不重叠。
- [x] 运行串行四轮24例，保存所有断言及清理；资源不清楚时停止后续启动。
- [x] 同时运行两个独立CLI各两轮，共24例，核实真实Ready与用例重叠。
- [x] 取回全部证据，分析边界失败、参数与清理，记录结论和后续所需验证。

Ruling: 用户反复要求继续，沿已授权测试方向执行有限48例，不重复请求流程确认。框架元数据Unknown策略仍独占组内；并发由两个隔离CLI提供，不调整白名单或group_jobs。

Preflight: 三环境各9项文件哈希核对，48项全部READY，16端口无残留，三个原挂载保留。候选d7cd21cf、测试器a9e95093不变，未改产品或框架源代码。开始串行4轮，再双CLI并行各2轮。

串行实际20 PASS/4 FAIL，4组Closed，执行/清理错误空。并行A10 PASS/2 FAIL，B退出0；原始结果及参数证据待整体归档。分析器审查Important空Checks会崩溃已用合成fixture RED→GREEN修正；ERROR不归为仅时长失败、缺失Ready/Stop显式记录，fixture不混入现场统计。

Final: 48现场42 PASS/6 FAIL（serial20/4、A10/2、B12/0），8组Closed，0运行/清理错误。16客户端退出、16端口×8默认参数核实、原3挂载及共享二进制保持。15对用例生命周期保证重叠，最大下界17.818780546秒；假设同主机墙钟无跳变。
Final: fixed review Important — null Checks/observations保留并汇总48个INCONCLUSIVE；合成fixture RED→GREEN。ERROR伴随时长失败不被误判为纯时长，反例RED→GREEN。合成fixture未混入现场结果。
Final: limitation — 6例仅首次整轮正确观测10.006663001–10.088433689s超时，末轮状态正确但超时后未做200ms稳定性确认。多操作轮次完成时间不是状态转变时刻上下界。需要单操作起止证据才能定位缓存与测量耗时，仍保留FAIL。
Final: minor — 并行时序证明依赖无墙钟跳变；界限一致不能排除所有时钟变化。该假设已在报告显式列明。
