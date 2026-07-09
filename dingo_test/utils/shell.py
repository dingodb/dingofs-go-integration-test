import shlex


def quote(value: object) -> str:
    return shlex.quote(str(value))


def split_and_quote(command: str) -> str:
    return " ".join(quote(part) for part in shlex.split(command))
