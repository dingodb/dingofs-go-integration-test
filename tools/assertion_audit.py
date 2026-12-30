"""Join each compiled case to its reviewed negative probe and isolation requirements."""
from collections import defaultdict

from module_catalog import check, csv_text

# Negative probe designs by existing design-register ID. These are experiments
# to run, not claims of successful fault injection. Refuse new, unreviewed IDs.
PROBES = {
    "F28": "移动相对链接后仍然指向旧目录目标，或缩至零后旧数据回流",
    "F29": "返回预期错误却截断旁路文件或泄露部分目录清单",
    "M38": "预热端同名目录重建后仍返回旧的空集合",
    "M30": "两次删除都成功",
    "M31": "同一源同时出现在两个目标",
    "M32": "空目录被两次成功删除",
    "M33": "改名和排他创建后留下错误版本",
    "M34": "删除与重建终态无法匹配任何合法顺序",
    "M35": "源名删除后残留错误链接数",
    "M36": "撤销权限后仍能新开并读取",
    "M37": "扩展属性出现混合字节",

    "F01": "把第一版读数与另一并发用例的同名等长文件交换",
    "F02": "操作返回预期错误，但改变原目录或文件内容",
    "F03": "目录改名后保留旧祖先下的一项",
    "F04": "边界超长名称被静默截短后创建",
    "F05": "交换相邻块，保持文件大小和写入返回值",
    "F06": "越过 EOF 后仍读到一个字节",
    "F07": "对链接操作意外改变目标 inode",
    "F08": "断链或循环链接返回错误的 errno",
    "F09": "属性写入报错却保留部分新值",
    "F10": "把另一挂载根下同名对象误映射到当前子目录",
    "F11": "让在线计数漏记一个文件，修复时返回正确值",
    "F12": "越限写返回成功或释放后用量没有回落",
    "F13": "恢复同名不同代次的对象并保留正确长度",
    "F14": "只接受任务而未完成预热",
    "F15": "其他用例发生本地加载或填充，当前读取实际绕过缓存",
    "F16": "另一请求增加远端字节计数，当前请求未命中",
    "F17": "本地暂存未清空，其他请求却产生远端命中",
    "F18": "另一客户端在测量期间向同一成员发起请求",
    "F19": "上层命中掩盖下层未刷新或错误回源",
    "F20": "收紧权限后非属主仍能新开读取",
    "F22": "跨父移动后目录项复制而非移动",
    "F23": "失败操作错误码正确但父目录丢失子项",
    "F24": "非属主修改权限或写入被拒，权限仍改变或文件被截断",
    "F25": "覆盖非空目录失败但目标内容变化",
    "F26": "撤销后仍可列举或重新授权后持续被拒绝",
    "F27": "向已有目标创建硬链接被拒后引用计数增长，或缺源返回错误 errno",
    "D01": "向读端返回旧代次或新旧拼接内容",
    "D02": "长度正确但前缀异常或扩展区出现旧尾部",
    "D03": "在空洞或补零区插入残留字节",
    "D04": "跨边界定位写损坏区间外一个字节",
    "D05": "首次打开返回旧版本，第二次才刷新",
    "D06": "立即重开返回旧版本，缓存过期后正常",
    "D07": "同步返回后一直到 close 才对另一端可见",
    "D08": "已有句柄正确，新开却回退到历史版本",
    "D09": "旧句柄意外读到新路径绑定的对象",
    "D10": "旧句柄写入落到同名新对象",
    "D11": "重建同名等长文件后沿用旧 inode 缓存",
    "D12": "热读端读到旧版，冷读端正确",
    "D13": "让较早代次在更新或重挂后重新出现",
    "D14": "交接时丢弃前一写端的非重叠区间",
    "D15": "另一请求贡献远端命中，当前请求读到旧代次",
    "D16": "重挂或变更后沿用旧成员的数据",
    "D17": "路径替换后旧 FD 向新 inode 回写",
    "D18": "替换完成后热路径返回旧内容",
    "D19": "两端串行完成，或确认写成功却漏掉一块",
    "D20": "在重叠段混入两个写者的字节并让所有读端一致",
    "D22": "新挂载仅能读取截短的原文件",
    "D23": "同步成功但仅在 close 时持久化，保持文件打开并终止写端",
    "D24": "观察未同步写入丢失时仍不得生成持久性通过结论",
    "D25": "其他文件的上传完成被误认为本次写回完成",
    "D26": "延迟旧代次回放至新代次确认之后",
    "D27": "重启后暂存清空但冷读端缺失目标内容",
    "D28": "成员停机后读端仅命中本地旧内容",
    "D29": "仅第一次遍历返回错误清单",
    "M01": "另一用例提前查询路径刷新负目录项",
    "M02": "改名成功后读端仍能命中旧名或旧 inode",
    "M03": "替换后同名同内容但 inode 仍属于旧目标",
    "M04": "目录项已刷新但属性版本过旧",
    "M05": "目录树移动后遗漏一个深层文件",
    "M06": "第三端先预读，再把后续读取当作首次访问",
    "M07": "参与修改的一端仍缓存旧目录根",
    "M08": "目录替换后热端残留旧树子项",
    "M09": "最后一次替换完成后仍返回倒数第二版",
    "M10": "覆盖中短暂返回 ENOENT 或尚未发布的版本",
    "M11": "热点目录中少一项并重复另一项",
    "M12": "跨页重复一个条目并丢失另一条目",
    "M13": "只让一个客户端的名称集合或 inode 错误",
    "M14": "保持文件总数但把一个文件换成另一任务的同名文件",
    "M15": "同名竞争双方成功或请求实际从未交叠",
    "M16": "unlink 后别名内容不变但链接计数错误",
    "M17": "旧 FD 错误指向同名新建文件",
    "M18": "内容变化而对应时间戳没有更新",
    "M19": "目录模式恢复后读端仍显示旧属性",
    "M20": "其他端 stat 显示新权限但实际访问未受限",
    "M21": "同名新文件继承了旧对象的扩展属性",
    "M22": "工具退出码为零但遗漏空目录或一个小文件",
    "M23": "子文件写入覆盖已恢复的目录时间",
    "M24": "移动子树后源和目标父目录同时含原节点",
    "M25": "删除和改名都成功且终态无法串行解释",
    "M26": "属主正确但组、umask 或 setgid 继承错误",
    "M27": "打开成功后原句柄无法读到被删除对象的内容",
    "M28": "两个独占创建均成功或失败端错误码不符",
    "M29": "空目录删除和创建子项同时成功，或创建成功后子项内容错误",
    "S01": "读取同名异组成员状态替代目标成员",
    "S02": "复用旧进程的健康记录作为新进程就绪证据",
    "S03": "错误缓存目录贡献容量或淘汰计数",
    "S04": "邻近任务写满同设备，误触当前水位阈值",
}

