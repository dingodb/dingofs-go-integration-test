def test_external_fault_window(ctx):
    injection = ctx.chaos.inject("kill_cache", ctx.target, timeout=60)
    ctx.assertions.exit_code_zero(injection)
    recovery = ctx.chaos.recover(ctx.target, timeout=60)
    ctx.assertions.exit_code_zero(recovery)
