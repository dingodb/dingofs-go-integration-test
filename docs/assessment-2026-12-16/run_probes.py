"""离线观察当前判定。命令成功只说明探针运行成功，具体判定见各行日志。"""

import argparse
import json
from pathlib import Path
import os
import shutil
import subprocess
import tempfile


HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
HISTORY = ROOT / "output/cluster40-overnight-20261215-194032-5qrY/output"
PARENT = Path("regressions/4be0f180ff9cd84f24541ce42ab40f61")
# 只读本次评审选定的文件。报告内部的路径不参与定位。
FILES = {
    "parent": PARENT / "report.json",
    "smoke": Path("runs/6c4caa908c68026097d7e58f003e77ff/report.json"),
    "node": Path("runs/d5c8bce80c67dd3d11b49bfce36e755d/report.json"),
    "fault": Path("runs/3015086af48c586963aee1dd01b053eb/report.json"),
    "rename": Path("runs/5f109f7709418f82384280ed4662e424/report.json"),
    "tree": Path("runs/75c58cc4124baebb2a6eb964f1d063fa/report.json"),
    "crash": PARENT / "regression-37a0661297c4417479958779513da9c9.json",
    "disk": PARENT / "regression-7c4ad489e9fae4104fd733cd9dd674fb.json",
}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--history", type=Path, help="指定该次归档中同时含 regressions 和 runs 的目录，若文件不齐则停止")
    args = parser.parse_args()
    history = args.history or HISTORY
    missing = [name for name, path in FILES.items() if not (history / path).is_file()]
    if missing and args.history is not None:
        parser.error("缺少历史样本 " + ", ".join(missing))
    go = shutil.which("go") or str(ROOT / ".tools/go1.24.13/bin/go")
    if not Path(go).is_file():
        parser.error("请在 PATH 提供项目所需的 Go 工具链")
    overlays = {}
    for package, sample in (("cases", "semantics"), ("regression", "evidence")):
        target = ROOT / "internal" / package / "assessment_test.go"
        if target.exists():
            parser.error(f"目标文件已存在，停止以保留现有测试 {target}")
        overlays[str(target)] = str(HERE / (sample + "_test.go.txt"))
    with tempfile.TemporaryDirectory(prefix="dingofs-assessment-") as tmp:
        directory = Path(tmp)
        names = ["Boundary", "Manifest", "Resume"]
        if missing:
            print("跳过 TestReviewEvidence，缺少该次本地归档。其他探针继续。", flush=True)
        else:
            for name, path in FILES.items():
                shutil.copyfile(history / path, directory / (name + ".json"))
            names.append("Evidence")
        overlay = directory / "overlay.json"
        overlay.write_text(json.dumps({"Replace": overlays}), encoding="utf-8")
        command = [
            go, "test", "-buildvcs=false", "-overlay=" + str(overlay), "-count=1",
            "-run", "^TestReview(" + "|".join(names) + ")$", "-v",
            "./internal/cases", "./internal/regression",
        ]
        env = dict(os.environ, DINGO_REVIEW_DIR=tmp, GOTOOLCHAIN="local", GOPROXY="off")
        return subprocess.run(command, env=env, cwd=ROOT).returncode


if __name__ == "__main__":
    raise SystemExit(main())
