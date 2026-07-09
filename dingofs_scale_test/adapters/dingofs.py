from dingofs_scale_test.utils.shell import quote


class DingoFSAdapter:
    def __init__(self, executor):
        self.executor = executor

    def health_check(self, target: str):
        return self.executor.run(target, "dingo fs status || mount | grep dingo", timeout=30)

    def ensure_mounted(self, target: str, mount: str):
        mount_path = quote(mount)
        return self.executor.run(target, f"test -d {mount_path} && mountpoint {mount_path}", timeout=30)
