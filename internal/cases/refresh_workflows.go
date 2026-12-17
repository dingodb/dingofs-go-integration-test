package cases

func init() {
	{
		p := invalidationPlan{profile: "local-read-cto", mutation: "overwrite"}
		registerConsistencyCase("cache.refresh_local_overwrite", p.run, p.registration, []string{"multi-client", "cache-refresh", "path-evidence", "invalidation", "local-cache"}, []workflowStep{
			{Operation: "发布v1", Checks: []string{"v1/written"}},
			{Operation: "直接读取v1/first", Checks: []string{"v1/first/content", "v1/first/path"}},
			{Operation: "直接读取v1/repeat", Checks: []string{"v1/repeat/content", "v1/repeat/path"}},
			{Operation: "发布v2", Checks: []string{"v2/written"}},
			{Operation: "直接读取v2/first", Checks: []string{"v2/first/content", "v2/first/path"}},
			{Operation: "直接读取v2/repeat", Checks: []string{"v2/repeat/content", "v2/repeat/path"}},
		})
	}
	{
		p := invalidationPlan{profile: "local-read-cto", mutation: "recreate"}
		registerConsistencyCase("cache.refresh_local_recreate", p.run, p.registration, []string{"multi-client", "cache-refresh", "path-evidence", "invalidation", "local-cache"}, []workflowStep{
			{Operation: "发布v1", Checks: []string{"v1/written"}},
			{Operation: "直接读取v1/first", Checks: []string{"v1/first/content", "v1/first/path"}},
			{Operation: "直接读取v1/repeat", Checks: []string{"v1/repeat/content", "v1/repeat/path"}},
			{Operation: "发布v2", Checks: []string{"v2/written"}},
			{Operation: "直接读取v2/first", Checks: []string{"v2/first/content", "v2/first/path"}},
			{Operation: "直接读取v2/repeat", Checks: []string{"v2/repeat/content", "v2/repeat/path"}},
		})
	}
	{
		p := invalidationPlan{profile: "local-read-writeback", mutation: "shorten"}
		registerConsistencyCase("cache.refresh_writeback_shorten", p.run, p.registration, []string{"multi-client", "cache-refresh", "path-evidence", "invalidation", "local-cache"}, []workflowStep{
			{Operation: "发布v1", Checks: []string{"v1/written", "v1/stage"}},
			{Operation: "直接读取v1/first", Checks: []string{"v1/first/content", "v1/first/path"}},
			{Operation: "直接读取v1/repeat", Checks: []string{"v1/repeat/content", "v1/repeat/path"}},
			{Operation: "发布v2", Checks: []string{"v2/written", "v2/stage"}},
			{Operation: "直接读取v2/first", Checks: []string{"v2/first/content", "v2/first/path"}},
			{Operation: "直接读取v2/repeat", Checks: []string{"v2/repeat/content", "v2/repeat/path"}},
		})
	}
	{
		p := invalidationPlan{profile: "local-read-writeback", mutation: "replace"}
		registerConsistencyCase("cache.refresh_writeback_replace", p.run, p.registration, []string{"multi-client", "cache-refresh", "path-evidence", "invalidation", "local-cache"}, []workflowStep{
			{Operation: "发布v1", Checks: []string{"v1/written", "v1/stage"}},
			{Operation: "直接读取v1/first", Checks: []string{"v1/first/content", "v1/first/path"}},
			{Operation: "直接读取v1/repeat", Checks: []string{"v1/repeat/content", "v1/repeat/path"}},
			{Operation: "发布v2", Checks: []string{"v2/written", "v2/stage"}},
			{Operation: "直接读取v2/first", Checks: []string{"v2/first/content", "v2/first/path"}},
			{Operation: "直接读取v2/repeat", Checks: []string{"v2/repeat/content", "v2/repeat/path"}},
		})
	}
	{
		p := invalidationPlan{profile: "remote-fill-cto", mutation: "shorten"}
		registerConsistencyCase("cache.refresh_remote_shorten", p.run, p.registration, []string{"multi-client", "cache-refresh", "path-evidence", "invalidation", "remote-cache"}, []workflowStep{
			{Operation: "发布v1", Checks: []string{"v1/written"}},
			{Operation: "直接读取v1/first", Checks: []string{"v1/first/content", "v1/first/path"}},
			{Operation: "直接读取v1/repeat", Checks: []string{"v1/repeat/content", "v1/repeat/path"}},
			{Operation: "发布v2", Checks: []string{"v2/written"}},
			{Operation: "直接读取v2/first", Checks: []string{"v2/first/content", "v2/first/path"}},
			{Operation: "直接读取v2/repeat", Checks: []string{"v2/repeat/content", "v2/repeat/path"}},
		})
	}
	{
		p := invalidationPlan{profile: "remote-fill-cto", mutation: "replace"}
		registerConsistencyCase("cache.refresh_remote_replace", p.run, p.registration, []string{"multi-client", "cache-refresh", "path-evidence", "invalidation", "remote-cache"}, []workflowStep{
			{Operation: "发布v1", Checks: []string{"v1/written"}},
			{Operation: "直接读取v1/first", Checks: []string{"v1/first/content", "v1/first/path"}},
			{Operation: "直接读取v1/repeat", Checks: []string{"v1/repeat/content", "v1/repeat/path"}},
			{Operation: "发布v2", Checks: []string{"v2/written"}},
			{Operation: "直接读取v2/first", Checks: []string{"v2/first/content", "v2/first/path"}},
			{Operation: "直接读取v2/repeat", Checks: []string{"v2/repeat/content", "v2/repeat/path"}},
		})
	}
	{
		p := invalidationPlan{profile: "layered-fill-cto", mutation: "recreate"}
		registerConsistencyCase("cache.refresh_layered_recreate", p.run, p.registration, []string{"multi-client", "cache-refresh", "path-evidence", "invalidation", "remote-cache"}, []workflowStep{
			{Operation: "发布v1", Checks: []string{"v1/written"}},
			{Operation: "直接读取v1/first", Checks: []string{"v1/first/content", "v1/first/path"}},
			{Operation: "直接读取v1/repeat", Checks: []string{"v1/repeat/content", "v1/repeat/path"}},
			{Operation: "发布v2", Checks: []string{"v2/written"}},
			{Operation: "直接读取v2/first", Checks: []string{"v2/first/content", "v2/first/path"}},
			{Operation: "直接读取v2/repeat", Checks: []string{"v2/repeat/content", "v2/repeat/path"}},
		})
	}
	{
		p := invalidationPlan{profile: "layered-fill-cto", mutation: "replace"}
		registerConsistencyCase("cache.refresh_layered_replace", p.run, p.registration, []string{"multi-client", "cache-refresh", "path-evidence", "invalidation", "remote-cache"}, []workflowStep{
			{Operation: "发布v1", Checks: []string{"v1/written"}},
			{Operation: "直接读取v1/first", Checks: []string{"v1/first/content", "v1/first/path"}},
			{Operation: "直接读取v1/repeat", Checks: []string{"v1/repeat/content", "v1/repeat/path"}},
			{Operation: "发布v2", Checks: []string{"v2/written"}},
			{Operation: "直接读取v2/first", Checks: []string{"v2/first/content", "v2/first/path"}},
			{Operation: "直接读取v2/repeat", Checks: []string{"v2/repeat/content", "v2/repeat/path"}},
		})
	}
}
