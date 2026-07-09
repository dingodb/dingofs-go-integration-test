import contextlib
import inspect
import io

from typer import OptionInfo


class Result:
    def __init__(self, exit_code, output, exception=None):
        self.exit_code = exit_code
        self.output = output
        self.exception = exception


class CliRunner:
    def invoke(self, app, args):
        output = io.StringIO()
        try:
            with contextlib.redirect_stdout(output):
                if args == ["--help"]:
                    print(app.help)
                    for command in app.commands:
                        print(command)
                else:
                    command = args[0]
                    func = app.commands[command]
                    kwargs = self._parse_kwargs(func, args[1:])
                    func(**kwargs)
            return Result(0, output.getvalue())
        except Exception as exc:
            return Result(1, output.getvalue(), exc)

    def _parse_kwargs(self, func, args):
        signature = inspect.signature(func)
        kwargs = {}
        index = 0
        by_option = {}
        for name, parameter in signature.parameters.items():
            default = parameter.default
            if isinstance(default, OptionInfo):
                option_name = default.name or f"--{name.replace('_', '-')}"
                by_option[option_name] = name
        while index < len(args):
            arg = args[index]
            if arg.startswith("--"):
                name = by_option[arg]
                if index + 1 < len(args) and not args[index + 1].startswith("--"):
                    kwargs[name] = args[index + 1]
                    index += 2
                else:
                    kwargs[name] = True
                    index += 1
            else:
                for name, parameter in signature.parameters.items():
                    if name not in kwargs and not isinstance(parameter.default, OptionInfo):
                        kwargs[name] = arg
                        break
                index += 1
        for name, parameter in signature.parameters.items():
            default = parameter.default
            if name not in kwargs and isinstance(default, OptionInfo) and default.default is not ...:
                kwargs[name] = default.default
        return kwargs
