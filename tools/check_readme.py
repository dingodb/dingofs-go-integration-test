"""Check repository README links, incoming references and literal CLI examples offline."""
import re
import shlex
import subprocess
from functools import lru_cache
from pathlib import Path
from urllib.parse import unquote

import yaml

ROOT = Path(__file__).resolve().parents[1]
LINK = re.compile(r"\[([^\]\n]*)\]\(([^)\n]+)\)")
FENCE = re.compile(r"^\s*(`{3,}|~{3,})(\w*)\s*$")


def lines(text):
    """Yield prose and shell lines separately. Ignore headings inside fences."""
    fence = language = ""
    for number, line in enumerate(text.splitlines(), 1):
        match = FENCE.match(line)
        if not fence and match:
            fence, language = match.groups()
        elif fence and line.strip() == fence:
            fence = language = ""
        elif not fence:
            yield number, line, False
        elif language in ("sh", "bash"):
            yield number, line, True


@lru_cache(None)
def anchors(path):
    result = set()
    for _, line, shell in lines(path.read_text()):
        if shell:
            continue
        result.update(re.findall(r'<(?:a|h[1-6])\s+(?:name|id)="([^"]+)"', line))
        heading = re.match(r"^#{1,6}\s+(.+)", line)
        if heading:
            title = LINK.sub(r"\1", heading[1]).strip().lower()
            slug = re.sub(r"[^\w -]", "", title).replace(" ", "-")
            key, n = slug, 0
            while key in result:
                n += 1
                key = f"{slug}-{n}"
            result.add(key)
    return result


def check_links(source, files, directories):
    readme = source.name == "README.md"
    for number, line, shell in lines(source.read_text()):
        if shell or (not readme and "README.md" not in line):
            continue
        for _, href in LINK.findall(line):
            if re.match(r"^(?:\w+:|//)", href):
                continue
            name, _, fragment = unquote(href).partition("#")
            target = (source.parent / name).resolve() if name else source
            if not readme and target.name != "README.md":
                continue
            if not target.is_relative_to(ROOT):
                # Historical source mappings describe separately checked out projects.
                if source.parent.name not in {"client-test-migration", "dev-selftest-design",
                                              "legacy-comparison-2026-12-16"}:
                    yield number, f"仓库外路径 {href}"
            elif target not in files and target not in directories:
                yield number, f"路径不存在或被忽略 {href}"
            elif (fragment and target.suffix == ".md" and
                  not re.fullmatch(r"L\d+(-L\d+)?", fragment) and fragment not in anchors(target)):
                yield number, f"找不到章节 {href}"


def check_commands(text, files):
    """Resolve literal paths only. Never evaluate or execute a shell expression."""
    pending = ""
    variables = {}
    copied = {}
    for number, line, shell in lines(text):
        if not shell:
            pending = ""
            # Self-test examples also appear in the plan selection table.
            example = re.search(r"`(\./devtest plan [^`]+)`", line)
            if not example:
                continue
            line = example[1]
        line = pending + line.strip()
        if line.endswith("\\"):
            pending = line[:-1] + " "
            continue
        pending = ""
        assignment = re.fullmatch(r"(\w+)=([\w./-]+)", line)
        if assignment:
            variables[assignment[1]] = assignment[2]
        if not re.match(r'^(?:cp -n|\./devtest|\./bin/dingofs-test-runner|"\$\w+") ', line):
            continue
        try:
            args = shlex.split(re.sub(r"\$(\w+)", lambda m: variables.get(m[1], m[0]), line))
        except ValueError as error:
            yield number, str(error)
            continue
        if args[:2] == ["cp", "-n"] and len(args) == 4:
            copied[args[3]] = args[2]
            continue
        flags = {k: copied.get(v, v) for k, v in zip(args, args[1:]) if k.startswith("--")}
        config = flags.get("--config", "")
        for flag in ("--config", "--environment", "--run-file", "--suite", "--file"):
            path = flags.get(flag, "")
            if (path.startswith(("configs/", "docs/", "internal/")) and "$" not in path
                    and ROOT / path not in files):
                yield number, f"{flag} 文件不存在 {path}"
        run_file = ROOT / flags.get("--run-file", "")
        if "--strict-coverage" in args and run_file in files and run_file.suffix == ".yaml":
            if yaml.safe_load(run_file.read_text()).get("version") == 3:
                yield number, "Runner 的 v3 回归不支持 --strict-coverage"
        if args[:2] in (["./devtest", "plan"], ["./devtest", "run"]) and "--run" in flags:
            run = flags["--run"]
            if re.fullmatch(r"[\w/-]+", run) and ROOT / f"configs/runs/{run}.yaml" not in files:
                yield number, f"Run 不存在 {run}"
        suite = flags.get("--suite", "")
        if args[0] == "./devtest" and "/" in suite and "$" not in suite:
            path, _, suite = suite.partition("#")
            config = f"configs/suites/{path}.yaml"
            if ROOT / config not in files:
                yield number, f"Suite 文件不存在 {config}"
        if (config.startswith("configs/suites/") and ROOT / config in files
                and suite and "$" not in suite):
            doc = yaml.safe_load((ROOT / config).read_text())
            if suite not in doc.get("suites", {}) and suite != doc.get("name"):
                yield number, f"{config} 未定义 Suite {suite}"


def main():
    names = subprocess.check_output(
        ["git", "ls-files", "-z", "--cached", "--others", "--exclude-standard"], cwd=ROOT)
    files = {ROOT / name.decode() for name in names.split(b"\0") if name}
    files = {path for path in files if path.is_file()}
    directories = {parent for p in files for parent in p.parents if parent.is_relative_to(ROOT)}
    readmes = sorted(p for p in files if p.name == "README.md")
    errors = []
    for path in sorted(p for p in files if p.suffix == ".md"):
        for number, message in check_links(path, files, directories):
            errors.append(f"{path.relative_to(ROOT)}:{number} {message}")
    for path in readmes:
        text = path.read_text()
        # Archived reviews intentionally contain commands for previous layouts.
        if "> **历史记录**" in text:
            continue
        for number, message in check_commands(text, files):
            errors.append(f"{path.relative_to(ROOT)}:{number} {message}")
    for name, key in [("README.md", "suite-tree"), ("configs/suites/README.md", "suite-topics")]:
        text = (ROOT / name).read_text()
        start, end = (f"<!-- {key}:{tag} -->" for tag in ("start", "end"))
        if text.count(start) != 1 or text.count(end) != 1 or text.index(start) > text.index(end):
            errors.append(f"{name} 缺少唯一且顺序正确的 {key} 标记")
    if errors:
        raise SystemExit("\n".join(errors))
    print(f"已检查 {len(readmes)} 份 README、仓库内 Markdown 反向链接和配置引用")


if __name__ == "__main__":
    main()
