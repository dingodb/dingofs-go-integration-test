from dingofs_scale_test.utils.shell import quote, split_and_quote


class ChaosAdapter:
    def __init__(self, executor, command: str):
        self.executor = executor
        self.command = command

    def inject(self, action: str, target: str, timeout: int):
        command = f"{split_and_quote(self.command)} inject {quote(action)} --target {quote(target)}"
        return self.executor.run(target, command, timeout=timeout)

    def recover(self, target: str, timeout: int):
        command = f"{split_and_quote(self.command)} recover --target {quote(target)}"
        return self.executor.run(target, command, timeout=timeout)
