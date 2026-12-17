#!/usr/bin/env python3
"""Audit the four managed development runs for cache.joint_remote_fill_write_read offline."""
import argparse
import hashlib
import json
from pathlib import Path
import re

CASE = "cache.joint_remote_fill_write_read"
ROLES = {"client": "client1", "cache": "member1"}
CHECKS = {"initial-online", "group-binding", "write-complete", "write-path",
          "initial-read-content", "initial-read-path", "read-content", "read-path", "deleted"}


def require(ok, reason):
    if not ok:
        raise ValueError(reason)


def audit_run(doc, uploaded, digests, flags):
    """Return confirmed process evidence. Never trust the overall verdict alone."""
    require(doc["State"] == "PASS" and doc["ExitCode"] == 0 and doc["VerifiedCachePaths"] == 1
            and doc["Request"]["state"] == "COMPLETE",
            "联合缓存场景没有通过路径验证")
    root = Path(doc["Root"])
    require(root == Path("/tmp/dingofs-test") / root.parent.name / doc["ID"]
            and root.parent.name.isdecimal() and re.fullmatch("[0-9a-f]{32}", doc["ID"]),
            "未使用按用户和运行 ID 隔离的默认目录")
    require(doc["Workspaces"] and all(w["State"] == "已清理" for w in doc["Workspaces"]),
            "开发自测目录未确认清理")
    batch, = doc["Batches"]
    case, = batch["Cases"]
    item, = doc["Request"]["required"]
    require(batch["Clean"] and batch["LockStatus"] == "ready" and batch["LockEnvironment"],
            "资源回收或环境锁状态未确认")
    require(case["ID"] == item["case"] == CASE and case["Status"] == item["status"] == "PASS"
            and case["Scenario"] == item["scenario"] and case["Scenario"], "用例或场景身份不符")
    require(all(a["Passed"] for a in case["Assertions"]) and
            CHECKS <= {a["Key"] for a in case["Assertions"]}, "缺少在线、绑定或读写断言")
    result = {}
    for launch in case["Launches"]:
        role, proof = launch["Component"], launch["Proof"]
        require(role in ROLES and launch["Role"] == ROLES[role] and role not in result,
                f"{role} 角色或启动次数不符")
        check, = [c for c in doc["Checks"] if c["Component"] == role and c["Host"] == launch["Host"]]
        digest = proof["ActualSHA256"]
        require(proof["PID"] > 0 and proof["Token"] and re.fullmatch("[a-f0-9]{64}", digest)
                and digest == proof["ExpectedSHA256"] == check["Actual"] == check["Expected"],
                f"{role} 进程身份或哈希不符")
        binary = proof["Executable"]
        require(binary == proof["Binary"] == check["Binary"], f"{role} 路径不符")
        if role in uploaded:
            require(digest == digests[role] and Path(binary).is_relative_to(root / (role + "-builds"))
                    and ".." not in Path(binary).parts, f"{role} 没有使用本次分发的程序")
        requested = {"log_v": flags[role]} if flags else {}
        require(check["Requested"] == requested, f"{role} 请求参数不符")
        log_v = proof["observed_flags"]["log_v"]
        if flags:
            require(log_v == launch["Generated"]["log_v"] == flags[role], f"{role} 日志级别未生效")
        result[role] = (launch["Host"], binary, digest, log_v)
    require(result.keys() == ROLES.keys(), "客户端或缓存进程缺失")
    return (batch["LockEnvironment"], case["Scenario"]), result


def audit_matrix(docs, digests):
    require(len(docs) == len({d["ID"] for d in docs}) == 4, "需要四个独立运行")
    rows = []
    for doc, roles in zip(docs, [set(), {"client"}, {"cache"}, set(ROLES)]):
        flags = {"client": "2", "cache": "3"} if len(roles) == 2 else {}
        scope, observed = audit_run(doc, roles, digests, flags)
        if rows:
            require(scope == original, "验收环境或场景变化")
            for role in ROLES:
                require(observed[role][0] == rows[0][role][0], f"{role} 主机变化")
            for role in ROLES.keys() - roles:
                require(observed[role] == rows[0][role], f"未指定的 {role} 与基线不一致")
        else:
            original = scope
        rows.append(observed)
    return rows


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("reports", nargs=4, type=Path, help="按默认、只换客户端、只换缓存、同时替换顺序传入 report.json")
    for role in ROLES:
        parser.add_argument("--" + role + "-binary", type=Path, required=True)
    args = parser.parse_args()
    try:
        digests = {}
        for role in ROLES:
            with getattr(args, role + "_binary").open("rb") as f:
                digests[role] = hashlib.file_digest(f, "sha256").hexdigest()
        docs = [json.loads(p.read_text()) for p in args.reports]
        rows = audit_matrix(docs, digests)
    except (ValueError, KeyError, TypeError, OSError) as err:
        parser.error(f"验收受阻，{err}")
    for doc, row in zip(docs, rows):
        print(doc["ID"], "PASS", *(f"{role}={v[2]} log_v={v[3]}" for role, v in row.items()))
    for role in ROLES:
        if rows[0][role][2] == digests[role]:
            print(f"{role} 本地文件与默认程序哈希相同，仅确认分发和启动路径，无法证明版本变化")


if __name__ == "__main__":
    main()
