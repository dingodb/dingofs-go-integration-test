from dingofs_scale_test.adapters.workload import WorkloadAdapter


def test_parse_workload_summary():
    adapter = WorkloadAdapter()
    summary = adapter.parse_summary('{"command":"create","files":3,"success":true}')
    assert summary["success"] is True
    assert summary["files"] == 3


def test_parse_workload_summary_rejects_empty_output():
    adapter = WorkloadAdapter()
    try:
        adapter.parse_summary("")
    except ValueError as exc:
        assert "no JSON summary" in str(exc)
    else:
        raise AssertionError("expected ValueError")
