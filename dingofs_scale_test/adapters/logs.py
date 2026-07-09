from dingofs_scale_test.utils.shell import quote


class LogAdapter:
    def __init__(self, executor):
        self.executor = executor

    def scan_errors(self, target: str, log_dir: str):
        return self.executor.run(target, f"grep -R -E 'panic|segmentation fault|Input/output error' {quote(log_dir)} || true", timeout=60)
