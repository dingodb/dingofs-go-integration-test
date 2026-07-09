import re


_EXPRESSION = re.compile(r"\{([^{}]+)\}")


class RenderError(ValueError):
    pass


def render(value, context: dict):
    if isinstance(value, str):
        return _EXPRESSION.sub(lambda match: str(_resolve(match.group(1), context)), value)
    if isinstance(value, dict):
        return {key: render(item, context) for key, item in value.items()}
    if isinstance(value, list):
        return [render(item, context) for item in value]
    return value


def _resolve(expression: str, context: dict):
    current = context
    for part in expression.split("."):
        if isinstance(current, dict) and part in current:
            current = current[part]
        elif isinstance(current, list) and part.isdigit() and int(part) < len(current):
            current = current[int(part)]
        else:
            raise RenderError(f"unknown scenario variable: {expression}")
    return current
