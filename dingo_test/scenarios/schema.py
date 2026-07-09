class ScenarioValidationError(ValueError):
    pass


def validate_scenario(case: dict) -> None:
    steps = case.get("steps")
    if not isinstance(steps, list) or not steps:
        raise ScenarioValidationError(f"scenario case {case.get('id')} must define non-empty steps")
    for index, step in enumerate(steps):
        if not isinstance(step, dict):
            raise ScenarioValidationError(f"scenario step {index} must be a mapping")
        if not step.get("name"):
            raise ScenarioValidationError(f"scenario step {index} must define name")
        step_types = [key for key in ("shell", "workload", "chaos") if key in step]
        if len(step_types) != 1:
            raise ScenarioValidationError(f"scenario step {step['name']} must define exactly one action")
        if "workload" in step and not step.get("command"):
            raise ScenarioValidationError(f"workload step {step['name']} must define command")
        if "chaos" in step and not isinstance(step["chaos"], dict):
            raise ScenarioValidationError(f"chaos step {step['name']} must be a mapping")
