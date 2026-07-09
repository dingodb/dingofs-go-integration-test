from dingofs_scale_test.utils.shell import quote


def test_create_small_files(ctx):
    binary = ctx.tools.ensure_workload_binary("fs_workload")
    files = ctx.params.get("files", 1000)
    concurrency = ctx.params.get("concurrency", 16)
    command = (
        f"{quote(binary)} create --dir {quote(ctx.workdir + '/scale-create')} "
        f"--files {quote(files)} --concurrency {quote(concurrency)} --json"
    )
    result = ctx.executor.run(ctx.target, command, timeout=ctx.timeout.case)
    ctx.workload.parse_summary(result.stdout)
