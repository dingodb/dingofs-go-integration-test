# Suite consolidation implementation plan

Goal: 消除重复定义，明确回归入口，保留语义和生命周期边界。
- [x] 归档旧 crash recovery/diagnostics 文件，合并到 40-crash-boundaries.yaml，保留三个 suite；fsync 组沿用 recovery 组名。
- [x] 单端只保留 single-client-all，提取 single-basic case_set；更新旧入口迁移说明及基线映射。
- [x] 基于真实配置生成 Case × Profile × 拓扑覆盖清单和未选用例，增加确定性/过期检查测试。
- [x] 更新执行入口文档与测试，验证覆盖无意外增减、重复定义消除。

不改变现有稀疏覆盖矩阵；未覆盖组合明确为未选择，不擅自解释为不适用。第三客户端未配置，保留 multi_reader 为待接入。历史快照不改写，仅在测试中显式映射退役入口。

验收记录：46 个原 Group 经显式名称映射与 case_set 展开后保持相同有效定义，14 个原选择入口经迁移表映射后覆盖顺序保持。当前 5 文件、12 Suite、42 Group、108 实例、44/45 Case；未选择的 multi_reader 明确列出。归档原始文件与旧 JSON baseline 均保留。
新增重复定义/重复选择/未引用组防回归检查，生成清单支持 --check 并拒绝空 Group 非法文档。配置、CLI、Runner、文档生成器测试与静态配置校验通过；未运行真实集群。
