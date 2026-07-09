def test_smoke_basic(ctx):
    result = ctx.executor.run(ctx.target, "echo smoke-ok", timeout=30)
    ctx.assertions.exit_code_zero(result)