# L5 requires a named counterexample test. A successful fixture or a ledger
# completeness test alone is not evidence of sensitivity to product errors.
NEGATIVE = {
    "fs.metadata_single": "TestSingleMetadataOracles",
    "fs.metadata_errno": "TestSingleMetadataOracles",
    "meta.directory_reuse_visibility": "TestSingleMetadataOracles",
    "meta.readdir_mutation": "TestReaddirRequiresOverlappingCalls",
    "fs.smoke": "TestSiblingPayloadConcurrentCrossRead",
    "data.overwrite": "TestSiblingPayloadConcurrentCrossRead",
    "cache.local_expire_refill": "TestCacheExpiryRejectsFalsePass",
    "cache.joint_remote_expire_refill": "TestRemoteFillRejectsFalsePass",
    "cache.joint_remote_fill_write_read": "TestRemoteFillRejectsFalsePass",
    "cache.local_hot_overwrite": "TestLocalHotRejectsFalsePass",
    "cache.local_hot_append": "TestLocalHotRejectsFalsePass",
    "cache.local_hot_truncate": "TestLocalHotRejectsFalsePass",
    "cache.local_hot_unlink_recreate": "TestLocalHotRejectsFalsePass",
    "cache.local_hot_rename_recreate": "TestLocalHotRejectsFalsePass",
    "cache.remote_read": "TestRemoteCacheCaseSeparatesDataAndPath",
    "data.disjoint_pwrite": "TestDisjointPwriteRejectsAcknowledgedMissingBlock",
    "meta.exclusive_create_race": "TestNamespaceMutationOracles",
    "meta.rename_unlink_race": "TestNamespaceMutationOracles",
    "meta.unlink_unlink_race": "TestAtomicRaceRejectsIllegalHistories",
    "meta.rename_rename_race": "TestAtomicRaceRejectsIllegalHistories",
    "meta.rmdir_rmdir_race": "TestAtomicRaceRejectsIllegalHistories",
    "meta.rename_create_race": "TestAtomicRaceRejectsIllegalHistories",
    "meta.unlink_recreate_race": "TestAtomicRaceRejectsIllegalHistories",
    "meta.link_unlink_race": "TestAtomicRaceRejectsIllegalHistories",
    "meta.chmod_access_race": "TestAtomicRaceRejectsIllegalHistories",
    "meta.xattr_update_race": "TestAtomicRaceRejectsIllegalHistories",
    "meta.rmdir_create_race": "TestNamespaceMutationOracles",
    "fs.hardlink_failure_integrity": "TestNamespaceMutationOracles",
    "fs.rename_nonempty_integrity": "TestNamespaceMutationOracles",
    "meta.cross_parent_subtree": "TestNamespaceMutationOracles",
    "metadata.denied_mutations": "TestNamespaceMutationOracles",
    "data.remote_cache_overwrite_visibility": "TestRemoteCacheVisibilityRequiresFreshContentAndRemotePath",
    "data.remote_shared_cache_overwrite_visibility": "TestSharedRemoteCacheOverwriteRequiresMeasuredOldAndNewVersions",
    "data.overlap_ranges": "TestTransitionFalsePass",
    "data.overwrite_read_race": "TestTransitionFalsePass",
    "data.shrink_read_race": "TestTransitionFalsePass",
    "data.regrow_cycles": "TestTransitionFalsePass",
    "data.seeded_boundary_patches": "TestTransitionFalsePass",
    "data.shrink_sparse_patch": "TestTransitionFalsePass",
    "data.seam_handoff": "TestTransitionFalsePass",
    "data.empty_peer_rewrite": "TestTransitionFalsePass",
    "data.linked_name_reuse": "TestTransitionFalsePass",
    "data.same_page_writes": "TestTransitionFalsePass",
    "data.replace_linked_pair": "TestTransitionFalsePass",
    "data.rotate_then_patch": "TestTransitionFalsePass",
    "data.truncate_patch_cycles": "TestTransitionFalsePass",
    "data.alias_patch_refresh": "TestTransitionFalsePass",
    "data.shrink_prefix_race": "TestTransitionFalsePass",
    "data.replace_alias_race": "TestTransitionFalsePass",
    "data.recreate_dual_write": "TestTransitionFalsePass",
    "data.sliding_handoff": "TestTransitionFalsePass",
    "data.deep_tree_move": "TestTransitionFalsePass",
    "data.mixed_seam_swap": "TestTransitionFalsePass",
    "data.mixed_tail_handoff": "TestTransitionFalsePass",
    "data.sync_rename_close": "TestTransitionFalsePass",
    "data.sparse_double_seam": "TestTransitionFalsePass",
    "data.negative_alias_publish": "TestTransitionFalsePass",
    "data.held_alias_rename": "TestTransitionFalsePass",
    "data.alias_append_after_cut": "TestTransitionFalsePass",
    "data.fdatasync_replace": "TestTransitionFalsePass",
    "data.chunk_cut_regrow": "TestTransitionFalsePass",
    "io.sequential_write_random_read": "TestBasicIORejectsFalsePass",
    "io.random_write_random_read": "TestBasicIORejectsFalsePass",
    "io.sequential_mixed": "TestBasicIORejectsFalsePass",
    "data.held_reopen_first": "TestPublicationReadsRejectFalsePass",
    "data.fsync_open_sample": "TestPublicationReadsRejectFalsePass",
    "data.writeback_close_history": "TestPublicationReadsRejectFalsePass",
    "io.random_write_sequential_read": "TestFilePatternRejectsFalsePass",
    "io.random_write_peer_read": "TestFilePatternRejectsFalsePass",
    "io.parallel_files_single": "TestFilePatternRejectsFalsePass",
    "io.parallel_files_triple": "TestFilePatternRejectsFalsePass",
    "data.chunk_remote_first": "TestBoundaryIORejectsFalsePass",
    "data.size_boundary_transitions": "TestBoundaryIORejectsFalsePass",
    "data.truncate_append_handoff": "TestBoundaryIORejectsFalsePass",
    "data.seeded_truncate_mix": "TestRandomMutationRejectsFalsePass",
    "data.random_overwrite_remount": "TestRandomMutationRejectsFalsePass",
    "data.random_overwrite_drained": "TestRandomMutationRejectsFalsePass",
    "data.generation_first_open": "TestGenerationSampleEvidence",
    "cache.writeback_hot_mutation": "TestLocalProbeRejectsFalsePass",
    "cache.writeback_suffix": "TestLocalProbeRejectsFalsePass",
    "io.mmap_msync": "TestMappedIORejectsFalsePass",
    "io.mmap_truncate": "TestMappedIORejectsFalsePass",
    "io.direct_buffered": "TestRangeIORejectsFalsePass",
    "io.fallocate_extend": "TestRangeIORejectsFalsePass",
    "io.fallocate_keep_size": "TestRangeIORejectsFalsePass",
    "io.punch_hole": "TestRangeIORejectsFalsePass",
    "io.zero_range": "TestRangeIORejectsFalsePass",
    "io.zero_range_keep_size": "TestRangeIORejectsFalsePass",
    "io.request_sizes_single": "TestRequestSizeRejectsFalsePass",
    "io.request_sizes_triple": "TestRequestSizeRejectsFalsePass",
    "io.large_requests_single": "TestRequestSizeRejectsFalsePass",
    "io.large_requests_triple": "TestRequestSizeRejectsFalsePass",
    "io.random_reopen_hot": "TestClientIORejectsFalsePass",
    "io.random_reopen_cold": "TestClientIORejectsFalsePass",
    "io.random_reopen_quiet": "TestClientIORejectsFalsePass",
    "io.mixed_files_direct": "TestClientIORejectsFalsePass",
    "io.mixed_partitions": "TestClientIORejectsFalsePass",
    "io.rotate_direct": "TestClientIORejectsFalsePass",
    "io.random_mixed": "TestBasicIORejectsFalsePass",
    "data.writer_return": "TestTransitionFalsePass",
    "data.replace_held_updates": "TestTransitionFalsePass",
    "data.recreate_held_updates": "TestTransitionFalsePass",
    "data.fsync_two_readers": "TestTransitionFalsePass",
    "fs.failed_operations_preserve_state": "TestPublicationRejectsFalsePasses",
    "metadata.rsync_directory_mtime": "TestPublicationRejectsFalsePasses",
    "meta.directory_publish_participant": "TestPublicationRejectsFalsePasses",
    "meta.directory_publish_cold": "TestPublicationRejectsFalsePasses",
    "meta.warm_tree_replacement": "TestPublicationRejectsFalsePasses",
    "data.unlink_recreate_immediate": "TestPublicationRejectsFalsePasses",
    "xattr.unlink_recreate_isolation": "TestXattrAndHardlinkRejectFalsePasses",
    "xattr.namespace_mutation_matrix": "TestXattrAndHardlinkRejectFalsePasses",
    "xattr.rename_preservation": "TestXattrAndHardlinkRejectFalsePasses",
    "xattr.cross_directory_move_preservation": "TestXattrAndHardlinkRejectFalsePasses",
    "xattr.truncate_preservation": "TestXattrAndHardlinkRejectFalsePasses",
    "xattr.hardlink_inode_sharing": "TestXattrAndHardlinkRejectFalsePasses",
    "data.hardlink_inode_coherence": "TestXattrAndHardlinkRejectFalsePasses",
    "fs.cross_parent_lifecycle": "TestMetadataP0RejectsFalsePass",
    "fs.directory_failure_integrity": "TestMetadataP0RejectsFalsePass",
    "metadata.access_revocation": "TestMetadataP0RejectsFalsePass",
    "meta.unlink_open_race": "TestMetadataP0RejectsFalsePass",
    "fs.name_byte_boundary": "TestBoundaryOracles",
    "fs.symlink_failure_lifecycle": "TestBoundaryOracles",
    "metadata.directory_access_cycle": "TestBoundaryOracles",
    "meta.replace_open_snapshot": "TestBoundaryOracles",
    "data.rename_held_write": "TestFunctionalCoverageHeldAndColdCounterexamples",
    "meta.publish_peer_changes": "TestFunctionalCoverageHeldAndColdCounterexamples",
    "data.overwrite_visibility": "TestScenarioOracleContractRejectsCorruptionAndPreservesTransportError",
    "meta.rename_visibility": "TestScenarioOracleContractRejectsCorruptionAndPreservesTransportError",
    "data.fsync_visibility": "TestScenarioOracleContractRejectsCorruptionAndPreservesTransportError",
    "cache.joint_remote_capacity_cycle": "TestCapacityCycleRejectsFalsePass",
    "dirstat.basic_delta_matrix": "TestDirStatAccountingRejectsIncorrectCounters",
    "dirstat.rename_accounting": "TestDirStatAccountingRejectsIncorrectCounters",
    "dirstat.recursive_reconcile": "TestDirStatAccountingRejectsIncorrectCounters",
}


