class OptionInfo:
    def __init__(self, default=None, name=None):
        self.default = default
        self.name = name


def Option(default=None, name=None):
    return OptionInfo(default=default, name=name)


def echo(message):
    print(message)


class Typer:
    def __init__(self, help=""):
        self.help = help
        self.commands = {}

    def command(self, name=None):
        def decorator(func):
            self.commands[name or func.__name__.replace("_", "-")] = func
            return func

        return decorator
