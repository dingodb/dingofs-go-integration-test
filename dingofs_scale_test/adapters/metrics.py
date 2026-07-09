class MetricsAdapter:
    def __init__(self, executor=None):
        self.executor = executor

    def export_query(self, name: str, query: str) -> dict:
        return {"name": name, "query": query, "series": []}