def independence(row, case, counter):
    if row["受阻"]:
        return "待适配控制器", "环境未支持时误判为产品失败"
    if row["观察"]:
        return "仅记录实际恢复结果", "将未承诺持久化的数据丢失判为失败"
    if row["设计编号"] == "F11":
        return "按文件变更计算目录增量，修复前检查", "异步统计尚未收敛"
    if counter:
        return "计数器仅能证明窗口增量，须与目标操作和数据结果交叉核对", "预读、后台写回或重试扩大增量"
    if case["process_fault"]:
        return "按故障前确认点核对新会话结果", "环境重启延迟或退出证据缺失"
    if row["拓扑"] == "none":
        return "对照目标进程、成员和磁盘身份，复核观测来源", "状态采集延迟或成员背景活动"
    if row["设计编号"] in ("D19", "D20", "M09", "M10", "M15", "M25", "M28", "M29"):
        return "核对请求时间窗、合法结果集合与最终状态", "调度串行化或遗漏合法交错顺序"
    if row["拓扑"] in ("writer-reader", "writer-readers"):
        return "跨端对照，需核实是否共享缓存及预期来源", "缓存策略或收敛期限不匹配"
    if row["设计编号"] == "F01":
        return "种子、对象与版本确定预期，同一生成器产生写入内容", "重放的种子或参数与原执行不同"
    return "按定义复核预期是否由被测结果反推", "环境前置条件或错误码约定不匹配"


