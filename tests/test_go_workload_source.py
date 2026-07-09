from pathlib import Path


def test_mixed_workload_has_real_mixed_operations():
    source = Path("workloads/fs_workload/cmd/fs_workload/main.go").read_text(encoding="utf-8")
    assert "case \"mixed\":\n\t\trunMixed(MixedMode{Command: \"mixed\", Write: true, Read: true, Stat: true, List: true}, os.Args[2:])" in source
    assert "case \"write_rename\":" in source
    assert "case \"write_read_rename\":" in source
    assert "case \"write_read_stat_rename\":" in source
    assert "case \"write_read_stat_rename_list\":" in source
    assert "case \"rename\":\n\t\trunRename(os.Args[2:])" in source
    assert "func runMixed(mode MixedMode, args []string)" in source
    assert "concurrency := flags.Int(\"concurrency\", 1, \"concurrency\")" in source
    assert "func createOne(dir string, index int) error" in source
    assert "for worker := 0; worker < *concurrency; worker++" in source
    assert "func runRename(args []string)" in source
    assert "func waitForRenameFinalState(path, tempPath string, observer *RenameObserver) error" in source
    assert "func verifyRenameStepState(gonePath, expectedPath string) error" in source
    assert "func verifyRenameFinalState(path, tempPath string) error" in source
    assert "func updateMaxWaitMs(max *atomic.Int64, value int64)" in source
    assert "func renameOne(" in source
    assert "func mixedOne(" in source
    assert "os.OpenFile(path, os.O_APPEND|os.O_WRONLY" in source
    assert "io.ReadAll(input)" in source
    assert "os.Stat(path)" in source
    assert "tracedRename(tracer, index, \"first\", path, tempPath)" in source
    assert "verifyRenameStepState(path, tempPath)" in source
    assert "tracedRename(tracer, index, \"second\", tempPath, path)" in source
    assert "verifyRenameStepState(tempPath, path)" in source
    assert "rename step left both paths visible" in source
    assert "rename step left neither path visible" in source
    assert "func emitRenameTrace(" in source
    assert "temporary rename path still exists after successful rename" in source
    assert "verifyRenameFinalState(path, tempPath)" in source
    assert '"rename_delayed":' in source
    assert '"rename_max_wait_ms":' in source
    assert "os.ReadDir(dir)" in source
    assert '"rename":             int(renames.Load())' in source
