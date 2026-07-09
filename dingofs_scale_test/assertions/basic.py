class BasicAssertions:
    def exit_code_zero(self, result) -> None:
        if result.exit_code != 0:
            raise AssertionError(
                f"command failed on {result.target}: exit={result.exit_code} stderr={result.stderr}"
            )

    def all_success(self, results) -> None:
        for result in results:
            self.exit_code_zero(result)