def audit_rows(detail, cases, full, operations):
    by_case = defaultdict(list)
    for batch in full["batches"]:
        for task in batch["tasks"]:
            by_case[task["case"]].append(task["isolation"])
    result = []
    for row in detail:
        cid = row["Case"]
        c, tasks = cases[cid], by_case[cid]
        design = row["设计编号"]
        check(design in PROBES and tasks, f"{cid} 缺少反向验证设计或隔离清单")
        counter = any("client-counters" in x["observations"].split(",") for x in tasks)
        parallel = c["concurrency"]["mode"] == "Parallel"
        if counter:
            check(not parallel and all(x["cache_access"] in ("none", "exclusive") and
                  x["client"] in ("fresh", "group-exclusive") and
                  "quiet-window" in x["preconditions"].split(",") for x in tasks),
                  f"{cid} 共享计数器缺少独占测量窗口")
        if parallel:
            check(all("private-namespace" in x["preconditions"].split(",") for x in tasks)
                  and not c["process_fault"] and not c["fresh_client_session"] and
                  not c["execution"].get("capabilities"), f"{cid} 不满足组内并行要求")

        keys = c["required_checks"]
        read_checks = [k for k in keys if k in ("warm/first", "warm/repeat", "cache-path/v1")
                       or k.endswith("cache-path")
                       or (k.endswith(("-path", "/path")) and k[:-4] + "content" in keys)]
        if read_checks:
            check(counter, f"{cid} 读取归因缺少客户端计数器隔离要求")
        elif counter:
            check(cid in {"data.random_overwrite_drained", "data.writeback_restart_recovery", "data.writeback_remote_persistence",
                          "data.writeback_stale_stage_no_replay"}, f"{cid} 尚未审查计数器用途")

        level = "L4" if row["拓扑"] in ("writer-reader", "writer-readers") or c["process_fault"] or counter else "L3"
        basis, false_alarm = independence(row, c, counter)
        if row["受阻"]:
            level, risk, action = "受阻", "缺少控制器支持", "适配命令并核对状态和清理，再纳入必测"
        elif row["观察"]:
            level, risk, action = "仅观察", "未同步数据没有持久性承诺", "与同步确认后的崩溃结果分列"
        elif cid == "data.chunk_remote_first":
            basis = "按 C 端首次打开摘要事件核对挂载、路径、VFS、对象读取量和同组远端计数"
            risk = "其他请求贡献命中量，或把 B 端预读误作 C 端首读"
            action = "复核三端同组及首次打开时序，注入异端事件、错误挂载和后台流量"
        elif read_checks:
            basis = "核对挂载、路径、直接读事件、VFS 和对象读取量与缓存快照"
            risk = "后台缓存活动可能不经过前台 VFS 读取"
            action = "在受控挂载验证同字节量并发流量与后台预读"
        elif counter:
            basis = "按写端会话核对暂存文件、进程代次与恢复内容"
            risk, action = "同一缓存目录的其他文件可能改变积压量", "对照目标文件和重启前后暂存证据"
        elif c["process_fault"] or design in ("D22", "D25", "D26", "D27"):
            risk, action = "旧进程、旧挂载或其他文件的恢复证据被复用", "核实故障时点、进程代次与冷端读回"
        elif design == "F11":
            risk, action = "修复可能掩盖在线错误", "只读检查各受影响父目录后再允许修复"
        elif row["拓扑"] == "none":
            risk, action = "同池其他节点或磁盘贡献状态", "核验成员及设备身份并隔离资源池"
        elif design in ("D05", "D06"):
            risk, action = "预读或过期等待改变首次打开语义", "记录有效策略、首次访问和读端参数"
        elif "overlap" in c["required_checks"] or design in ("D19", "D20", "M09", "M10"):
            risk, action = "串行执行也可能产生合法终态", "独立记录并发窗口，未命中不得通过"
        elif parallel:
            risk, action = "相邻任务的同名同代数据可能相同", "核对工作负载种子、独立路径及并发串读反例"
        else:
            risk, action = "路径或对象身份混用可能掩盖错误", "按任务隔离命名空间，独立构造预期并注入反例"
        if cid in NEGATIVE:
            level = "L5"
        probe = PROBES[design]
        if cid == "data.overlap_ranges":
            probe = "注入两个写者之外的字节。混合来源由 data.overlap_serial 检查"
        if cid == "data.fsync_crash_recovery":
            risk = "当前关闭后才崩溃，无法单独证明 fsync 返回时已持久化"
            action = "补充 fsync 返回后保持文件打开的故障点"
        if cid == "dirstat.rename_accounting":
            probe = "移动后源目录未扣减，目标目录正确"
        if cid == "dirstat.recursive_reconcile":
            probe = "只漏统计非空子目录下的文件"
        result.append(dict(Case=cid, 名称=row["名称"], 优先级=row["优先级"], 设计组=design,
                           验证目标=row["验证目标"], 操作序列=operations[cid], 步骤数=row["步骤"], 断言数=row["检查项"],
                           检查ID=row["检查ID"], 检查映射=row["检查映射"], 声明预期=row["声明预期"],
                           组内策略=c["concurrency"]["mode"], 隔离原因=c["concurrency"].get("reason", ""),
                           涉及客户端计数器="是" if counter else "否", 读取归因检查ID=" ".join(read_checks),
                           预估等级=level, 独立性复核=basis, 干扰或漏检风险=risk, 误报风险=false_alarm,
                           反向验证设计=probe,
                           复核建议=action, 已关联反例测试=NEGATIVE.get(cid, ""),
                           定义=row["定义"]))
    check(set(NEGATIVE) <= cases.keys(), "反例关联了未注册用例")
    check(len(result) == len(cases) and {r["Case"] for r in result} == set(cases),
          "断言审计遗漏用例")
    return csv_text(result).encode("utf-8-sig")
